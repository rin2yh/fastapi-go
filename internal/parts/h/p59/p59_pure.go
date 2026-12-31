//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p58"
	"math"
	"unsafe"
)

func Fn51(m *base.Module) int32 {
	a := m.M
	var e, b, f, g, d, h, c, i, j, k int32
	_ = j
	e = m.G0
	b = e - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, _consts[0])))
	if f != 0 {
	} else {
		g = 1
		*(*uint8)(unsafe.Add(a, _consts[0])) = uint8(g)
		d = 16
		*(*int32)(unsafe.Add(a, uint32(b+d))) = 16980930
		*(*int32)(unsafe.Add(a, uint32(b))) = 16982798
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16980213
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16939955
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 16980974
		h = m.G0
		c = h - d
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = Fn9516(m, 19926480, 73, 16823214, i)
		a = m.M
		k = 0
		*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(k)
		m.G0 = c + 16
	}
	m.G0 = b + 32
	return 19926480
}
func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	switch l0 + -42 {
	case 0:
		goto b
	default:
	case 4:
		goto c
	case 5:
		goto d
	case 18:
		goto e
	case 20:
		goto f
	}
a:
	return 55
f:
	if l1 != 62 {
		goto a
	}
	if l2 != 61 {
		goto a
	}
	return 45
e:
	if l1 != 60 {
		goto a
	}
	if l2 != 61 {
		goto a
	}
	return 44
d:
	if l1 != 47 {
		goto a
	}
	if l2 != 61 {
		goto a
	}
	return 48
c:
	if l1 != 46 {
		goto a
	}
	if l2 != 46 {
		goto a
	}
	return 52
b:
	if l1 != 42 {
		goto a
	}
	if l2 != 61 {
		goto a
	}
	return 46
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, c, d, e, f, i, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if c == 0 {
		goto a
	}
	d = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	if d != 19620436 {
		g = d
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, 19620436)
	a = m.M
a:
	i = Fn554(m, l0, l1, l2, 16980136)
	a = m.M
	g = i
b:
	return g
}
func Fn602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, p, q, r, c, i, j, k, s, t, l, u, b, e int32
	var n, o, d int32
	if l1 != 0 {
		goto c
	}
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if h == f {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if p != 0 {
		d = f
		goto a
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[5]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == q {
		goto b
	}
	Fn4458(m, g, r, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	return 0
a:
	return d
c:
	k = Fn9540(m, l1)
	a = m.M
	if -1 < k {
		goto e
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, t, 16876201)
	a = m.M
	b = s
f:
	if b == 0 {
		return 0
	}
	e = Fn506(m, l0, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		d = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		d = e
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = e
	goto a
e:
	l = 0
	u = Fn3308(m, l1, k, 1, l, l)
	a = m.M
	b = u
	goto f
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, d, e, n, o, p, c, f, g, h, q, r, i, s, b, t int32
	var j, k int32
	if l1 != 0 {
		goto d
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(d+88)))
	if e == l {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n == 0 {
		goto b
	}
	return -1
d:
	h = Fn9540(m, l1)
	a = m.M
	if -1 < h {
		goto e
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, r, 16876201)
	a = m.M
	b = q
f:
	if b != 0 {
		goto g
	}
	return -1
b:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	c = Fn3310(m, 16896653)
	a = m.M
	if c == o {
		goto a
	}
	Fn4458(m, d, p, c)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	return -1
g:
	t = Fn512(m, l0, b, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return t
e:
	i = 0
	s = Fn3308(m, l1, h, 1, i, i)
	a = m.M
	b = s
	goto f
}
func Fn609(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, z, af, ag, ah, i, A, B, C, ai, c, p, aj, ak, q int32
	var r, D, E, h, F, al, G, H, I, J, k, am, s, t, K, an int32
	var L, ao, l, N, u, ap, d, b, aq, j, O, P, ar, as, at, au int32
	var Q, R, v, S, T, n, e, o, U, V, w, W, X, Y, Z, f int32
	var aa, ab, ac, ad, g, ae int32
	_ = au
	if l0 != 0 {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if z == x {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if af != 0 {
		ae = x
		goto f
	}
l:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	i = Fn3310(m, 16896653)
	a = m.M
	if i == ag {
		goto c
	}
	Fn4458(m, y, ah, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	return 0
f:
	return ae
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19611248 {
		goto m
	}
	if C != 19614240 {
		goto n
	}
m:
	ai = m.G0
	c = ai - 16
	m.G0 = c
	if l0 == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19614240 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aj&536870912 != 0 {
		goto d
	}
	ak = Fn2866(m, p, 19614240)
	a = m.M
	if ak != 0 {
		goto d
	}
o:
	Fn4503(m, 16937485, 3817)
	a = m.M
	l = 0
e:
	m.G0 = c + 16
	return l
n:
	N = 19715004
	u = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	b = Fn920(m, N, d+12, -2147483647, u)
	a = m.M
	if b == u {
		g = u
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aq != 19608672 {
		goto p
	}
	g = b
a:
	m.G0 = d + 16
	ae = g
	goto f
d:
	q = 0
	r = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn1692(m, D)
	a = m.M
	if E == q {
		l = q
		goto e
	}
	h = E
	F = D
q:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if F == al {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = Fn1692(m, I)
	a = m.M
	if J != 0 {
		h = J
		F = I
		goto q
	}
	l = q
	goto e
r:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	am = Fn1938(m, l0, c+12, c+8, k, k)
	a = m.M
	if am == k {
		goto s
	}
	s = 0
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
u:
	an = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(an+s))) = t
	L = 0
	ao = Fn1938(m, l0, c+12, c+8, L, L)
	a = m.M
	if ao != 0 {
		s = s + 4
		goto t
	}
s:
	l = h
	goto e
p:
	j = Fn591(m, b)
	a = m.M
	if j != 0 {
		goto v
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = Fn4473(m, P, ar)
	a = m.M
	if as == O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = Fn4459(m, P, at, 16953720, d)
	a = m.M
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		g = O
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	v = 0
	if R == v {
		ac = v
		ad = b
		goto h
	}
	g = v
	goto a
h:
	Fn2323(m, ad)
	a = m.M
	g = ac
	goto a
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	n = 0
	e = Fn1692(m, n)
	a = m.M
	if e == n {
		f = n
		goto b
	}
	o = Fn1709(m, e, j)
	a = m.M
	if o != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		f = n
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	if V == w {
		Y = e
		Z = w
		goto j
	}
	f = w
b:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		g = f
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		g = f
		goto a
	}
	ac = f
	ad = j
	goto h
j:
	Fn2323(m, Y)
	a = m.M
	f = Z
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(W <= 1073741823) {
		f = e
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		f = e
		goto b
	}
	Y = o
	Z = e
	goto j
}
func Fn611(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, N, O, P, g, r, s, t, Q, u, k, R, c, b int32
	var S, h, v, w, T, U, V, W, x, y, l, z, A, i, d, j int32
	var B, C, n, D, E, F, G, e, H, I, J, K, f, L int32
	_ = W
	if l0 != 0 {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q == o {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if N != 0 {
		L = o
		goto d
	}
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn3310(m, 16896653)
	a = m.M
	if g == O {
		goto c
	}
	Fn4458(m, p, P, g)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, g)
	a = m.M
c:
	return 0
d:
	return L
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19611248 {
		goto j
	}
	if t != 19614240 {
		goto k
	}
j:
	Q = Fn1995(m, l0)
	a = m.M
	return Q
k:
	u = 19714744
	k = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b = Fn920(m, u, c+12, -2147483647, k)
	a = m.M
	if b == k {
		f = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if S != 19608672 {
		goto l
	}
	f = b
a:
	m.G0 = c + 16
	L = f
	goto d
l:
	h = Fn591(m, b)
	a = m.M
	if h != 0 {
		goto m
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4473(m, w, T)
	a = m.M
	if U == v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = Fn4459(m, w, V, 16953720, c)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		f = v
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	l = 0
	if y == l {
		J = l
		K = b
		goto e
	}
	f = l
	goto a
e:
	Fn2323(m, K)
	a = m.M
	f = J
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	i = 0
	d = Fn1692(m, i)
	a = m.M
	if d == i {
		e = i
		goto b
	}
	j = Fn1709(m, d, h)
	a = m.M
	if j != 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		e = i
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	n = 0
	if C == n {
		F = d
		G = n
		goto g
	}
	e = n
b:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		f = e
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		f = e
		goto a
	}
	J = e
	K = h
	goto e
g:
	Fn2323(m, F)
	a = m.M
	e = G
	goto b
o:
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(D <= 1073741823) {
		e = d
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		e = d
		goto b
	}
	F = j
	G = d
	goto g
}
func Fn612(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, z, af, ag, ah, i, A, B, C, ai, c, p, aj, ak, q int32
	var r, D, E, h, F, al, G, H, I, J, k, am, s, t, K, an int32
	var L, ao, l, N, u, ap, d, b, aq, j, O, P, ar, as, at, au int32
	var Q, R, v, S, T, n, e, o, U, V, w, W, X, Y, Z, f int32
	var aa, ab, ac, ad, g, ae int32
	_ = au
	if l0 != 0 {
		goto k
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if z == x {
		goto l
	}
	af = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if af != 0 {
		ae = x
		goto f
	}
l:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	i = Fn3310(m, 16896653)
	a = m.M
	if i == ag {
		goto c
	}
	Fn4458(m, y, ah, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto c
	}
	Fn2323(m, i)
	a = m.M
c:
	return 0
f:
	return ae
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19611248 {
		goto m
	}
	if C != 19614240 {
		goto n
	}
m:
	ai = m.G0
	c = ai - 16
	m.G0 = c
	if l0 == 0 {
		goto o
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 19614240 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aj&536870912 != 0 {
		goto d
	}
	ak = Fn2866(m, p, 19614240)
	a = m.M
	if ak != 0 {
		goto d
	}
o:
	Fn4503(m, 16937485, 3866)
	a = m.M
	l = 0
e:
	m.G0 = c + 16
	return l
n:
	N = 19723776
	u = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	b = Fn920(m, N, d+12, -2147483647, u)
	a = m.M
	if b == u {
		g = u
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aq != 19608672 {
		goto p
	}
	g = b
a:
	m.G0 = d + 16
	ae = g
	goto f
d:
	q = 0
	r = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(r)))
	E = Fn1692(m, D)
	a = m.M
	if E == q {
		l = q
		goto e
	}
	h = E
	F = D
q:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if F == al {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = Fn1692(m, I)
	a = m.M
	if J != 0 {
		h = J
		F = I
		goto q
	}
	l = q
	goto e
r:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	am = Fn1938(m, l0, c+12, k, c+8, k)
	a = m.M
	if am == k {
		goto s
	}
	s = 0
t:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
u:
	an = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(an+s))) = t
	L = 0
	ao = Fn1938(m, l0, c+12, L, c+8, L)
	a = m.M
	if ao != 0 {
		s = s + 4
		goto t
	}
s:
	l = h
	goto e
p:
	j = Fn591(m, b)
	a = m.M
	if j != 0 {
		goto v
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = Fn4473(m, P, ar)
	a = m.M
	if as == O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = Fn4459(m, P, at, 16953720, d)
	a = m.M
w:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		g = O
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	v = 0
	if R == v {
		ac = v
		ad = b
		goto h
	}
	g = v
	goto a
h:
	Fn2323(m, ad)
	a = m.M
	g = ac
	goto a
v:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto i
	}
	Fn2323(m, b)
	a = m.M
i:
	n = 0
	e = Fn1692(m, n)
	a = m.M
	if e == n {
		f = n
		goto b
	}
	o = Fn1709(m, e, j)
	a = m.M
	if o != 0 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		f = n
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	w = 0
	if V == w {
		Y = e
		Z = w
		goto j
	}
	f = w
b:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		g = f
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		g = f
		goto a
	}
	ac = f
	ad = j
	goto h
j:
	Fn2323(m, Y)
	a = m.M
	f = Z
	goto b
x:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if !(W <= 1073741823) {
		f = e
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		f = e
		goto b
	}
	Y = o
	Z = e
	goto j
}
func Fn620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, O, P, Q, i, j, r, s, t, k, u, R, v, l, n int32
	var S, f, T, b, w, U, V, x, y, z, A, B, W, X, Y, C int32
	var o, D, d, Z, aa, g, ab, c, E, ac, ad, F, G, H, I, J int32
	var ae, af, ag, K, p, L, e, ah, q int32
	_, _ = T, ab
	h = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if h < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if -1 < Q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if i != 0 {
		goto i
	}
	j = l0
j:
	if j != l1 {
		goto k
	}
	n = 1
g:
	return n
f:
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn2340(m, l0, 19699260, f+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto c
	}
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(b+w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if B == z {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if W != 0 {
		d = z
		goto a
	}
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, A, Y, 16807187)
	a = m.M
	d = X
a:
	m.G0 = f + 16
	if d == 0 {
		q = h
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Z == 19648964 {
		goto n
	}
	aa = m.G0
	g = aa - 16
	m.G0 = g
	ab = Fn2340(m, l1, 19699260, g+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto d
	}
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&E != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if J == H {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ae != 0 {
		e = H
		goto b
	}
p:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, I, ag, 16863620)
	a = m.M
	e = af
b:
	m.G0 = g + 16
	if e == 0 {
		q = h
		goto h
	}
n:
	ah = Fn619(m, l0, l1)
	a = m.M
	q = ah
h:
	return q
e:
	n = l
	goto g
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto e
	}
	k = i + 16
	u = t
q:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == l1 {
		goto r
	}
	v = u + -1
	if v == 0 {
		l = s
		goto e
	}
	k = k + 4
	u = v
	goto q
s:
	l = base.B2i32(l1 == 19638760)
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto j
	}
	goto s
r:
	n = 1
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = -1
		goto a
	}
	o = -1
	D = C + o
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = o
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = -1
		goto b
	}
	p = -1
	L = K + p
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = p
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = p
	goto b
}
func Fn622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, N, O, P, Q, i, j, r, s, t, k, u, R, v, l, n int32
	var S, f, T, b, w, U, V, x, y, z, A, B, W, X, Y, C int32
	var o, D, d, Z, aa, g, ab, c, E, ac, ad, F, G, H, I, J int32
	var ae, af, ag, K, p, L, e, ah, q int32
	_, _ = T, ab
	h = -1
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if h < O {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	if -1 < Q {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if i != 0 {
		goto i
	}
	j = l0
j:
	if j != l1 {
		goto k
	}
	n = 1
g:
	return n
f:
	S = m.G0
	f = S - 16
	m.G0 = f
	T = Fn2340(m, l0, 19699260, f+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if b == 0 {
		goto c
	}
	w = 4
	U = *(*int32)(unsafe.Add(a, uint32(b+w)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&w != 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if B == z {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if W != 0 {
		d = z
		goto a
	}
m:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, A, Y, 16807187)
	a = m.M
	d = X
a:
	m.G0 = f + 16
	if d == 0 {
		q = h
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Z == 19648964 {
		goto n
	}
	aa = m.G0
	g = aa - 16
	m.G0 = g
	ab = Fn2340(m, l1, 19699260, g+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if c == 0 {
		goto d
	}
	E = 4
	ac = *(*int32)(unsafe.Add(a, uint32(c+E)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&E != 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if J == H {
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ae != 0 {
		e = H
		goto b
	}
p:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, I, ag, 16863620)
	a = m.M
	e = af
b:
	m.G0 = g + 16
	if e == 0 {
		q = h
		goto h
	}
n:
	ah = Fn619(m, l0, l1)
	a = m.M
	q = ah
h:
	return q
e:
	n = l
	goto g
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto e
	}
	k = i + 16
	u = t
q:
	R = *(*int32)(unsafe.Add(a, uint32(k)))
	if R == l1 {
		goto r
	}
	v = u + -1
	if v == 0 {
		l = s
		goto e
	}
	k = k + 4
	u = v
	goto q
s:
	l = base.B2i32(l1 == 19638760)
	goto e
k:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto j
	}
	goto s
r:
	n = 1
	goto g
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = -1
		goto a
	}
	o = -1
	D = C + o
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = o
	goto a
o:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = -1
		goto b
	}
	p = -1
	L = K + p
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = p
		goto b
	}
	Fn2323(m, c)
	a = m.M
	e = p
	goto b
}
func Fn633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, c, d, g, p, h, q, i, e int32
	_ = o
	if l3 == 0 {
		goto e
	}
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		c = f
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if k == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16868280
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	o = Fn4454(m, n, 16804549, b)
	a = m.M
	c = l
b:
	m.G0 = b + 16
	if c == 0 {
		return 0
	}
e:
	d = l2 & 2147483647
	if uint32(d) < 2 {
		goto f
	}
	g = 0
	p = Fn4626(m, 16868280, d, g, 1)
	a = m.M
	if p != 0 {
		goto a
	}
	e = g
c:
	return e
d:
	e = 19571624
	goto c
a:
	h = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2345(m, q)
	a = m.M
	if i < h {
		e = h
		goto c
	}
	if i == 0 {
		goto d
	}
	return 19571608
f:
	if d == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn638(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 19571624
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 19571608
	if uint32(l0+l1) <= uint32(l0) {
		a = d
		goto a
	}
	c = l0
	e = l1
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[7]))))
	if j&8 == 0 {
		goto e
	}
	f = e + -1
	if f == 0 {
		a = d
		goto a
	}
	c = c + 1
	e = f
	goto d
a:
	return a
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[7]))))
	if h&8 != 0 {
		a = 19571608
		goto a
	}
	goto c
e:
	a = 19571624
	goto a
}
func Fn639(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 19571624
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 19571608
	if uint32(l0+l1) <= uint32(l0) {
		a = d
		goto a
	}
	c = l0
	e = l1
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[7]))))
	if j&3 == 0 {
		goto e
	}
	f = e + -1
	if f == 0 {
		a = d
		goto a
	}
	c = c + 1
	e = f
	goto d
a:
	return a
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[7]))))
	if h&3 != 0 {
		a = 19571608
		goto a
	}
	goto c
e:
	a = 19571624
	goto a
}
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 19571624
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 19571608
	if uint32(l0+l1) <= uint32(l0) {
		a = d
		goto a
	}
	c = l0
	e = l1
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[7]))))
	if j&7 == 0 {
		goto e
	}
	f = e + -1
	if f == 0 {
		a = d
		goto a
	}
	c = c + 1
	e = f
	goto d
a:
	return a
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[7]))))
	if h&7 != 0 {
		a = 19571608
		goto a
	}
	goto c
e:
	a = 19571624
	goto a
}
func Fn641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 19571624
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 19571608
	if uint32(l0+l1) <= uint32(l0) {
		a = d
		goto a
	}
	c = l0
	e = l1
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(b, uint32(i<<2)+uint32(_consts[7]))))
	if j&4 == 0 {
		goto e
	}
	f = e + -1
	if f == 0 {
		a = d
		goto a
	}
	c = c + 1
	e = f
	goto d
a:
	return a
b:
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(g<<2)+uint32(_consts[7]))))
	if h&4 != 0 {
		a = 19571608
		goto a
	}
	goto c
e:
	a = 19571624
	goto a
}
func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, p, b, g, h, q, i, j, k, c, l, d, n, e int32
	f = 19571624
	switch l1 {
	case 0:
		e = f
		goto a
	case 1:
		goto c
	default:
	}
	if uint32(l0+l1) <= uint32(l0) {
		d = 0
		goto b
	}
	b = l0
	g = l1
	h = 0
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	i = 2
	j = *(*int32)(unsafe.Add(a, uint32(q<<(uint(i)%32))+uint32(_consts[7])))
	if j&i != 0 {
		e = f
		goto a
	}
	k = 1
	if h != 0 {
		goto e
	}
	c = j & k
f:
	l = g + -1
	if l != 0 {
		b = b + 1
		g = l
		h = c
		goto d
	}
	d = c
b:
	if d != 0 {
		goto g
	}
	n = 19571624
h:
	e = n
a:
	return e
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	p = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[7])))
	d = p & 1
	goto b
e:
	c = k
	goto f
g:
	n = 19571608
	goto h
}
func Fn643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, h, p, b, i, j, q, k, c, d, l, e, n, f int32
	g = 19571624
	switch l1 {
	case 0:
		f = g
		goto a
	case 1:
		goto c
	default:
	}
	if uint32(l0+l1) <= uint32(l0) {
		e = 0
		goto b
	}
	b = l0
	i = l1
	j = 0
d:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	k = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[7])))
	if k&1 != 0 {
		f = g
		goto a
	}
	c = 1
	if j != 0 {
		goto e
	}
	d = int32(uint32(k)>>(uint(c)%32)) & c
f:
	l = i + -1
	if l != 0 {
		b = b + 1
		i = l
		j = d
		goto d
	}
	e = d
b:
	if e != 0 {
		goto g
	}
	n = 19571624
h:
	f = n
a:
	return f
c:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = 2
	p = *(*int32)(unsafe.Add(a, uint32(o<<(uint(h)%32))+uint32(_consts[7])))
	e = p & h
	goto b
e:
	d = c
	goto f
g:
	n = 19571608
	goto h
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, g, e, a, h, i, o, f, j, k, l, n int32
	if l2 < 1 {
		goto b
	}
	c = l0
	d = l1
	g = l2
	e = 0
c:
	a = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	h = *(*int32)(unsafe.Add(b, uint32(a<<2)+uint32(_consts[7])))
	if h&1 == 0 {
		goto d
	}
	if e != 0 {
		f = a
		goto a
	}
	i = 17277984
e:
	o = int32(*(*uint8)(unsafe.Add(b, uint32(i+a))))
	f = o
a:
	j = 1
	k = f
f:
	l = 1
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(k)
	n = g + -1
	if n != 0 {
		c = c + l
		d = d + l
		g = n
		e = j
		goto c
	}
b:
	return
d:
	if h&2 == 0 {
		j = 0
		k = a
		goto f
	}
	if e == 0 {
		f = a
		goto a
	}
	i = 17277728
	goto e
}
func Fn663(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var c, a, f, b, g, i, d, j, e int32
	c = l0 + l1
	a = l0
b:
	f = 19571608
	if uint32(c) <= uint32(a) {
		e = f
		goto a
	}
	if a&3 == 0 {
		goto c
	}
	d = a
d:
	j = int32(*(*int8)(unsafe.Add(h, uint32(d))))
	if -1 < j {
		a = d + 1
		goto b
	}
e:
	e = 19571624
a:
	return e
c:
	b = a
f:
	g = b + 4
	if uint32(c) < uint32(g) {
		goto g
	}
	i = *(*int32)(unsafe.Add(h, uint32(b)))
	if i&-2139062144 == 0 {
		b = g
		goto f
	}
	goto e
g:
	if b == c {
		e = f
		goto a
	}
	d = b
	goto d
}
func Fn676(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, c, d, i, j int32
	_ = f
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e < 1 {
	} else {
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, g, 16809337)
		a = m.M
		h = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn5378(m, h, 1)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+160)))
	m.T0[j].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn686(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, f, g, h, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if f <= c {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + 1
	return h<<4 + 19674560
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 4294967295
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, e, o, p, f, q, z, r, g, s, h, i, t, u int32
	var v, j, w, A, x, k, l, b, B, y, C, D, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19573120 {
		goto a
	}
	n = 19573120
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto f
	}
	e = c
g:
	if e != n {
		goto h
	}
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 19573120 {
		goto d
	}
	s = 19573120
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto i
	}
	i = g
j:
	if i != s {
		goto k
	}
	l = 1
e:
	if l != 0 {
		goto d
	}
	return 19620436
b:
	goto a
f:
	p = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if p < 1 {
		goto b
	}
	f = d + 16
	q = p
l:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z == n {
		goto a
	}
	r = q + -1
	if r == 0 {
		goto b
	}
	f = f + 4
	q = r
	goto l
h:
	o = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if o != 0 {
		e = o
		goto g
	}
	goto b
d:
	b = l0 + 24
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + y
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = Fn782(m, C, D, l1, y)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F + -1
	return E
c:
	l = k
	goto e
i:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if v < 1 {
		k = u
		goto c
	}
	j = h + 16
	w = v
m:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if A == s {
		goto n
	}
	x = w + -1
	if x == 0 {
		k = u
		goto c
	}
	j = j + 4
	w = x
	goto m
o:
	k = 0
	goto c
k:
	t = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if t != 0 {
		i = t
		goto j
	}
	goto o
n:
	l = 1
	goto e
}
func Fn768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, k, N, b, g, O, P, Q, h int32
	var x, y, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 19714772
	D = m.G0
	f = D - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == B {
		goto d
	}
	e = p
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto f
	}
	if q == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	r = F & -2
	G = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+G<<1+128) <= uint32(E) {
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto e
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = H + 3844
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = Fn510(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, K, n)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v < 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	w = 16866197
	k = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn5126(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 19619644
a:
	m.G0 = b + 16
	A = h
k:
	m.G0 = d + 32
	return A
c:
	t = e + 16
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	x = 17019514
	y = 16
	z = d + y
	l = 0
	R = m.G0
	c = R - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	i = Fn5126(m, x, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 19619644
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn5127(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn5127(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn779(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = l0
	return
b:
	return
c:
	Fn2582(m, l0)
	a = m.M
	goto b
}
func Fn789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, x, y, h, o, i, z, p, A, b, q, e, f, B, r, C int32
	var s, t, d, u, D, E, j, F, k, v, c, l, G, H, n, w int32
	_ = z
	g = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if g == 0 {
		h = l0
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if x == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(g+20)))
	h = y
c:
	o = 0
	if l1 == o {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if l1 < 0 {
		goto h
	}
	if i^2147483647 < l1 {
		goto i
	}
	b = i + l1
j:
	q = 256
	e = l0 + q
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		r = q
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(f+8)))
	r = B
k:
	if b <= r {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if C == 0 {
		d = b
		goto l
	}
	s = base.I32_div_s(b, int32(4))
	if s^2147483647 < b {
		goto m
	}
	t = s
n:
	d = t + b
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if f == 0 {
		goto o
	}
	if u == 0 {
		goto p
	}
	D = Fn673(m, f, d)
	a = m.M
	if D == 0 {
		goto b
	}
	c = -1
a:
	if c < 0 {
		w = o
		goto q
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if l == 0 {
		n = l0
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if G == 0 {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l+20)))
	n = H
e:
	w = n + (l2 - h)
q:
	return w
g:
	h = g + 16
	goto c
d:
	c = 0
	goto a
h:
	p = i + l1
	if -1 < p {
		b = p
		goto j
	}
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, A, 16883831)
	a = m.M
	c = -1
	goto a
i:
	z = Fn4493(m)
	a = m.M
	c = -1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = b
	goto d
m:
	t = 0
	goto n
o:
	if u == 0 {
		goto s
	}
	j = Fn670(m, 0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto t
	}
	c = -1
	goto a
p:
	E = Fn816(m, e, d)
	a = m.M
	if E == 0 {
		goto b
	}
	c = -1
	goto a
f:
	base.MemoryCopy(m, v, l0, int32(256))
	goto b
s:
	k = Fn770(m, 0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto u
	}
	c = -1
	goto a
t:
	F = *(*int32)(unsafe.Add(a, uint32(j+20)))
	v = F
	goto f
u:
	v = k + 16
	goto f
r:
	n = l + 16
	goto e
}
func Fn801(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, e, b, i, j, k, l, n, o, p, q, r, d int32
	_, _, _ = g, k, q
	f = m.G0
	c = f - 16
	m.G0 = c
	if l0 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
		if n&8 != 0 {
			r = Fn802(m, l0, l1)
			a = m.M
			d = r
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = l0
			o = 0
			p = *(*int32)(unsafe.Add(a, _consts[6]))
			q = Fn4454(m, p, 16954401, c)
			a = m.M
			d = o
		}
	} else {
		g = 0
		h = m.G0
		e = 16
		b = h - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16937540
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1998
		i = *(*int32)(unsafe.Add(a, _consts[4]))
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		k = Fn4459(m, i, j, 16855515, b)
		a = m.M
		m.G0 = b + e
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn821(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, h, i, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		d = 8
		e = l0 + d
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(b+d)))
		if h <= c {
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+16))))
		return i<<4 + 19674560
	}
	return 0
}
func Fn825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, Q, h, R, i, S, x, j, T, n, e, y, z, A, B, o int32
	var C, D, E, p, F, G, U, f, q, V, W, b, X, r, Y, H int32
	var Z, c, I, k, l, aa, J, ab, K, L, g, N, ac, ad, s, ae int32
	var t, O, d, u, af, ag, v, P int32
	_, _ = W, Y
	w = -1
	if w < l2 {
		b = l2
		goto e
	}
	if l1&3 == 0 {
		e = l1
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if Q != 0 {
		goto i
	}
	q = l1 - l1
j:
	if -1 < q {
		b = q
		goto e
	}
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	W = Fn1228(m, V)
	a = m.M
	return -1
e:
	X = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if b == 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+260)))
	if b < 0 {
		goto k
	}
	if r^2147483647 < b {
		goto l
	}
	c = r + b
m:
	I = 256
	k = l0 + I
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		J = I
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l+8)))
	J = aa
n:
	if c <= J {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+268)))
	if ab == 0 {
		g = c
		goto o
	}
	K = base.I32_div_s(c, int32(4))
	if K^2147483647 < c {
		goto p
	}
	L = K
q:
	g = L + c
o:
	N = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if l == 0 {
		goto r
	}
	if N == 0 {
		goto s
	}
	ac = Fn673(m, l, g)
	a = m.M
	if ac == 0 {
		goto d
	}
	d = -1
a:
	if d < 0 {
		P = w
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+256)))
	if u == 0 {
		v = l0
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+264)))
	if af == 0 {
		goto u
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u+20)))
	v = ag
g:
	if b == 0 {
		goto v
	}
	base.MemoryCopy(m, v+X, l1, b)
v:
	P = 0
t:
	return P
c:
	q = f - l1
	goto j
b:
	y = e + -5
	z = e + -4
w:
	A = 4
	B = y + A
	o = z + A
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	D = -2139062144
	if (16843008-C|C)&D == D {
		y = B
		z = o
		goto w
	}
	E = B
	p = o
x:
	F = 1
	G = E + F
	U = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if U != 0 {
		E = G
		p = p + F
		goto x
	}
	f = G
	goto c
i:
	h = l1 + 1
	if h&3 == 0 {
		e = h
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if R == 0 {
		f = h
		goto c
	}
	i = l1 + 2
	if i&3 == 0 {
		e = i
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if S == 0 {
		f = i
		goto c
	}
	x = 3
	j = l1 + x
	if j&x == 0 {
		e = j
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if T == 0 {
		f = j
		goto c
	}
	n = l1 + 4
	if n&3 != 0 {
		f = n
		goto c
	}
	e = n
	goto b
f:
	d = 0
	goto a
k:
	H = r + b
	if -1 < H {
		c = H
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, Z, 16883831)
	a = m.M
	d = -1
	goto a
l:
	Y = Fn4493(m)
	a = m.M
	d = -1
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+260))) = c
	goto f
p:
	L = 0
	goto q
r:
	if N == 0 {
		goto y
	}
	s = Fn670(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto z
	}
	d = -1
	goto a
s:
	ad = Fn816(m, k, g)
	a = m.M
	if ad == 0 {
		goto d
	}
	d = -1
	goto a
h:
	base.MemoryCopy(m, O, l0, int32(256))
	goto d
y:
	t = Fn770(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto A
	}
	d = -1
	goto a
z:
	ae = *(*int32)(unsafe.Add(a, uint32(s+20)))
	O = ae
	goto h
A:
	O = t + 16
	goto h
u:
	v = u + 16
	goto g
}
func Fn885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 19714772
	D = m.G0
	f = D - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == B {
		goto d
	}
	e = p
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto f
	}
	if q == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	r = F & -2
	G = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+G<<1+128) <= uint32(E) {
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto e
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = H + 3844
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = Fn510(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, K, n)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	w = 16866197
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn5126(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 19619644
a:
	m.G0 = b + 16
	A = h
k:
	m.G0 = d + 32
	return A
c:
	t = e + 16
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	z = 17019514
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn5126(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 19619644
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn5127(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn5127(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, r, i, b, j, c, p, k, l, n, d, q, e, f, g, s int32
	var t, o int32
	h = 16797582
	if l0 == 0 {
		g = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19576388 {
		g = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == 0 {
		g = h
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 == 0 {
		goto d
	}
	if b == 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if c == 0 {
		e = j
		f = c
		goto b
	}
	if c != j&255 {
		e = j
		f = c
		goto b
	}
	p = 1
	k = l1 + p
	l = b + p
f:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if d == 0 {
		e = n
		f = d
		goto b
	}
	q = 1
	if d == n&255 {
		k = k + q
		l = l + q
		goto f
	}
	e = n
	f = d
b:
	if f-e&255 != 0 {
		goto c
	}
	o = i
e:
	return o
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, t, g)
	a = m.M
	o = s
	goto e
c:
	g = 16898171
	goto a
d:
	if l1 == b {
		o = i
		goto e
	}
	goto c
	goto c
}
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, d, b, l, n, o, e, f, c, g, h int32
	_, _ = j, o
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19576648 {
		if l1 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
			}
		}
		f = l0 + 8
		c = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = l1
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
		return 0
	}
	j = 0
	k = m.G0
	d = 16
	b = k - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937595
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn4459(m, l, n, 16855515, b)
	a = m.M
	m.G0 = b + d
	return -1
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, e, f, k, l, g, c, h, b int32
	d = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if i != 19577304 {
			b = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if j != 19577304 {
				b = d
			} else {
				e = 0
				f = 8
				k = *(*int32)(unsafe.Add(a, uint32(l0+f)))
				l = *(*int32)(unsafe.Add(a, uint32(l1+f)))
				g = Fn2344(m, k, l, 2)
				a = m.M
				if g < e {
					b = e
				} else {
					if base.B2i32(l2 == 2)^base.B2i32(g == 0) != 0 {
						c = 19571608
					} else {
						c = 19571624
					}
					h = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < h {
						b = c
					} else {
						*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
						b = c
					}
				}
			}
		}
	}
	return b
}
func Fn1029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, p, e, f, g, h, c, i, q, j, r, k, l, s, n int32
	var o, t int32
	d = 0
	b = Fn2863(m, 19577516, d)
	a = m.M
	if b == d {
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
		if p&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[9]))
			f = *(*int32)(unsafe.Add(a, uint32(e+3836)))
			g = f + 4
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			c = b + -8
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			i = b + -4
			q = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = h | q&3
			j = e + 3824
			r = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
		}
	}
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
		}
		l = 8
		*(*int32)(unsafe.Add(a, uint32(b+l))) = l0
		*(*int64)(unsafe.Add(a, uint32(b+12))) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
		s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		*(*int32)(unsafe.Add(a, uint32(b+24))) = s
		n = *(*int32)(unsafe.Add(a, uint32(l0+92)))
		o = n + 16
		*(*int32)(unsafe.Add(a, uint32(b+28))) = o
		t = *(*int32)(unsafe.Add(a, uint32(n+l)))
		*(*int32)(unsafe.Add(a, uint32(b+32))) = o + t
	}
	return b
}
func Fn1111(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, y, i, j, z, A, B, k, C, D, b, l, n int32
	var c, o, p, E, q, r, f, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(E+84)))
	r = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
	} else {
		s = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		t = F & s
		*(*int32)(unsafe.Add(a, uint32(t))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = G
		u = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
		I = *(*int32)(unsafe.Add(a, _consts[9]))
		v = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	w = K + 3752
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	}
	Fn2592(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
	a = m.M
	return
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, d, j, k, e, l, n, f, g, b int32
	c = 19620436
	if uint32(l2+-4) < 4294967294 {
		b = c
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if h != 19581192 {
			b = c
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if i != 19581192 {
				b = c
			} else {
				d = 8
				j = *(*int32)(unsafe.Add(a, uint32(l0+d)))
				k = *(*int32)(unsafe.Add(a, uint32(l1+d)))
				if j != k {
					f = 0
				} else {
					e = 12
					l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
					n = *(*int32)(unsafe.Add(a, uint32(l1+e)))
					f = base.B2i32(l == n)
				}
				if f == base.B2i32(l2 == 2) {
					g = 19571608
				} else {
					g = 19571624
				}
				b = g
			}
		}
	}
	return b
}
func Fn1151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, A, g, B, e, l, c, n, d, C, D, h, E, F int32
	var o, G, H, p, I, J, q, r, i, s, t, j, u, k, K, L int32
	var v, w, f, N, x int32
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 19619644
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	A = m.G0
	g = A - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	B = Fn4626(m, 16794836, l2, 1, 2)
	a = m.M
	if B != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = g + 16
	if f != 0 {
		goto c
	}
	x = 0
d:
	m.G0 = b + 32
	return x
c:
	N = Fn920(m, 19712808, b+20, -2147483645, 0)
	a = m.M
	x = N
	goto d
b:
	e = 1
	if l2 < e {
		f = e
		goto a
	}
	l = l2 & 3
	if uint32(l2) < 4 {
		s = 0
		t = b
		goto e
	}
	c = l1
	n = 0
	d = b
f:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	h = 4
	E = *(*int32)(unsafe.Add(a, uint32(d+h)))
	F = *(*int32)(unsafe.Add(a, uint32(c+h)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	o = 8
	G = *(*int32)(unsafe.Add(a, uint32(d+o)))
	H = *(*int32)(unsafe.Add(a, uint32(c+o)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	p = 12
	I = *(*int32)(unsafe.Add(a, uint32(d+p)))
	J = *(*int32)(unsafe.Add(a, uint32(c+p)))
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	q = 16
	r = d + q
	i = n + h
	if l2&2147483644 != i {
		c = c + q
		n = i
		d = r
		goto f
	}
	if l == 0 {
		f = e
		goto a
	}
	s = i
	t = r
e:
	j = l1 + s<<2
	u = l
	k = t
g:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	v = 4
	w = u + -1
	if w != 0 {
		j = j + v
		u = w
		k = k + v
		goto g
	}
	f = e
	goto a
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, b, d, k, l, n, o, p, c, e, f, q, r int32
	var s int32
	_ = p
	if l0 == 19582912 {
		goto e
	}
	if l2 == 0 {
		goto a
	}
	g = 148
	h = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	if h == i {
		goto c
	}
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e == 1 {
		goto d
	}
	f = 1
	q = Fn4626(m, 16927519, e, f, f)
	a = m.M
	if q != 0 {
		goto d
	}
	return 0
c:
	j = m.G0
	b = j - 16
	m.G0 = b
	d = 1
	if l2 == 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if k == 19611248 {
		goto f
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
e:
	if l2 == 0 {
		goto a
	}
	goto c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l == 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16927519
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn4454(m, o, 16804505, b)
	a = m.M
	c = n
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = Fn1175(m, l0, r)
	a = m.M
	return s
}
func Fn1179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, k, l, t, n, o, p, i, u, b, e, v, w, x, f int32
	var q, j, y, c, g, z, A, B, h, r int32
	s = m.G0
	d = s - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l == -1 {
		*(*int32)(unsafe.Add(a, uint32(d))) = k
		q = 17019508
		j = 0
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
		g = Fn5126(m, q, j)
		a = m.M
		if g < j {
			h = j
		} else {
			if g != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
				if g != 1 {
					B = Fn5128(m, c+8, c+4, 0, g)
					a = m.M
					h = B
				} else {
					A = Fn5127(m, c+8, c+4)
					a = m.M
					h = A
				}
			} else {
				h = 19619644
			}
		}
		m.G0 = c + 16
		r = h
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
		n = 16866191
		o = 16
		p = d + o
		i = 0
		u = m.G0
		b = u - o
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		e = Fn5126(m, n, i)
		a = m.M
		if e < i {
			f = i
		} else {
			if e != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
				if e != 1 {
					x = Fn5128(m, b+8, b+4, 0, e)
					a = m.M
					f = x
				} else {
					w = Fn5127(m, b+8, b+4)
					a = m.M
					f = w
				}
			} else {
				f = 19619644
			}
		}
		m.G0 = b + 16
		r = f
	}
	m.G0 = d + 32
	return r
}
func Fn1191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, G, H, p, I, d, q, J, g, h, K, L, r, s, t int32
	var j, u, v, b, N, O, P, Q, w, x, y, z, k, A, R, B int32
	var S, i, c, T, C, l, U, D, V, W, X, Y, Z, e, E, F int32
	var f int32
	_ = T
	n = 0
	o = Fn9540(m, l0)
	a = m.M
	if -1 < o {
		goto e
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, H, 16876201)
	a = m.M
	d = G
f:
	if d == 0 {
		f = n
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
g:
	J = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if h == J {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = L + -1
	Fn2386(m, h)
	a = m.M
	b = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	N = *(*int32)(unsafe.Add(a, uint32(d+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	if O&64 != 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+85))))
	if Q&64 == 0 {
		i = b
		goto b
	}
j:
	w = *(*int32)(unsafe.Add(a, _consts[9]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | R&3
	B = w + 3824
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	c = b
k:
	if c == 0 {
		f = n
		goto a
	}
	T = 0
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto l
	}
	U = Fn907(m, l, C)
	a = m.M
	e = U
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		f = e
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		f = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	f = e
a:
	return f
e:
	p = 0
	I = Fn3308(m, l0, o, 1, p, p)
	a = m.M
	d = I
	goto f
b:
	c = i
	goto k
h:
	r = Fn4590(m, 19637168, 2)
	a = m.M
	if r != 0 {
		b = r
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		i = j
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	if v != 0 {
		i = j
		goto b
	}
	Fn2323(m, l1)
	a = m.M
	i = j
	goto b
l:
	D = 4
	V = *(*int32)(unsafe.Add(a, uint32(c+D)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+87))))
	if W&D == 0 {
		X = 0
		Y = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4466(m, l, Y, 16900965)
		a = m.M
		e = X
		goto c
	}
	Z = Fn900(m, l, C, c, 0)
	a = m.M
	e = Z
	goto c
}
func Fn1196(m *base.Module, l0 int32) {
	a := m.M
	var j, c, b, k, d, e, f, g, h, l, n, i, o, p, q, r int32
	var s int32
	_ = q
	j = 0
	c = -4
	b = l0 + c
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	d = k & c
	e = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = 4
	h = f + g
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l&3 | d
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	i = n + 3824
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p & 1
	q = Fn1197(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	s = *(*int32)(unsafe.Add(a, uint32(r+160)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[18]))
	if d == c {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != c {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954339, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = l1
	p = q
	goto g
a:
	i = h
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if l < 1 {
		h = k
		goto a
	}
	g = e + 16
	n = l
h:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == c {
		goto i
	}
	o = n + -1
	if o == 0 {
		h = k
		goto a
	}
	g = g + 4
	n = o
	goto h
j:
	h = base.B2i32(c == 19638760)
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if j != 0 {
		f = j
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, b, e, n, o, p, q, r, c, f, d, g, h, i int32
	_ = r
	if l2 == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+12)))
	l = m.G0
	b = l - 16
	m.G0 = b
	e = 1
	if l2 == 0 {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if n == 19611248 {
		goto d
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	if c == 0 {
		return -1
	}
c:
	f = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	if d == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	return 0
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if o == 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn4454(m, q, 16804505, b)
	a = m.M
	c = p
	goto a
}
func Fn1244(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, q, g, h, e, f, r, s, t, c, i, u, v, j, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q+12)))
	h = Fn9547(m, g, 46)
	a = m.M
	if h != 0 {
		e = h + 1
	} else {
		e = g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if r != 1 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + 12
		Fn3245(m, l)
		a = m.M
		x = Fn3325(m, l, 16958383, k)
		a = m.M
		if -1 < x {
			y = Fn3264(m, d+12)
			a = m.M
			n = y
		} else {
			Fn3249(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(f+16)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		t = m.G0
		c = t - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		i = c + 12
		Fn3245(m, i)
		a = m.M
		u = Fn3325(m, i, 17017689, b)
		a = m.M
		if -1 < u {
			v = Fn3264(m, c+12)
			a = m.M
			j = v
		} else {
			Fn3249(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		o = j
	}
	m.G0 = b + 32
	return o
}
func Fn1246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, c, d, o, H, p, I, e, J, f, g, K, L, q, b, r int32
	var i, s, t, u, h, N, O, j, v, w, x, y, z, A, k, B int32
	var P, C, Q, l, n, D, E, R, F int32
	G = m.G0
	c = G - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	p = 3
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = c
	J = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	if g == J {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = L + -1
	Fn2386(m, g)
	a = m.M
	b = g
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	r = p
	i = b + 16
	s = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t + 4
	u = 1
	h = *(*int32)(unsafe.Add(a, uint32(t)))
	if s&u != 0 {
		j = u
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	j = int32(uint32(O&64) >> 6)
g:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	w = r + -1
	if w != 0 {
		r = w
		i = i + 4
		s = j
		goto f
	}
	if j == 0 {
		l = b
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | P&3
	C = x + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	l = b
b:
	m.G0 = e + 16
	F = l
i:
	m.G0 = c + 16
	return F
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
j:
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = E + 1
k:
	R = Fn2800(m, n, d)
	a = m.M
	F = R
	goto i
c:
	l = 0
	goto b
d:
	q = Fn4590(m, 19637168, p)
	a = m.M
	if q != 0 {
		b = q
		goto e
	}
	goto c
	goto c
}
func Fn1266(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, w, h, i, j, k, x, y, l, z, A, n, b, o int32
	var p, q, c, r, s, t, d, u, v, B, C, D int32
	_ = B
	f = 0
	g = -4
	e = l0 + g
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	h = w & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	y = *(*int32)(unsafe.Add(a, _consts[9]))
	l = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A & 1
	n = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	q = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	t = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	B = Fn1200(m, l0)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1276(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, A, i, j, k, l, B, C, n, D, E, o, b, p int32
	var q, r, c, s, t, u, d, v, w, x, e, y, z, F, G, H int32
	_ = F
	g = 0
	h = -4
	f = l0 + h
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	i = A & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	n = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	o = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	F = Fn1200(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1279(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, c, g, h, i, j, k, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 19646544 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
b:
	return e
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	switch g {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	k = Fn2333(m, c)
	a = m.M
	e = k
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = Fn2333(m, i)
	a = m.M
	return j
c:
	h = *(*int32)(unsafe.Add(a, _consts[21]))
	return h
}
func Fn1283(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, A, i, j, k, l, B, C, n, D, E, o, b, p int32
	var q, r, c, s, t, u, d, v, w, x, e, y, z, F, G, H int32
	_ = F
	g = 0
	h = -4
	f = l0 + h
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	i = A & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	n = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	o = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	F = Fn1200(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1299(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, b, k, l, n, c, o, p, q, d, r, s, t, e, u, v int32
	var w, f, x, y, z, g, A, B, C, h, D, E, F, i, G, H int32
	j = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	n = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	q = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	w = l0 + 16
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = 0
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < x {
		} else {
			y = x + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = y
			if y != 0 {
			} else {
				Fn2323(m, f)
				a = m.M
			}
		}
	}
	z = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(z)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(z))) = 0
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			if B != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	C = l0 + 28
	h = *(*int32)(unsafe.Add(a, uint32(C)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = E
			if E != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	F = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(F)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(F))) = 0
		G = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = H
			if H != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, g, d, R, S, T, U, b, h, s, V, t, u, v, W, w int32
	var x, y, e, c, X, Y, z, Z, i, aa, k, l, ab, ac, A, f int32
	var B, p, C, D, E, n, ad, ae, q, F, G, H, I, J, K, r int32
	var L, af, N, ag, j, O, P, o int32
	Q = m.G0
	g = Q - 16
	m.G0 = g
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if R != 0 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if S == 0 {
		goto h
	}
g:
	if d == 0 {
		goto i
	}
	T = Fn2002(m, d)
	a = m.M
	b = T
j:
	h = 0
	if b == h {
		e = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if s == 0 {
		goto d
	}
	V = Fn2031(m, b, 16898845, s)
	a = m.M
	if -1 < V {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = h
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = 0
b:
	if c != 0 {
		goto k
	}
	o = 0
c:
	m.G0 = g + 16
	return o
k:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = Y
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = c
	z = 3
	Z = m.G0
	i = Z - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = g
	aa = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if l == aa {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[20]))) = ac + -1
	Fn2386(m, l)
	a = m.M
	f = l
m:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	B = z
	p = f + 16
	C = 0
n:
	D = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = D + 4
	E = 1
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if C&E != 0 {
		q = E
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+85))))
	q = int32(uint32(ae&64) >> 6)
o:
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = F + 1
p:
	*(*int32)(unsafe.Add(a, uint32(p))) = n
	G = B + -1
	if G != 0 {
		B = G
		p = p + 4
		C = q
		goto n
	}
	if q == 0 {
		j = f
		goto e
	}
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = *(*int32)(unsafe.Add(a, uint32(H+3836)))
	J = I + 4
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	r = f + -8
	*(*int32)(unsafe.Add(a, uint32(K))) = r
	L = f + -4
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K | af&3
	N = H + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = I
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	j = f
e:
	m.G0 = i + 16
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		o = j
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		o = j
		goto c
	}
	Fn2323(m, c)
	a = m.M
	o = j
	goto c
a:
	c = e
	goto b
h:
	if d != 0 {
		goto q
	}
	c = 19619644
	goto b
i:
	U = Fn1927(m)
	a = m.M
	b = U
	goto j
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		c = b
		goto b
	}
	W = Fn2031(m, b, 16814247, v)
	a = m.M
	if !(W <= -1) {
		c = b
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = 0
	goto b
q:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	e = d
	goto a
f:
	j = 0
	goto e
l:
	A = Fn4590(m, 19637168, z)
	a = m.M
	if A != 0 {
		f = A
		goto m
	}
	goto f
	goto f
}
func Fn1305(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, x, h, i, j, k, l, y, z, n, A, B, C, o int32
	var b, p, q, r, c, s, t, u, d, v, w, D, E int32
	_ = D
	f = 0
	g = -4
	e = l0 + g
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	h = x & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = 4
	l = j + k
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	z = *(*int32)(unsafe.Add(a, _consts[9]))
	n = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B & 1
	C = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	o = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 52
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	D = Fn1200(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1322(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, u, v, w, e, d, j, x, f, b, k, y, z, l, n int32
	var o, p, h, q, A, r, g, s, t, B int32
	i = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if c == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[22]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, w, v, u)
		a = m.M
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	b = Fn2864(m, 19600108, j)
	a = m.M
	if b == j {
		goto a
	}
	k = 4
	y = *(*int32)(unsafe.Add(a, uint32(d+k)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	l = Fn2798(m, 1, f)
	a = m.M
	if l != 0 {
		h = l
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	g = 0
e:
	m.G0 = f + 16
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	if g != 0 {
		goto f
	}
	return 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
g:
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	A = Fn892(m, e)
	a = m.M
	if A != 0 {
		goto h
	}
	r = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = r
	g = b
	goto e
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		h = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
	h = d
	goto b
h:
	r = 461
	goto i
f:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(g+24))) = uint8(B)
	return g
}
func Fn1364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, P, l, Q, R, t, c, u, S, T, v, U, w, i, V, f int32
	var n, x, y, g, z, W, X, A, Y, B, o, p, h, Z, q, j int32
	var aa, ab, C, ac, ad, D, r, E, F, s, G, d, H, ae, af, I int32
	var ag, J, k, K, e, L, N, O int32
	b = Fn1357(m, 19601172, l0, l1, l2)
	a = m.M
	if b == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(P+124)))
	if l != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 0
	return b
d:
	return O
b:
	O = 0
	goto d
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(R+56)))
	if t == Q {
		goto e
	}
	c = t
l:
	u = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < u {
		goto f
	}
	if u != 1 {
		goto m
	}
	i = c
g:
	V = m.G0
	f = V - 16
	m.G0 = f
	if i == 0 {
		goto h
	}
	if l < 1 {
		goto h
	}
	n = 0
	x = i
n:
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == 0 {
		goto o
	}
	g = y
p:
	z = int32(*(*int8)(unsafe.Add(a, uint32(g+38))))
	if 2 < z {
		goto q
	}
	if z == 1 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(g+28)))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	A = X & -2
	Y = *(*int32)(unsafe.Add(a, uint32(A+120)))
	if uint32(A+Y<<1+128) <= uint32(W) {
		goto i
	}
q:
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if B != 0 {
		g = B
		goto p
	}
o:
	p = n + 1
r:
	h = Fn2792(m, p)
	a = m.M
	if h != 0 {
		goto s
	}
	e = 0
a:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		O = b
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
	goto b
e:
	i = 0
	goto g
f:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if w != 0 {
		c = w
		goto l
	}
	goto e
m:
	S = *(*int32)(unsafe.Add(a, uint32(c+28)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	v = T & -2
	U = *(*int32)(unsafe.Add(a, uint32(v+120)))
	if uint32(S) < uint32(v+U<<1+128) {
		goto f
	}
	i = c
	goto g
s:
	q = 0
	j = i
t:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	ab = Fn4557(m, j)
	a = m.M
	C = aa & -2
	ac = *(*int32)(unsafe.Add(a, uint32(C+80)))
	ad = *(*int32)(unsafe.Add(a, uint32(C+84)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	D = Fn5125(m, 16963174, f)
	a = m.M
	if D != 0 {
		goto u
	}
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		e = r
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		e = r
		goto a
	}
	Fn2323(m, h)
	a = m.M
	e = r
	goto a
h:
	Z = Fn2792(m, 0)
	a = m.M
	e = Z
	goto a
v:
	p = o
	goto r
i:
	o = n + 1
	if o < l {
		n = o
		x = g
		goto n
	}
	goto v
w:
	e = h
	goto a
u:
	*(*int32)(unsafe.Add(a, uint32(h+16+q<<2))) = D
	s = 0
	G = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if G == s {
		k = s
		goto c
	}
	d = G
x:
	H = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < H {
		goto j
	}
	if H != 1 {
		goto y
	}
	k = d
c:
	K = q + 1
	if K != p {
		q = K
		j = k
		goto t
	}
	goto w
z:
	k = s
	goto c
j:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if J != 0 {
		d = J
		goto x
	}
	goto z
y:
	ae = *(*int32)(unsafe.Add(a, uint32(d+28)))
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	I = af & -2
	ag = *(*int32)(unsafe.Add(a, uint32(I+120)))
	if uint32(ae) < uint32(I+ag<<1+128) {
		goto j
	}
	k = d
	goto c
}
func Fn1424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, C, n, D, i, E, o, p, F, G, q, H, d, I, j, b int32
	var f, r, s, t, h, u, v, w, x, k, y, z, c, g, A, B int32
	var e int32
	l = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if n == l {
		i = l
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+4)))
	i = D
f:
	if l1 != 0 {
		goto g
	}
	if i != 0 {
		e = -1
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, E, 16878815)
	a = m.M
	return -1
b:
	return e
g:
	o = -1
	if i != 0 {
		e = o
		goto b
	}
	p = Fn9540(m, l0)
	a = m.M
	if -1 < p {
		goto h
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, G, 16876201)
	a = m.M
	d = F
i:
	if d == 0 {
		e = o
		goto b
	}
	if l1 != 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, I, 16902401)
	a = m.M
	g = -1
c:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		e = g
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		e = g
		goto b
	}
	Fn2323(m, d)
	a = m.M
	e = g
	goto b
h:
	q = 0
	H = Fn3308(m, l0, p, 1, q, q)
	a = m.M
	d = H
	goto i
j:
	j = -1
	b = Fn2349(m, l1, 19724252)
	a = m.M
	if b == 0 {
		c = j
		goto a
	}
	f = Fn2333(m, d)
	a = m.M
	if f != 0 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = j
		goto a
	}
	s = -1
	t = r + s
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		c = s
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = -1
	goto c
a:
	g = c
	goto c
k:
	h = Fn903(m, b, f)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, f)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	if h == 0 {
		c = j
		goto a
	}
	k = 0
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		c = k
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		c = k
		goto a
	}
	Fn2323(m, h)
	a = m.M
	c = k
	goto a
}
func Fn1434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, c, d, f, g, e int32
	b = 0
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	d = Fn920(m, 19712252, c+12, -2147483647, b)
	a = m.M
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = b
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
				e = b
			} else {
				Fn2323(m, d)
				a = m.M
				e = b
			}
		}
	} else {
		e = -1
	}
	m.G0 = c + 16
	return e
}
func Fn1451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, p, q, r, d, s, t, u, h, v, w, e, i, x, j, y int32
	var k, l, n, f, g int32
	var z, A, c float64
	var o int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&1 == 0 {
		goto d
	}
	r = m.G0
	d = r - 16
	m.G0 = d
	if b != 0 {
		goto e
	}
	Fn4503(m, 16937622, 3573)
	a = m.M
	c = float64(-1)
a:
	m.G0 = d + 16
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	if base.F64_ne(c, float64(-1)) != 0 {
		g = e
		goto c
	}
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if j == i {
		k = i
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = y
f:
	if k != 0 {
		f = e
		goto b
	}
	g = e
c:
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	g = -1
	goto c
d:
	l = 19620436
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if 1073741823 < n {
		f = l
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[2])) = n + 1
	f = l
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 == 0 {
		u = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, u, 16928100)
		a = m.M
		c = float64(-1)
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(h)) {
		v = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = base.F64_convert_i32_s(v * (1 - h&3))
		goto a
	}
	z = Fn1840(m, b, d+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if !(o < 1025) {
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, w, 16799542)
		a = m.M
		c = float64(-1)
		goto a
	}
	A = Fn9437(m, z, base.I32_wrap_i64(o))
	a = m.M
	c = A
	goto a
}
func Fn1464(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	c := m.M
	var d, e, a, f, g, h, i, j, k int32
	var b, l, n, o, p, q, r, s int64
	if l2 != 0 {
		d = 0
	} else {
		d = 7
	}
	e = l1 + d
	b = base.I64_reinterpret_f64(l0)
	*(*uint8)(unsafe.Add(c, uint32(e))) = uint8(b)
	if l2 != 0 {
		a = 1
	} else {
		a = -1
	}
	f = e + a
	l = int64(uint64(b) >> 8)
	*(*uint8)(unsafe.Add(c, uint32(f))) = uint8(l)
	g = f + a
	n = int64(uint64(b) >> 16)
	*(*uint8)(unsafe.Add(c, uint32(g))) = uint8(n)
	h = g + a
	o = int64(uint64(b) >> 24)
	*(*uint8)(unsafe.Add(c, uint32(h))) = uint8(o)
	i = h + a
	p = int64(uint64(b) >> 32)
	*(*uint8)(unsafe.Add(c, uint32(i))) = uint8(p)
	j = i + a
	q = int64(uint64(b) >> 40)
	*(*uint8)(unsafe.Add(c, uint32(j))) = uint8(q)
	k = j + a
	r = int64(uint64(b) >> 48)
	*(*uint8)(unsafe.Add(c, uint32(k))) = uint8(r)
	s = int64(uint64(b) >> 56)
	*(*uint8)(unsafe.Add(c, uint32(k+a))) = uint8(s)
	return 0
}
func Fn1490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b float64
	var d, h, e, i, f, j, c, g int32
	b = Fn1450(m, l0)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto a
	}
	d = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if e == d {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = i
b:
	if f != 0 {
		return 0
	}
a:
	if !(uint64(base.I64_reinterpret_f64(b)<<1) <= 18437736874454810623) {
		return 19571624
	}
	j = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = j
	if base.F64_eq(base.F64_trunc(b), b) != 0 {
		goto c
	}
	c = 19571624
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
e:
	return c
c:
	c = 19571608
	goto d
}
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f, g int32
	c = l1 + 64
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	}
	return l1
}
func Fn1594(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1604(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, b, j, f, k, l, c, g, d int32
	h = 0
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16941038
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	f = j - e
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = f + e
	if l < 0 {
		d = h
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		if c != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
				d = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
				d = c
			}
		} else {
			d = 19619644
		}
	}
	m.G0 = b + 16
	return d
}
func Fn1615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, b, j, f, k, l, c, g, d int32
	h = 0
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16941023
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	f = j - e
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = Fn5582(m, k, 16941637, 16823176, b)
	a = m.M
	m.G0 = f + e
	if l < 0 {
		d = h
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if c != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
				d = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
				d = c
			}
		} else {
			d = 19619644
		}
	}
	m.G0 = b + 16
	return d
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 40
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = l0 + 52
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1662(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, g, h, i, c, u, v, j, w, k, x, l, y, n int32
	var d, o, p, q, r, z, A, e, f int32
	b = Fn1663(m, l0)
	a = m.M
	if b != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b+4)))
		t = *(*int32)(unsafe.Add(a, uint32(s+112)))
		g = m.T0[t].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		if g != 0 {
			f = g
		} else {
			c = 0
			u = *(*int32)(unsafe.Add(a, _consts[24]))
			v = *(*int32)(unsafe.Add(a, _consts[4]))
			j = *(*int32)(unsafe.Add(a, uint32(v+88)))
			if j == c {
				k = c
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(j+4)))
				k = w
			}
			x = Fn4470(m, k, u)
			a = m.M
			if x == 0 {
				f = c
			} else {
				l = 0
				y = *(*int32)(unsafe.Add(a, _consts[4]))
				n = y + 88
				d = *(*int32)(unsafe.Add(a, uint32(n)))
				*(*int32)(unsafe.Add(a, uint32(n))) = l
				if d == l {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < o {
					} else {
						p = o + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = p
						if p != 0 {
						} else {
							Fn2323(m, d)
							a = m.M
						}
					}
				}
				q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				r = *(*int32)(unsafe.Add(a, _consts[22]))
				if q != 0 {
					A = Fn903(m, r, q)
					a = m.M
					e = A
				} else {
					z = Fn888(m, r)
					a = m.M
					e = z
				}
				if e != 0 {
					Fn4456(m, e)
					a = m.M
				} else {
				}
				f = c
			}
		}
		return f
	}
	return 0
}
func Fn1666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 19714772
	D = m.G0
	f = D - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == B {
		goto d
	}
	e = p
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto f
	}
	if q == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	r = F & -2
	G = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+G<<1+128) <= uint32(E) {
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto e
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = H + 3844
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = Fn510(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, K, n)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	w = 16866197
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn5126(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 19619644
a:
	m.G0 = b + 16
	A = h
k:
	m.G0 = d + 32
	return A
c:
	t = e + 16
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	z = 17019514
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn5126(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 19619644
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn5127(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn5127(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn1668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, d, n, E, f, o, p, e, q, F, G, r, H, s, I int32
	var t, J, K, L, u, v, w, x, y, z, k, N, b, g, O, P int32
	var Q, h, A, l, R, c, i, S, T, U, j, B int32
	C = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	n = 19714772
	E = m.G0
	f = E - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == C {
		goto e
	}
	e = p
f:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto g
	}
	if q == 1 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+28)))
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	r = G & -2
	H = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+H<<1+128) <= uint32(F) {
		goto c
	}
g:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto f
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = I + 3844
h:
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	K = Fn510(m, J, n, f+12)
	a = m.M
	if K != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, L, n)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	x = 17018011
	y = 16
	z = d + y
	k = 0
	N = m.G0
	b = N - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	g = Fn5126(m, x, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 19619644
a:
	m.G0 = b + 16
	B = h
k:
	m.G0 = d + 32
	return B
c:
	t = e + 16
	goto h
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	A = 17019514
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	i = Fn5126(m, A, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 19619644
b:
	m.G0 = c + 16
	B = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn5127(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn5127(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn1672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, A, e, g, n, B, C, D, b, E, F, G, H, I, J int32
	var K, h, o, p, c, q, r, i, L, N, s, O, t, P, u, Q int32
	var v, j, w, x, y, z, R, S, k, l int32
	_ = J
	d = Fn1663(m, l0)
	a = m.M
	if d == 0 {
		return 0
	}
	f = 0
	A = m.G0
	e = A - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == f {
		goto e
	}
	b = Fn2348(m, d, 16891558)
	a = m.M
	if b != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = e + 16
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	if c != 0 {
		l = c
		goto d
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[24]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if s == i {
		t = i
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = O
g:
	P = Fn4470(m, t, L)
	a = m.M
	if P == 0 {
		l = i
		goto d
	}
	u = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	v = Q + 88
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	if j == u {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto b
	}
	Fn2323(m, j)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, _consts[22]))
	if y != 0 {
		goto h
	}
	R = Fn888(m, z)
	a = m.M
	k = R
i:
	if k != 0 {
		goto j
	}
k:
	l = i
d:
	return l
e:
	n = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if n == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if B != 0 {
		c = 0
		goto a
	}
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, g, D, 16896653)
	a = m.M
	c = C
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	E = Fn2373(m, b)
	a = m.M
	if E != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4459(m, g, I, 16904163, e)
	a = m.M
	h = H
n:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		c = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	c = h
	goto a
m:
	K = Fn910(m, g, b, f, f)
	a = m.M
	h = K
	goto n
h:
	S = Fn903(m, z, y)
	a = m.M
	k = S
	goto i
j:
	Fn4456(m, k)
	a = m.M
	goto k
}
func Fn1685(m *base.Module, l0 int32) {
	a := m.M
	var g, h, f, A, i, j, k, l, B, C, n, D, E, o, b, p int32
	var q, r, c, s, t, u, d, v, w, x, e, y, z, F, G int32
	g = 0
	h = -4
	f = l0 + h
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	i = A & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	C = *(*int32)(unsafe.Add(a, _consts[9]))
	n = C + 3824
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + -1
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E & 1
	o = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b == g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	r = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
		s = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = t
			if t != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	u = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(u)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = w
			if w != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	x = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				Fn2323(m, e)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+160)))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&2 == 0 {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, h, 16785342)
		a = m.M
		return g
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(i) <= uint32(l1) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(j+l1<<2)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return d
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[25]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, n, l, 19697728)
	a = m.M
	d = k
	goto a
}
func Fn1701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, i, x, j, g, y, d, e, b, k, l, n, f, o, z int32
	var p, A, q, r, s, B, h, t, C, D, u, c, E, F, G int32
	_, _, _ = A, C, G
	if l1 == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if w&33554432 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if x <= g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = g + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(y+g<<2))) = l1
	return 0
a:
	C = 0
	D = m.G0
	u = 16
	c = D - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 569
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn4459(m, E, F, 16855515, c)
	a = m.M
	m.G0 = c + u
	return -1
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = e + 1
	if d < b {
		goto b
	}
	if d < 33 {
		goto g
	}
	if b < d>>1 {
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(B+e<<2))) = l1
	h = 0
d:
	t = h
h:
	return t
b:
	k = -4
	l = (e + b>>3 + 7) & k
	if l-b < 1 {
		goto i
	}
	n = l
j:
	if b != 0 {
		goto k
	}
	f = 0
l:
	if 536870911 < uint32(f) {
		goto m
	}
	o = l0 + 12
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	p = Fn2581(m, z, f<<2)
	a = m.M
	if p != 0 {
		goto n
	}
m:
	if d <= b {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(o))) = p
	goto c
i:
	n = e&k + 4
	goto j
k:
	f = n
	goto l
o:
	A = Fn4493(m)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		h = -1
		goto d
	}
	r = -1
	s = q + r
	*(*int32)(unsafe.Add(a, uint32(l1))) = s
	if s != 0 {
		h = r
		goto d
	}
	Fn2323(m, l1)
	a = m.M
	t = -1
	goto h
}
func Fn1702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, L, b, r, s, t, u, N, v, w, O, x, y, P, h, Q int32
	var R, i, z, A, B, C, S, D, E, T, F, G, U, j, V, W int32
	var k, H, c, d, l, n, I, J, e, o, p, f, K, X, Y, Z int32
	var aa, q int32
	_ = X
	g = 0
	L = m.G0
	b = L - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2147483647
	r = b + 12
	if l1 == 19619644 {
		h = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t != 19610276 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(u) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	v = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = N * (v - u&3)
	i = v
d:
	if i == 0 {
		q = g
		goto e
	}
	z = b + 8
	if l2 == 19619644 {
		j = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if B != 19610276 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 15 < uint32(C) {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	D = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = S * (D - C&3)
	k = D
g:
	if k == 0 {
		q = g
		goto e
	}
	H = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+H)))
	d = b + 12
	l = b + H
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if -1 < n {
		goto n
	}
	I = n + c
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if -1 < I {
		goto h
	}
	J = 0
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = J
h:
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if -1 < e {
		goto p
	}
	o = e + c
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	if -1 < o {
		f = o
		goto i
	}
	p = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	f = p
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if K < f {
		goto r
	}
s:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aa = Fn1703(m, l0, Y, Z)
	a = m.M
	q = aa
e:
	m.G0 = b + 16
	return q
j:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, s, R, 16920040)
	a = m.M
	i = Q
	goto d
a:
	i = h
	goto d
c:
	w = *(*int32)(unsafe.Add(a, uint32(t+48)))
	if w == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+132)))
	if O == 0 {
		goto j
	}
	x = Fn507(m, l1, 0)
	a = m.M
	if x != -1 {
		goto k
	}
	y = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if y == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if P != 0 {
		h = 0
		goto a
	}
k:
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	h = 1
	goto a
l:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, A, W, 16920040)
	a = m.M
	k = V
	goto g
b:
	k = j
	goto g
f:
	E = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if E == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(E+132)))
	if T == 0 {
		goto l
	}
	F = Fn507(m, l2, 0)
	a = m.M
	if F != -1 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if G == 0 {
		goto m
	}
	U = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if U != 0 {
		j = 0
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(z))) = F
	j = 1
	goto b
n:
	if n < c {
		goto h
	}
	J = 0 + c
	goto o
p:
	if e < c {
		f = e
		goto i
	}
	p = 0 + c
	goto q
r:
	X = base.I32_div_s(f+(K^-1), int32(1))
	goto s
}
func Fn1728(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, o, f, b, p, q, r, g, e, h, c, d, s, t int32
	var i, j int32
	_, _ = n, r
	if l0 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if l&2 != 0 {
		goto c
	}
b:
	n = 0
	o = m.G0
	f = 16
	b = o - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937432
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3269
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4459(m, p, q, 16855515, b)
	a = m.M
	m.G0 = b + f
	return -1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g < 2 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = e + g<<2 + -4
	if uint32(h) <= uint32(e) {
		goto a
	}
	c = e
	d = h
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	i = c + 4
	j = d + -4
	if uint32(i) < uint32(j) {
		c = i
		d = j
		goto d
	}
a:
	return 0
}
func Fn1783(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, b, r, s, t, u, f, g, v, w, l, e int32
	var x, n, h, c, o, p int32
	_, _ = t, x
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = d & 3
	j = q * (1 - i)
	if uint32(j+-1025) < 4294966266 {
		k = i
		goto a
	}
	return j<<4 + 19674560
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, s, 16845704)
	a = m.M
	c = r
b:
	if c != 0 {
		goto f
	}
	return 0
d:
	k = d & 3
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k | d&-8
	o = b << 2
	if o == 0 {
		goto g
	}
	p = 12
	base.MemoryCopy(m, c+p, l0+p, o)
g:
	return c
e:
	t = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	u = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = w + -1
	Fn2386(m, g)
	a = m.M
	h = g
h:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto i
	}
	l = 1
j:
	e = Fn2589(m, l<<2+12)
	a = m.M
	if e == 0 {
		x = Fn4493(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = n + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto h
i:
	l = b
	goto j
}
func Fn1836(m *base.Module, l0 int32) {
	a := m.M
	var c, p, j, y, z, A, f, g, B, C, d, D, q, h, k, r int32
	var s, l, i, n, e, t, u int32
	var b, v, w, o, x int64
	_ = D
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y == 1 {
		*(*int32)(unsafe.Add(a, uint32(p))) = 2 - j&3 | j&-8
		return
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+12)))
	b = 0 - base.I64_extend_i32_s((1-j&3)*z)
	if 1029 < uint64(b+5) {
		goto c
	}
	e = base.I32_wrap_i64(b)<<4 + 19674560
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
b:
	return
c:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto d
	}
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == A {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = C + -1
	Fn2386(m, g)
	a = m.M
	h = g
f:
	k = base.I32_wrap_i64(b)
	r = k >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = k ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(h+s))) = int32(uint32(k)>>30)&2 | s
	e = h
	goto a
d:
	v = b >> 63
	w = b ^ v - v
	if uint64(w) < 1152921504606846976 {
		goto g
	}
	l = 3
h:
	i = Fn1781(m, l)
	a = m.M
	if i != 0 {
		goto i
	}
	e = 0
	goto a
e:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		D = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = q + 1
j:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = l<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	n = i + 12
	o = w
k:
	*(*int32)(unsafe.Add(a, uint32(n))) = base.I32_wrap_i64(o) & 1073741823
	x = int64(uint64(o) >> 30)
	if x != 0 {
		n = n + 4
		o = x
		goto k
	}
	e = i
	goto a
g:
	l = 2
	goto h
}
func Fn1892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, l, B, C, D, E, n, F, d, e, G, f, g, H, I int32
	var o, p, q, j, r, s, b, J, K, L, N, t, u, v, w, k int32
	var x, O, y, P, h, z, i int32
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 19620436
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 == 0 {
		i = l
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&1 == 0 {
		i = l
		goto b
	}
	n = 0
	F = Fn1893(m, l0, l1, c+12, c+8)
	a = m.M
	if F < n {
		i = n
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	if g == G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = I + -1
	Fn2386(m, g)
	a = m.M
	b = g
e:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+85))))
	if K&64 != 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+85))))
	if N&64 == 0 {
		h = b
		goto a
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	x = b + -4
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | O&3
	y = t + 3824
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	z = b
g:
	i = z
b:
	m.G0 = c + 16
	return i
a:
	z = h
	goto g
d:
	o = Fn4590(m, 19637168, 2)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, d)
	a = m.M
c:
	j = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		h = j
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		h = j
		goto a
	}
	Fn2323(m, e)
	a = m.M
	h = j
	goto a
}
func Fn1896(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, F, G, i, j, H, I, f, J, u, k, p, v, w, q, l int32
	var r, g, b, K, L, N, O, n, o, P, Q, x, h, R, y, s int32
	var e, z, A, B int32
	var c, C, D, t, E int64
	_, _, _ = J, N, R
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = 0 - base.I64_extend_i32_s(F*(1-d&3))
	if 1029 < uint64(c+5) {
		goto e
	}
	g = base.I32_wrap_i64(c)<<4 + 19674560
a:
	return g
d:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, L, 16845704)
	a = m.M
	e = K
b:
	if e != 0 {
		goto g
	}
	return 0
e:
	if uint64(c+-1073741824) < 18446744071562067969 {
		goto h
	}
	G = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == G {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = I + -1
	Fn2386(m, j)
	a = m.M
	k = j
j:
	p = base.I32_wrap_i64(c)
	v = p >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = p ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(k+w))) = int32(uint32(p)>>30)&2 | w
	g = k
	goto a
h:
	C = c >> 63
	D = c ^ C - C
	if uint64(D) < 1152921504606846976 {
		goto k
	}
	q = 3
l:
	l = Fn1781(m, q)
	a = m.M
	if l != 0 {
		goto m
	}
	g = 0
	goto a
i:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		J = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
n:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = q<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	r = l + 12
	t = D
o:
	*(*int32)(unsafe.Add(a, uint32(r))) = base.I32_wrap_i64(t) & 1073741823
	E = int64(uint64(t) >> 30)
	if E != 0 {
		r = r + 4
		t = E
		goto o
	}
	g = l
	goto a
k:
	q = 2
	goto l
g:
	z = e + 8
	*(*int32)(unsafe.Add(a, uint32(z))) = d & -5
	A = b << 2
	if A == 0 {
		goto p
	}
	B = 12
	base.MemoryCopy(m, e+B, l0+B, A)
p:
	*(*int32)(unsafe.Add(a, uint32(z))) = 2 - d&3 | d&-8
	return e
f:
	N = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	O = 0
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == O {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = Q + -1
	Fn2386(m, o)
	a = m.M
	s = o
q:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = b<<3 | base.B2i32(b == 0)
	e = s
	goto b
c:
	if 1 < uint32(b) {
		goto r
	}
	x = 1
s:
	h = Fn2589(m, x<<2+12)
	a = m.M
	if h == 0 {
		R = Fn4493(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y + 1
t:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	s = h
	goto q
r:
	x = b
	goto s
}
func Fn1902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 19620436
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		l = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		l = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(q) {
		goto c
	}
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	s = 1
	t = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	b = base.I64_extend_i32_s(E * (s - q&t) & (F * (s - p&t)))
	if 1029 < uint64(b+5) {
		goto d
	}
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
b:
	return l
c:
	K = Fn1903(m, l0, 38, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = I + -1
	Fn2386(m, f)
	a = m.M
	g = f
g:
	i = base.I32_wrap_i64(b)
	v = i >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = i ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(g+w))) = int32(uint32(i)>>30)&2 | w
	d = g
	goto a
e:
	x = b >> 63
	y = b ^ x - x
	if uint64(y) < 1152921504606846976 {
		goto h
	}
	j = 3
i:
	h = Fn1781(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	k = h + 12
	n = y
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(n) & 1073741823
	z = int64(uint64(n) >> 30)
	if z != 0 {
		k = k + 4
		n = z
		goto l
	}
	d = h
	goto a
h:
	j = 2
	goto i
}
func Fn1904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 19620436
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		l = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		l = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(q) {
		goto c
	}
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	s = 1
	t = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	b = base.I64_extend_i32_s(E*(s-q&t) ^ F*(s-p&t))
	if 1029 < uint64(b+5) {
		goto d
	}
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
b:
	return l
c:
	K = Fn1903(m, l0, 94, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = I + -1
	Fn2386(m, f)
	a = m.M
	g = f
g:
	i = base.I32_wrap_i64(b)
	v = i >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = i ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(g+w))) = int32(uint32(i)>>30)&2 | w
	d = g
	goto a
e:
	x = b >> 63
	y = b ^ x - x
	if uint64(y) < 1152921504606846976 {
		goto h
	}
	j = 3
i:
	h = Fn1781(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	k = h + 12
	n = y
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(n) & 1073741823
	z = int64(uint64(n) >> 30)
	if z != 0 {
		k = k + 4
		n = z
		goto l
	}
	d = h
	goto a
h:
	j = 2
	goto i
}
func Fn1905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 19620436
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		l = o
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		l = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(p) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(q) {
		goto c
	}
	r = 12
	E = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	s = 1
	t = 3
	F = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	b = base.I64_extend_i32_s(E*(s-q&t) | F*(s-p&t))
	if 1029 < uint64(b+5) {
		goto d
	}
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
b:
	return l
c:
	K = Fn1903(m, l0, 124, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = I + -1
	Fn2386(m, f)
	a = m.M
	g = f
g:
	i = base.I32_wrap_i64(b)
	v = i >> 31
	*(*int32)(unsafe.Add(a, uint32(g+12))) = i ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(g+w))) = int32(uint32(i)>>30)&2 | w
	d = g
	goto a
e:
	x = b >> 63
	y = b ^ x - x
	if uint64(y) < 1152921504606846976 {
		goto h
	}
	j = 3
i:
	h = Fn1781(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
k:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	g = c
	goto g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = j<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	k = h + 12
	n = y
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = base.I32_wrap_i64(n) & 1073741823
	z = int64(uint64(n) >> 30)
	if z != 0 {
		k = k + 4
		n = z
		goto l
	}
	d = h
	goto a
h:
	j = 2
	goto i
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, d, t, j, e, f, k, l, n, g, o, u, p, h, i int32
	var v, w, q, b, x, y, z, A, B, r int32
	_, _, _ = v, z, A
	s = m.G0
	c = s - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19614240 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if t&536870912 != 0 {
		goto a
	}
	j = 19614240
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto d
	}
	f = d
e:
	if f != j {
		goto f
	}
	i = 1
c:
	if i != 0 {
		goto a
	}
	v = 0
	w = m.G0
	q = 16
	b = w - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2497
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn4459(m, x, y, 16855515, b)
	a = m.M
	m.G0 = b + q
	r = 0
g:
	m.G0 = c + 16
	return r
a:
	A = Fn1934(m, l0, l1, l2, c+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = B
	goto g
b:
	i = h
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if n < 1 {
		h = l
		goto b
	}
	g = e + 16
	o = n
h:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if u == j {
		goto i
	}
	p = o + -1
	if p == 0 {
		h = l
		goto b
	}
	g = g + 4
	o = p
	goto h
j:
	h = 0
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if k != 0 {
		f = k
		goto e
	}
	goto j
i:
	i = 1
	goto c
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, c, j, a, f, g, h, d, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1934(m, l0, l1, l2, c+12)
	b = m.M
	if j != -3 {
		a = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if a != 0 {
			g = 1
			h = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < h {
				d = g
				e = a
			} else {
				*(*int32)(unsafe.Add(b, uint32(a))) = h + 1
				d = g
				e = a
			}
		} else {
			f = 0
			d = f
			e = f
		}
	} else {
		d = -1
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	m.G0 = c + 16
	return d
}
func Fn1953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var i, c, j, a, f, g, h, d, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = Fn1934(m, l0, l1, l2, c+12)
	b = m.M
	if j != -3 {
		a = *(*int32)(unsafe.Add(b, uint32(c)+12))
		if a != 0 {
			g = 1
			h = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < h {
				d = g
				e = a
			} else {
				*(*int32)(unsafe.Add(b, uint32(a))) = h + 1
				d = g
				e = a
			}
		} else {
			f = 0
			d = f
			e = f
		}
	} else {
		d = -1
		e = 0
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = e
	m.G0 = c + 16
	return d
}
func Fn1999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, q, i, d, e, j, k, l, f, n, r, o, g, h, s, t int32
	var u, p, b, v, w, x, y int32
	_, _ = t, x
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if q&536870912 != 0 {
		goto e
	}
d:
	if c == 19614240 {
		goto f
	}
	i = 19614240
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto g
	}
	e = c
h:
	if e != i {
		goto i
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
f:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, s, 16789825)
	a = m.M
	return -1
e:
	y = Fn1983(m, l0, l1, 1, 0)
	a = m.M
	return y
b:
	t = 0
	u = m.G0
	p = 16
	b = u - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4459(m, v, w, 16855515, b)
	a = m.M
	m.G0 = b + p
	return -1
a:
	h = g
	goto c
g:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto k
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto j
l:
	g = 0
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto h
	}
	goto l
k:
	h = 1
	goto c
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, r, i, d, e, j, k, l, f, n, s, o, g, h, t, u int32
	var v, p, b, w, x, y, q, z int32
	_, _ = u, y
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l1 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if r&536870912 != 0 {
		goto e
	}
d:
	if c == 19614240 {
		goto f
	}
	i = 19614240
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto g
	}
	e = c
h:
	if e != i {
		goto i
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
f:
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, t, 16789825)
	a = m.M
	return -1
e:
	q = 0
	z = Fn1983(m, l0, l1, base.B2i32(l2 != q), q)
	a = m.M
	return z
b:
	u = 0
	v = m.G0
	p = 16
	b = v - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn4459(m, w, x, 16855515, b)
	a = m.M
	m.G0 = b + p
	return -1
a:
	h = g
	goto c
g:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == i {
		goto k
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto j
l:
	g = 0
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto h
	}
	goto l
k:
	h = 1
	goto c
}
func Fn2001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, q, i, d, e, j, k, l, f, n, r, o, g, h, s, t int32
	var u, p, b, v, w, x, y int32
	_, _ = t, x
	if l0 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l1 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if q&536870912 != 0 {
		goto e
	}
d:
	if c == 19614240 {
		goto f
	}
	i = 19614240
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto g
	}
	e = c
h:
	if e != i {
		goto i
	}
	h = 1
c:
	if h == 0 {
		goto b
	}
f:
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, s, 16789825)
	a = m.M
	return -1
e:
	y = Fn1983(m, l0, l1, 2, l2)
	a = m.M
	return y
b:
	t = 0
	u = m.G0
	p = 16
	b = u - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937485
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4459(m, v, w, 16855515, b)
	a = m.M
	m.G0 = b + p
	return -1
a:
	h = g
	goto c
g:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
j:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto k
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto j
l:
	g = 0
	goto a
i:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto h
	}
	goto l
k:
	h = 1
	goto c
}
func Fn2005(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, e, O, P, q, r, o, s, t, Q, R, u, v, b, w int32
	var S, p, T, x, f, U, g, y, h, z, A, i, B, C, D, j int32
	var E, k, F, G, l, H, I, J, V, W, n, K, X, c, L int32
	N = 0
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	if e == N {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34]))) = P + -1
	Fn2386(m, e)
	a = m.M
	c = e
j:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(c+28))) = L
	*(*int32)(unsafe.Add(a, uint32(c+24))) = l0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = L
	return c
i:
	q = 19611248
	r = 0
	o = *(*int32)(unsafe.Add(a, _consts[30]))
	s = *(*int32)(unsafe.Add(a, _consts[31]))
	if o&4 == r {
		v = s
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[32]))
	Q = *(*int32)(unsafe.Add(a, uint32(t+16)))
	R = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = Q + R
	v = s + u<<2 + (u+3)&-4 + 4
k:
	b = Fn4589(m, v, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != r))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = w + 1
l:
	Fn2386(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
	if S&4 == 0 {
		goto h
	}
	Fn2054(m, b, q)
	a = m.M
h:
	if b != 0 {
		c = b
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + -1
	if p != 1 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	x = int32(1) << (uint(T) % 32)
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if U == 0 {
		goto m
	}
	if f < 1 {
		goto b
	}
	g = int32(int64(x)+int64(l0)) + 24
	y = f
n:
	h = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	if h == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	D = y + -1
	if D != 0 {
		g = g + 8
		y = D
		goto n
	}
b:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if V != 3 {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
	if W != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	if 79 < uint32(K) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35]))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[36]))) = l0
o:
	return 0
a:
	goto o
m:
	if f < 1 {
		goto b
	}
	j = int32(int64(x)+int64(l0)) + 28
	E = f
p:
	k = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k == 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto f
	}
	Fn2323(m, k)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, l)
	a = m.M
g:
	J = E + -1
	if J != 0 {
		j = j + 12
		E = J
		goto p
	}
	goto b
e:
	Fn2582(m, l0)
	a = m.M
	goto a
}
func Fn2010(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, c, k, l, n, o, p, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if h == 0 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b+16)))
		j = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = (i+j)<<2 + d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 1 {
		f = c
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
		o = base.I32_div_u_s(int32(2)<<(uint(n)%32), int32(3))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
		if p != 0 {
			e = 8
		} else {
			e = 12
		}
		f = int32(int64(c)+int64(int32(1)<<(uint(l)%32))) + o*e + 20
	}
	return f
}
func Fn2013(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, c, k, l, n, o, p, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if h == 0 {
		c = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b+16)))
		j = *(*int32)(unsafe.Add(a, uint32(b+12)))
		c = (i+j)<<2 + d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 1 {
		f = c
	} else {
		l = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
		n = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
		o = base.I32_div_u_s(int32(2)<<(uint(n)%32), int32(3))
		p = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
		if p != 0 {
			e = 8
		} else {
			e = 12
		}
		f = int32(int64(c)+int64(int32(1)<<(uint(l)%32))) + o*e + 20
	}
	return f
}
func Fn2054(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, g, h, l, i, n, b, o, d, j, p, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	f = e + 12
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c < 2 {
		h = c
	} else {
		g = c + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		h = g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = 16
	n = *(*int32)(unsafe.Add(a, uint32(l+i)))
	b = l0 + n
	o = *(*int32)(unsafe.Add(a, uint32(e+i)))
	d = o + h
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(b+3))) = uint8(j)
	p = 256
	*(*uint16)(unsafe.Add(a, uint32(b+j))) = uint16(p)
	if d == 0 {
	} else {
		k = d << 2
		if k == 0 {
		} else {
			base.MemoryFill(m, b+4, int32(0), k)
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0+-12))) = 0
	return
}
func Fn2075(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, k, e int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	if uint32(l0) <= 7 {
		goto a
	}
	d = 16935245
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = Fn4454(m, j, d, b)
	a = m.M
	e = -1
c:
	m.G0 = b + 16
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = 0
	e = g
	goto c
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	c = h + l0<<2
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	if i != 0 {
		goto d
	}
	d = 16935095
	goto b
}
func Fn2086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, n, w, x, y, j, z, A, B, C, D, o, b, E, g int32
	var h, F, G, e, H, p, i, q, r, d, I, s, t, k, l, u int32
	var f int32
	_, _ = H, I
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(v+16)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if w == 0 {
		j = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+16)))
	y = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = (x+y)<<2 + n
b:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if z != 1 {
		b = j
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	C = base.I32_div_u_s(int32(2)<<(uint(B)%32), int32(3))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c+6))))
	if D != 0 {
		goto d
	}
	o = 12
e:
	b = int32(int64(j)+int64(int32(1)<<(uint(A)%32))) + C*o + 20
c:
	if 1029 < uint32(b+5) {
		goto f
	}
	f = b<<4 + 19674560
a:
	return f
d:
	o = 8
	goto e
f:
	if 2147483646 < uint32(b+1073741823) {
		goto g
	}
	E = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if h == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = G + -1
	Fn2386(m, h)
	a = m.M
	i = h
i:
	q = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(i+r))) = int32(uint32(b)>>30)&2 | r
	f = i
	goto a
g:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	I = Fn4493(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		H = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	p = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = p + 1
k:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	t = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = t + 1
l:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	k = d + 12
	l = b ^ s - s
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		k = k + 4
		l = u
		goto m
	}
	f = d
	goto a
}
func Fn2088(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto a
	}
	f = Fn4626(m, 16791969, l2, 1, 2)
	a = m.M
	if f != 0 {
		goto a
	}
	d = 0
b:
	m.G0 = b + 16
	return d
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		c = 19619644
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = h
c:
	i = Fn1998(m, l0, g, c, b+12, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = j
	goto b
}
func Fn2115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, b, g, h, i, j, k, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		c = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if f == 0 {
		goto c
	}
	b = f
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i != 0 {
		b = i
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	c = k
a:
	return c
}
func Fn2160(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, l, f, g, h, i, n, j, o, p, k, q, r int32
	c = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&1 != 0 {
	} else {
		e = -4
		b = l0 + e
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		f = l & e
		g = l0 + -8
		h = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(f))) = h
		i = h + 4
		n = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = n&3 | f
		j = 1
		*(*int32)(unsafe.Add(a, uint32(c))) = d | j
		o = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = o
		p = *(*int32)(unsafe.Add(a, _consts[9]))
		k = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = r & j
		Fn519(m, l0+16)
		a = m.M
	}
	return 0
}
func Fn2190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, e, c, f, d, a, g, h, i, l, n, j int32
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	d = l1 + e
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if f == 1 {
		i = d
		goto b
	}
a:
	a = 0
	g = 1
	h = Fn4625(m, d, f, l2, a, 19618016, g, g, a, a, c+12)
	b = m.M
	if h == a {
		j = a
		goto c
	}
	i = h
b:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = Fn2167(m, l, 284)
	b = m.M
	j = n
c:
	m.G0 = c + 16
	return j
}
func Fn2217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if e&1 == 0 {
		goto b
	}
a:
	f = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, g, 16795957)
	a = m.M
	return f
b:
	if c&32 != 0 {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, i, 16782719)
		a = m.M
		return h
	}
	b = Fn2162(m, d, l0+28)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	return b
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, c, d, e, f, g, h, b int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+9))))
	if j&2 == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn2271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, n, o, h, p, b, q, d, f, i, j, k, l, c int32
	e = -1
	g = Fn9540(m, l1)
	a = m.M
	if e < g {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, o, 16876201)
	a = m.M
	b = n
d:
	if b == 0 {
		c = e
		goto a
	}
	q = Fn2355(m, l0, 19700160, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto e
	}
	if 1073741823 < d {
		c = e
		goto a
	}
	f = -1
	i = d + f
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i == 0 {
		l = f
		goto b
	}
	c = f
a:
	return c
c:
	h = 0
	p = Fn3308(m, l1, g, 1, h, h)
	a = m.M
	b = p
	goto d
b:
	Fn2323(m, b)
	a = m.M
	c = l
	goto a
e:
	if 1073741823 < d {
		c = 0
		goto a
	}
	j = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = 0
	if j != 0 {
		c = k
		goto a
	}
	l = k
	goto b
}
func Fn2278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, i, d, e, j, k, l, f, n, r, o, g, h, s int32
	var t, u, p int32
	_ = t
	q = m.G0
	b = q - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto b
	}
	i = 19619052
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
c:
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = Fn4454(m, s, 16954623, b)
	a = m.M
	p = -1
g:
	m.G0 = b + 16
	return p
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	p = 0
	goto g
a:
	h = g
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto h
j:
	g = 0
	goto a
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto j
i:
	h = 1
	goto c
}
func Fn2280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, r, b, c, j, d, e, k, l, n, f, o, s, p, g, h int32
	var t, u, v, q int32
	_ = u
	i = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 19619052 {
		goto b
	}
	j = 19619052
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != j {
		goto f
	}
	h = 1
c:
	if h != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4454(m, t, 16954623, b)
	a = m.M
	q = -1
g:
	m.G0 = b + 16
	return q
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	q = i
	goto g
a:
	h = g
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if n < 1 {
		g = l
		goto a
	}
	f = d + 16
	o = n
h:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == j {
		goto i
	}
	p = o + -1
	if p == 0 {
		g = l
		goto a
	}
	f = f + 4
	o = p
	goto h
j:
	g = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if k != 0 {
		e = k
		goto e
	}
	goto j
i:
	h = 1
	goto c
}
func Fn2290(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, f, j, d, e, g, h, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		f = Fn2340(m, l0, 19705108, b+12)
		a = m.M
		if f < 1 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = Fn2345(m, j)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)+12))
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < g {
				c = d
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = h
				if h != 0 {
					c = d
				} else {
					Fn2323(m, e)
					a = m.M
					c = d
				}
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn2291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, f, j, d, e, g, h, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		f = Fn2340(m, l0, 19705816, b+12)
		a = m.M
		if f < 1 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = Fn597(m, j, l1)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)+12))
			g = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < g {
				c = d
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = h
				if h != 0 {
					c = d
				} else {
					Fn2323(m, e)
					a = m.M
					c = d
				}
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn2312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, q, e, f, r, s, t, g, u, D, v, h, i, j, w int32
	var k, l, x, y, z, n, A, E, B, o, p, C, F, G, H, b int32
	c = 19620436
	if l2&-2 != 2 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19619432 {
		goto f
	}
	q = 19619432
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto g
	}
	f = d
h:
	if f != q {
		goto i
	}
	i = 1
d:
	if i == 0 {
		b = c
		goto a
	}
f:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 19619432 {
		goto j
	}
	w = 19619432
	k = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if k != 0 {
		goto k
	}
	l = j
l:
	if l != w {
		goto m
	}
	p = 1
e:
	if p == 0 {
		b = c
		goto a
	}
j:
	C = 8
	F = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	H = Fn2341(m, F, G, l2)
	a = m.M
	b = H
a:
	return b
b:
	i = h
	goto d
g:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if t < 1 {
		h = s
		goto b
	}
	g = e + 16
	u = t
n:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if D == q {
		goto o
	}
	v = u + -1
	if v == 0 {
		h = s
		goto b
	}
	g = g + 4
	u = v
	goto n
p:
	h = 0
	goto b
i:
	r = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if r != 0 {
		f = r
		goto h
	}
	goto p
o:
	i = 1
	goto d
c:
	p = o
	goto e
k:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if z < 1 {
		o = y
		goto c
	}
	n = k + 16
	A = z
q:
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	if E == w {
		goto r
	}
	B = A + -1
	if B == 0 {
		o = y
		goto c
	}
	n = n + 4
	A = B
	goto q
s:
	o = 0
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if x != 0 {
		l = x
		goto l
	}
	goto s
r:
	p = 1
	goto e
}
func Fn2316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, l, E, F, n, G, d, H, e, f, I, J, o, b, p int32
	var h, q, r, s, g, K, L, i, t, u, v, w, x, y, j, z int32
	var N, A, O, k, B, C int32
	D = m.G0
	c = D - 16
	m.G0 = c
	l = 19731580
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l
	n = 3
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	H = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if f == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = J + -1
	Fn2386(m, f)
	a = m.M
	b = f
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	p = n
	h = b + 16
	q = 0
f:
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 4
	s = 1
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if q&s != 0 {
		i = s
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+85))))
	i = int32(uint32(L&64) >> 6)
g:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	u = p + -1
	if u != 0 {
		p = u
		h = h + 4
		q = i
		goto f
	}
	if i == 0 {
		k = b
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	z = b + -4
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | N&3
	A = v + 3824
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	k = b
a:
	m.G0 = d + 16
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, _consts[39])) = C
	if C != 0 {
		goto b
	}
	Fn2323(m, l)
	a = m.M
b:
	m.G0 = c + 16
	return k
c:
	k = 0
	goto a
d:
	o = Fn4590(m, 19637168, n)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	goto c
	goto c
}
func Fn2353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, g, h, d, l, i, e, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = Fn2352(m, l0, l1, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	if -1 < f {
		j = f
	} else {
		d = 0
		l = m.G0
		i = 16
		e = l - i
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		Fn4472(m, 17020268, d, d)
		a = m.M
		m.G0 = e + i
		j = d
	}
	m.G0 = b + 16
	return j
}
func Fn2361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, g, h, d, l, i, e, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = Fn2340(m, l0, l1, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	if -1 < f {
		j = f
	} else {
		d = 0
		l = m.G0
		i = 16
		e = l - i
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
		Fn4472(m, 17019824, d, d)
		a = m.M
		m.G0 = e + i
		j = d
	}
	m.G0 = b + 16
	return j
}
func Fn2375(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4585(m, l0)
	a = m.M
	if i == 0 {
	} else {
		d = l0 + -8
		b = *(*int32)(unsafe.Add(a, uint32(d)))
		if b == 0 {
		} else {
			e = -4
			c = l0 + e
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			f = j & e
			*(*int32)(unsafe.Add(a, uint32(f))) = b
			g = b + 4
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
			l = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			n = *(*int32)(unsafe.Add(a, _consts[9]))
			h = n + 3824
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
	}
	return
}
func Fn2379(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4585(m, l0)
	a = m.M
	if i == 0 {
	} else {
		d = l0 + -8
		b = *(*int32)(unsafe.Add(a, uint32(d)))
		if b == 0 {
		} else {
			e = -4
			c = l0 + e
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			f = j & e
			*(*int32)(unsafe.Add(a, uint32(f))) = b
			g = b + 4
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
			l = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			n = *(*int32)(unsafe.Add(a, _consts[9]))
			h = n + 3824
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
	}
	return
}
func Fn2389(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4585(m, l0)
	a = m.M
	if i == 0 {
	} else {
		d = l0 + -8
		b = *(*int32)(unsafe.Add(a, uint32(d)))
		if b == 0 {
		} else {
			e = -4
			c = l0 + e
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			f = j & e
			*(*int32)(unsafe.Add(a, uint32(f))) = b
			g = b + 4
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = k&3 | f
			l = 0
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			n = *(*int32)(unsafe.Add(a, _consts[9]))
			h = n + 3824
			o = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = o + -1
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p & 1
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
	}
	return
}
func Fn2392(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, q, r, s, j, b, k, t, u, l, v, n, c, w, x, y int32
	var e, h, f, o, p, i, z, d int32
	g = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q != 1 {
		d = g
		goto a
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if j == r {
		goto b
	}
	b = j
f:
	k = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < k {
		goto c
	}
	if k != 1 {
		goto g
	}
	c = b
d:
	if c == 0 {
		d = g
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(w&-2+48)))
	y = *(*int32)(unsafe.Add(a, uint32(c+32)))
	e = y
e:
	if uint32(e) <= uint32(c+x<<2+40) {
		d = g
		goto a
	}
	h = e + -4
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	o = 3
	p = f & o
	if p == o {
		e = h
		goto e
	}
	if l0 != f&-2 {
		e = h
		goto e
	}
	i = 1
	if f == i {
		d = i
		goto a
	}
	if p != 1 {
		d = i
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f&-4)))
	d = base.B2i32(1073741823 < z)
a:
	return d
b:
	c = 0
	goto d
c:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n != 0 {
		b = n
		goto f
	}
	goto b
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+28)))
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	l = u & -2
	v = *(*int32)(unsafe.Add(a, uint32(l+120)))
	if uint32(t) < uint32(l+v<<1+128) {
		goto c
	}
	c = b
	goto d
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, j, c, d, e, f, k, g, l, n, h, o, p, i int32
	b = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	c = int32(uint32(l2) >> 5)
	d = j + c<<2
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e & base.I32_rotl(int32(-2), l2)
	f = int32(1) << (uint(l2) % 32)
	if e&f == b {
		i = b
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	g = k + l2<<22
	l = *(*int32)(unsafe.Add(a, uint32(g+28)))
	if l == l1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	h = n + c<<2
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = int32(int64(o) | int64(f))
	return 0
a:
	return i
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + -1
	i = g
	goto a
}
func Fn2457(m *base.Module) {
	a := m.M
	var e, b, f, g, h, d, c int32
	_ = h
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[40]))
	if f != 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, _consts[41]))
		if g != 0 {
		} else {
			Fn2428(m, 19626720)
			a = m.M
		}
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[42]))
		if uint32(d+-1) < 2147483646 {
			c = d
		} else {
			c = 1
		}
		*(*int32)(unsafe.Add(a, _consts[40])) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		Fn2464(m, 17033184, b)
		a = m.M
	}
	m.G0 = b + 16
	return
}
func Fn2559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, g, l, b, h, n, o, p, q, i, r, s, t, c, u, v int32
	var w, x, e, f, j, k, y, z int32
	if l1 == 0 {
		goto c
	}
	d = 16907511
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	l = m.G0
	b = l - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-4))))
	if h != g&255 {
		goto d
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-3))))
	if n != 253 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-2))))
	if o != 253 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1))))
	if p != 253 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-7))))
	i = 8
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-8))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-6))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-5))))
	c = l1 + (q<<(uint(i)%32)|r<<16|s)<<(uint(i)%32) + t
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 253 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if v != 253 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if w != 253 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if x == 253 {
		goto e
	}
b:
	Fn2597(m, l1)
	a = m.M
	Fn5245(m, d, 16888818)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
f:
	e = l1 + -8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -2459565876494606883
	j = 8
	k = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(f, j) + 4
	if k == 0 {
		goto g
	}
	base.MemoryFill(m, l1, int32(221), k)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[z].(func(*base.Module, int32, int32))(m, y, e)
	a = m.M
	goto c
e:
	m.G0 = b + 16
	goto f
a:
	Fn2597(m, l1)
	a = m.M
	Fn5245(m, d, 16888840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2597(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(h)
	Fn5249(m, d, 17029099, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, i, g, j, c, d, k, l, n, h, e int32
	f = 0
	b = l2 * l1
	if 2147483635 < uint32(b) {
		e = f
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		g = 12
		j = *(*int32)(unsafe.Add(a, uint32(l0+g)))
		c = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, i, 1, b+g)
		a = m.M
		if c == 0 {
			e = f
		} else {
			d = 8
			*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(b, d)
			k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			l = -515
			*(*uint16)(unsafe.Add(a, uint32(c+5))) = uint16(l)
			*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(k)
			n = -3
			*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(n)
			h = c + d
			*(*int32)(unsafe.Add(a, uint32(h+b))) = -33686019
			e = h
		}
	}
	return e
}
func Fn2571(m *base.Module, l0 int32) {
	a := m.M
	var k, e, f, l, n, o, d, p, g, h, i, c, b, q, j int32
	var r int64
	_, _, _, _, _ = k, l, o, p, q
	k = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(f)
	if e != 0 {
		l = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, _consts[44]))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	r = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	o = 968
	d = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	p = base.B2i32(d == 1)
	if d == 1 {
		goto e
	}
	g = d
f:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(g)
	if d == 1 {
		goto a
	}
	h = 19666136
	i = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if i&1 == 0 {
		goto b
	}
	c = i
g:
	if c&2 == 0 {
		goto h
	}
	Fn5157(m, h, 1905, h)
	a = m.M
a:
	return
c:
	f = e
	goto d
e:
	g = 0
	goto f
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto b
h:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	q = base.B2i32(b == c&255)
	if b == c&255 {
		goto j
	}
	j = b
k:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto g
	}
	goto i
j:
	j = 0
	goto k
}
func Fn2572(m *base.Module, l0 int32) {
	a := m.M
	var k, e, f, l, n, o, d, p, g, h, i, c, b, q, j int32
	var r int64
	_, _, _, _, _ = k, l, o, p, q
	k = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(f)
	if e != 0 {
		l = Fn5057(m, 19666136, -1, 1)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, _consts[44])) = n
	r = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[45])) = r
	o = 968
	d = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	p = base.B2i32(d == 1)
	if d == 1 {
		goto e
	}
	g = d
f:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(g)
	if d == 1 {
		goto a
	}
	h = 19666136
	i = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if i&1 == 0 {
		goto b
	}
	c = i
g:
	if c&2 == 0 {
		goto h
	}
	Fn5157(m, h, 1905, h)
	a = m.M
a:
	return
c:
	f = e
	goto d
e:
	g = 0
	goto f
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto b
h:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	q = base.B2i32(b == c&255)
	if b == c&255 {
		goto j
	}
	j = b
k:
	*(*uint8)(unsafe.Add(a, _consts[43])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto g
	}
	goto i
j:
	j = 0
	goto k
}
func Fn2606(m *base.Module, l0 int32) int32 {
	b := m.M
	var e, h, a, c, i, f, g, d int32
	e = 0
	h = *(*int32)(unsafe.Add(b, _consts[46]))
	a = m.T0[h].(func(*base.Module, int32, int32) int32)(m, 19631904, e)
	b = m.M
	if a == e {
		d = e
		goto a
	}
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a+52))) = c
	*(*int32)(unsafe.Add(b, uint32(a+12))) = c
	i = Fn524(m, l0, a+8, 284)
	b = m.M
	if i <= -1 {
		goto b
	}
	return a
a:
	return d
b:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		d = c
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = g
	if g != 0 {
		d = c
		goto a
	}
	Fn2323(m, a)
	b = m.M
	d = c
	goto a
}
func Fn2607(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, d, f, g, h, i, j, k, l, c int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 19631904 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if j != 0 {
			c = l0 + 8
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[12]))
			Fn4467(m, l, 16796524)
			a = m.M
			c = k
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		i = Fn4454(m, h, 16921022, b)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, c, p, q, d, r, f, s, g, h, i, j, e, k, t int32
	var l, u, v, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	c = Fn1789(m, l1, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, q, 16876685)
	a = m.M
b:
	m.G0 = b + 16
	if c != -1 {
		goto c
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if f == d {
		g = d
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = s
d:
	if g == 0 {
		e = d
		goto a
	}
	n = d
e:
	return n
a:
	k = l0 + 16
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t - e
	l = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = u + v*e
	n = 19619644
	goto e
c:
	h = 0
	if c < h {
		e = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c < i {
		goto f
	}
	j = i
g:
	e = j
	goto a
f:
	j = c
	goto g
}
func Fn2710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, c, d, o, p, q, e, r, D, s, f, g, t, u, h int32
	var i, v, w, x, j, y, E, z, k, l, A, F, B, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 19634640 {
		goto a
	}
	if b == 19635216 {
		goto a
	}
	n = 19634640
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto f
	}
	d = b
g:
	if d != n {
		goto h
	}
	g = 1
d:
	if g != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = 19635216
	h = *(*int32)(unsafe.Add(a, uint32(t+172)))
	if h != 0 {
		goto i
	}
	i = t
j:
	if i != u {
		goto k
	}
	l = 1
e:
	if l == 0 {
		return 19620436
	}
a:
	A = 0
	F = Fn2711(m, l0, l1)
	a = m.M
	if F < A {
		C = A
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = B + 1
m:
	C = l0
l:
	return C
b:
	g = f
	goto d
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if q < 1 {
		f = p
		goto b
	}
	e = c + 16
	r = q
n:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if D == n {
		goto o
	}
	s = r + -1
	if s == 0 {
		f = p
		goto b
	}
	e = e + 4
	r = s
	goto n
p:
	f = 0
	goto b
h:
	o = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if o != 0 {
		d = o
		goto g
	}
	goto p
o:
	g = 1
	goto d
c:
	l = k
	goto e
i:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if x < 1 {
		k = w
		goto c
	}
	j = h + 16
	y = x
q:
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if E == u {
		goto r
	}
	z = y + -1
	if z == 0 {
		k = w
		goto c
	}
	j = j + 4
	y = z
	goto q
s:
	k = 0
	goto c
k:
	v = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if v != 0 {
		i = v
		goto j
	}
	goto s
r:
	l = 1
	goto e
}
func Fn2716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, d, e, q, r, s, f, t, F, u, g, h, v, w, i int32
	var j, x, y, z, k, A, G, B, l, n, o, H, C, I, J, K int32
	var D, L, N, O, b, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 19634640 {
		goto b
	}
	if c == 19635216 {
		goto b
	}
	p = 19634640
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto h
	}
	e = c
i:
	if e != p {
		goto j
	}
	h = 1
f:
	if h != 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = 19635216
	i = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if i != 0 {
		goto k
	}
	j = v
l:
	if j != w {
		goto m
	}
	n = 1
g:
	if n == 0 {
		return 19620436
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 19634640 {
		goto c
	}
	if o == 19635216 {
		goto c
	}
	H = Fn2866(m, o, 19634640)
	a = m.M
	if H != 0 {
		goto c
	}
	C = l1 + 4
	I = *(*int32)(unsafe.Add(a, uint32(C)))
	J = Fn2866(m, I, 19635216)
	a = m.M
	if J == 0 {
		goto n
	}
c:
	if l0 != l1 {
		goto o
	}
	b = 0
a:
	if b == 0 {
		goto p
	}
	return 0
d:
	h = g
	goto f
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if s < 1 {
		g = r
		goto d
	}
	f = d + 16
	t = s
q:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if F == p {
		goto r
	}
	u = t + -1
	if u == 0 {
		g = r
		goto d
	}
	f = f + 4
	t = u
	goto q
s:
	g = 0
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if q != 0 {
		e = q
		goto i
	}
	goto s
r:
	h = 1
	goto f
e:
	n = l
	goto g
k:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if z < 1 {
		l = y
		goto e
	}
	k = i + 16
	A = z
t:
	G = *(*int32)(unsafe.Add(a, uint32(k)))
	if G == w {
		goto u
	}
	B = A + -1
	if B == 0 {
		l = y
		goto e
	}
	k = k + 4
	A = B
	goto t
v:
	l = 0
	goto e
m:
	x = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if x != 0 {
		j = x
		goto l
	}
	goto v
u:
	n = 1
	goto g
p:
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < E {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = E + 1
w:
	return l0
n:
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D != 19611248 {
		goto x
	}
	L = Fn2698(m, l0, l1)
	a = m.M
	b = L
	goto a
o:
	K = Fn2697(m, l0, l1)
	a = m.M
	b = K
	goto a
x:
	if D == 19614240 {
		N = Fn2698(m, l0, l1)
		a = m.M
		b = N
		goto a
	}
	O = Fn2699(m, l0, l1)
	a = m.M
	b = O
	goto a
}
func Fn2780(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2786(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2801(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, g, b, d, h, i int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e != 19637168 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = f + -1
	if 19 < c {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	b = g + c<<3
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48])))
	if !(1999 < uint32(d)) {
		h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[48]))) = d + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[49]))) = l0
		return
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, e, l, N, t, u, c, O, P, f, g, Q, R, v, w, n int32
	var d, x, y, h, z, A, i, S, T, o, B, C, D, E, F, G int32
	var p, H, U, I, V, J, q, r, K, s, W, b, j, X, Y, Z int32
	var k int32
	L = m.G0
	e = L - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 19637168 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		r = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	r = l0
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	K = 17018132
	s = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = Fn5126(m, K, s)
	a = m.M
	if j < s {
		k = s
		goto a
	}
	if j != 0 {
		goto i
	}
	k = 19619644
a:
	m.G0 = b + 16
	m.G0 = e + 16
	return k
b:
	u = 0
	if u < l {
		goto j
	}
	c = u
k:
	if c != 0 {
		goto l
	}
	q = 19731580
d:
	r = q
	goto c
j:
	c = l
	goto k
l:
	if -1 < c {
		goto m
	}
	Fn4503(m, 16937735, 40)
	a = m.M
e:
	J = 0
n:
	q = J
	goto d
f:
	x = 0
	y = c
	h = x
	z = x
o:
	A = 1
	i = *(*int32)(unsafe.Add(a, uint32(l0+16+h)))
	if z&A != 0 {
		o = A
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(i+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+85))))
	o = int32(uint32(T&64) >> 6)
p:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
q:
	*(*int32)(unsafe.Add(a, uint32(d+h+16))) = i
	C = y + -1
	if C != 0 {
		y = C
		h = h + 4
		z = o
		goto o
	}
	if o == 0 {
		J = d
		goto n
	}
	D = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = d + -4
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | U&3
	I = D + 3824
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	q = d
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(n+12))) = -1
	d = n
	goto f
m:
	if 20 < uint32(c) {
		goto r
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	f = P + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = R + -1
	Fn2386(m, g)
	a = m.M
	n = g
	goto g
s:
	w = Fn4493(m)
	a = m.M
	if w != 0 {
		d = w
		goto f
	}
	goto e
h:
	v = Fn4590(m, 19637168, c)
	a = m.M
	if v != 0 {
		n = v
		goto g
	}
	goto e
r:
	if 536870907 < uint32(c) {
		goto s
	}
	goto h
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	if j == 1 {
		Y = Fn5127(m, b+8, b+4)
		a = m.M
		k = Y
		goto a
	}
	Z = Fn5128(m, b+8, b+4, 0, j)
	a = m.M
	k = Z
	goto a
}
func Fn2830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, B, p, i, j, q, C, r, s, k, t, D, b, E, f, g int32
	var F, G, d, H, u, h, v, w, c, I, x, y, l, n, z, e int32
	var A int32
	_, _ = H, I
	o = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1 <= B {
		goto b
	}
	b = 0
c:
	if 1029 < uint32(b+5) {
		goto d
	}
	e = b<<4 + 19674560
a:
	A = e
e:
	return A
b:
	p = 0
	i = l0 + 16
	j = p
	q = p
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	r = Fn2344(m, C, l1, 2)
	a = m.M
	if r < 1 {
		goto g
	}
	k = j + 1
h:
	t = q + 1
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if t < D {
		i = i + 4
		j = k
		q = t
		goto f
	}
	b = k
	goto c
g:
	s = 0
	if r < s {
		A = s
		goto e
	}
	k = j
	goto h
d:
	if 2147483646 < uint32(b+1073741823) {
		goto i
	}
	E = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == E {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = G + -1
	Fn2386(m, g)
	a = m.M
	h = g
k:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(h+w))) = int32(uint32(b)>>30)&2 | w
	e = h
	goto a
i:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	I = Fn4493(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		H = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
m:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y + 1
n:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	l = c + 12
	n = b ^ x - x
o:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	z = int32(uint32(n) >> 30)
	if z != 0 {
		l = l + 4
		n = z
		goto o
	}
	e = c
	goto a
}
func Fn2832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 19714772
	D = m.G0
	f = D - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == B {
		goto d
	}
	e = p
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto f
	}
	if q == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	r = F & -2
	G = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+G<<1+128) <= uint32(E) {
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto e
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = H + 3844
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = Fn510(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4462(m, K, n)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	w = 16866197
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn5126(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 19619644
a:
	m.G0 = b + 16
	A = h
k:
	m.G0 = d + 32
	return A
c:
	t = e + 16
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	z = 17019514
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn5126(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 19619644
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn5127(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn5128(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn5127(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn5128(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn2837(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, d, c, e, f, n, g, h, b, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if j&2 == 0 {
		h = l0 + 132
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[9]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+180)))
		d = l + -1
		c = k + d*28
		e = c + 91548
		if 10 < uint32(d) {
			f = e
		} else {
			f = c + 97240
		}
		n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
		if n == l0 {
			g = e
		} else {
			g = f
		}
		h = g + 16
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	if b == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
	}
	return b
}
func Fn2845(m *base.Module, l0 int32) {
	b := m.M
	var d, a, f, c, g int32
	var e int64
	d = -49152
	for {
		a = l0 + d
		f = 0
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[51]))) = f
		c = 19619644
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[52]))) = c
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[53]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[54]))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[55]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[56]))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[57]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[50]))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[58]))) = f
		g = d + 48
		if g != 0 {
			d = g
			continue
		}
		break
		break
	}
	return
}
func Fn2849(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, j, k, e int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	if uint32(l0) <= 7 {
		goto a
	}
	d = 16935272
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = Fn4454(m, j, d, b)
	a = m.M
	e = -1
c:
	m.G0 = b + 16
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = 0
	e = g
	goto c
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	c = h + l0<<2
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	if i != 0 {
		goto d
	}
	d = 16935125
	goto b
}
func Fn2862(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, z, A, o, p, B, C, q, g, h, D int32
	var b, E, r, d, F, G, c, H, s, t, u, v, i, w, I, x int32
	var J, K, L, y int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	j = 1
	k = int32(uint32(f)>>14)&j + base.B2i32(f&24 != e)
	l = 3
	n = k << (uint(l) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = (z + A*j + l) & -4
	if f&4 == e {
		g = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	B = *(*int32)(unsafe.Add(a, uint32(p+16)))
	C = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = B + C
	g = o + q<<2 + (q+3)&-4 + 4
b:
	h = Fn2589(m, g+n)
	a = m.M
	if h != 0 {
		goto c
	}
	D = Fn4493(m)
	a = m.M
	c = D
d:
	if c == 0 {
		goto e
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if H&64 == 0 {
		y = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = i
	w = c + -4
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | I&3
	x = s + 3824
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	return c
a:
	return y
e:
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	L = Fn1228(m, K)
	a = m.M
	y = L
	goto a
c:
	if k == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
f:
	b = h + n
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if E&64 == 0 {
		goto g
	}
	Fn4586(m, b)
	a = m.M
g:
	r = g + -8
	if r == 0 {
		goto h
	}
	base.MemoryFill(m, b+8, int32(0), r)
h:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if F != 0 {
		goto i
	}
	if 1073741823 < d {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
j:
	Fn2386(m, b)
	a = m.M
k:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if G&4 == 0 {
		goto l
	}
	Fn2054(m, b, l0)
	a = m.M
l:
	c = b
	goto d
i:
	if 1073741823 < d {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
m:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	goto k
}
func Fn2864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, j, k, l, n, y, z, o, p, A, B, q, f, g, C int32
	var b, D, r, d, E, F, c, G, s, t, u, v, h, w, H, x int32
	var I int32
	i = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	j = 1
	k = int32(uint32(e)>>14)&j + base.B2i32(e&24 != i)
	l = 3
	n = k << (uint(l) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = (y + z*(l1+j) + l) & -4
	if e&4 == i {
		f = o
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
		A = *(*int32)(unsafe.Add(a, uint32(p+16)))
		B = *(*int32)(unsafe.Add(a, uint32(p+12)))
		q = A + B
		f = o + q<<2 + (q+3)&-4 + 4
	}
	g = Fn2589(m, f+n)
	a = m.M
	if g != 0 {
		if k == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(g))) = 0
		}
		b = g + n
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if D&64 == 0 {
		} else {
			Fn4586(m, b)
			a = m.M
		}
		r = f + -8
		if r == 0 {
		} else {
			base.MemoryFill(m, b+8, int32(0), r)
		}
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if E != 0 {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2386(m, b)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		} else {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2386(m, b)
			a = m.M
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if F&4 == 0 {
		} else {
			Fn2054(m, b, l0)
			a = m.M
		}
		c = b
	} else {
		C = Fn4493(m)
		a = m.M
		c = C
	}
	if c == 0 {
	} else {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if G&64 == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, _consts[9]))
			t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
			u = t + 4
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			h = c + -8
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			w = c + -4
			H = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = v | H&3
			x = s + 3824
			I = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
			*(*int32)(unsafe.Add(a, uint32(h))) = t
			*(*int32)(unsafe.Add(a, uint32(u))) = h
		}
	}
	return c
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, g, h, d, i, k, j, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	if b != 0 {
		goto b
	}
	c = l0
c:
	if c != l1 {
		goto d
	}
	return 1
a:
	return e
b:
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h < 1 {
		e = g
		goto a
	}
	d = b + 16
	i = h
e:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if k == l1 {
		goto f
	}
	j = i + -1
	if j == 0 {
		e = g
		goto a
	}
	d = d + 4
	i = j
	goto e
g:
	e = base.B2i32(l1 == 19638760)
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(c+128)))
	if f != 0 {
		c = f
		goto c
	}
	goto g
f:
	return 1
}
func Fn2904(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, c, d, h, i, j, k, l, e int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if g&2 != 0 {
		goto a
	}
	d = 16893528
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = Fn4454(m, j, d, b)
	a = m.M
	e = i
c:
	m.G0 = b + 16
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(c+12)))
	e = l
	goto c
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if c != 0 {
		goto d
	}
	d = 16899772
	goto b
}
func Fn2916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, f, q, g, r, c, b, y, z, e, s, n, A, B, C, D int32
	var E, F, d, G, h, H, I, J, o, t, u, v, i, p, j, k int32
	var w, l int32
	_ = E
	x = m.G0
	f = x - 16
	m.G0 = f
	q = 12
	g = f + q
	r = *(*int32)(unsafe.Add(a, _consts[9]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	b = r + (c^int32(uint32(l1)>>3))&4095*q
	y = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	if y != c {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if z != l1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61])))
	if e != 0 {
		goto h
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	A = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60])))
	p = A
f:
	if l2 == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
i:
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == 1 {
		l = 0
		goto b
	}
	if j&1 != 0 {
		goto j
	}
	l = j
b:
	m.G0 = f + 16
	return l
d:
	if c != 0 {
		d = c
		goto a
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(B) {
		d = c
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 19646544 {
		d = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < D {
		d = c
		goto a
	}
	E = Fn2851(m, r, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = F
a:
	G = Fn2871(m, l0, l1, g)
	a = m.M
	if -1 < G {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	p = 0
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(s < 1073741824) {
		n = e | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = s + 1
	n = e
	goto e
k:
	h = 0
	if d == h {
		i = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H != 19646544 {
		i = h
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < I {
		i = h
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[61]))) = J & -2
	o = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[60]))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62]))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	i = d
c:
	p = i
	goto f
j:
	k = j & -2
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		l = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
	l = k
	goto b
}
func Fn2933(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, i, b, f, j, k, l, n, d, o, c, g, p, q, h int32
	_ = n
	e = l2 & 2147483647
	if l0 != 19638356 {
		goto a
	}
	if e != 1 {
		goto a
	}
	if l3 == 0 {
		goto b
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	f = 1
	if l3 == 0 {
		d = f
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if j == 0 {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894119
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = Fn4454(m, l, 16804549, b)
	a = m.M
	d = k
c:
	m.G0 = b + 16
	if d != 0 {
		goto b
	}
	return 0
d:
	return h
a:
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = Fn889(m, p, l0, l1, e, l3)
	a = m.M
	h = q
	goto d
b:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(o+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		h = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	return c
}
func Fn3072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, S, t, b, u, T, l, v, U, V, W, X, f, Y, j, w int32
	var x, c, d, Z, aa, y, ab, ac, ad, ae, af, ag, z, A, n, B int32
	var C, D, o, p, ah, ai, E, F, g, aj, G, H, ak, k, e, I int32
	var al, q, J, K, am, an, ao, ap, L, aq, ar, as, h, N, O, i int32
	var P, at, Q, au, R, av, r int32
	_ = as
	s = 0
	S = m.G0
	t = 16
	b = S - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	u = 1
	T = m.G0
	l = T - t
	m.G0 = l
	v = 4
	U = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&v != 0 {
		goto f
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, X, 16900653)
	a = m.M
	g = W
a:
	m.G0 = l + 16
	if g == 0 {
		r = s
		goto d
	}
	aj = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	ak = m.G0
	k = ak - 16
	m.G0 = k
	e = Fn509(m, G)
	a = m.M
	if e != 0 {
		goto g
	}
	i = -1
c:
	m.G0 = k + 16
	if i != -1 {
		goto h
	}
	P = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if Q == P {
		R = P
		goto i
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = au
i:
	if R != 0 {
		r = aj
		goto d
	}
h:
	av = Fn2165(m, l0, i, l2)
	a = m.M
	r = av
d:
	m.G0 = b + 16
	return r
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = Fn4626(m, 16941924, f, u, u)
	a = m.M
	if Y == 0 {
		g = 0
		goto a
	}
	j = 1
	if f < j {
		g = j
		goto a
	}
	w = f & 3
	if uint32(f) < 4 {
		B = 0
		C = b
		goto j
	}
	x = 0
	c = l1 + 28
	d = b
k:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	y = 4
	ab = *(*int32)(unsafe.Add(a, uint32(d+y)))
	ac = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	z = 16
	A = d + z
	n = x + y
	if f&2147483644 != n {
		x = n
		c = c + z
		d = A
		goto k
	}
	if w == 0 {
		g = j
		goto a
	}
	B = n
	C = A
j:
	D = w
	o = B<<2 + l1 + 16
	p = C
l:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	E = 4
	F = D + -1
	if F != 0 {
		D = F
		o = o + E
		p = p + E
		goto l
	}
	g = j
	goto a
g:
	I = Fn1792(m, e)
	a = m.M
	if I != -1 {
		h = I
		goto e
	}
	al = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	J = *(*int32)(unsafe.Add(a, uint32(q+88)))
	if J == al {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if K == 0 {
		goto b
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	ao = Fn4470(m, K, an)
	a = m.M
	if ao == am {
		goto b
	}
	Fn4460(m, q)
	a = m.M
	if H != 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ap&3 == 2 {
		goto n
	}
	L = 2147483647
o:
	h = L
e:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		i = h
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		i = h
		goto c
	}
	Fn2323(m, e)
	a = m.M
	i = h
	goto c
b:
	h = -1
	goto e
m:
	aq = *(*int32)(unsafe.Add(a, uint32(G+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	as = Fn4459(m, q, H, 16846570, k)
	a = m.M
	goto b
n:
	L = -2147483648
	goto o
}
func Fn3074(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2873(m, l0, 19699228, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[4]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19699228
			l = *(*int32)(unsafe.Add(a, _consts[8]))
			n = Fn4454(m, l, 16920254, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3075(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2873(m, l0, 19698920, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[4]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19698920
			l = *(*int32)(unsafe.Add(a, _consts[8]))
			n = Fn4454(m, l, 16920254, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3076(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, f, j, k, l, n int32
	_ = n
	g = m.G0
	b = g - 16
	m.G0 = b
	c = Fn2873(m, l0, 19699008, 0)
	a = m.M
	if c != 0 {
	} else {
		d = 0
		h = *(*int32)(unsafe.Add(a, _consts[4]))
		e = *(*int32)(unsafe.Add(a, uint32(h+88)))
		if e == d {
			f = d
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e+4)))
			f = i
		}
		if f != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			k = *(*int32)(unsafe.Add(a, uint32(j+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 19699008
			l = *(*int32)(unsafe.Add(a, _consts[8]))
			n = Fn4454(m, l, 16920254, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, E, o, b, p, F, h, q, G, H, I, J, e, K, g, r int32
	var s, c, d, L, N, t, O, P, Q, R, S, T, u, v, i, w int32
	var x, y, j, k, U, V, z, A, f, W, X, Y, B, Z, C, aa int32
	var D, l int32
	n = 0
	E = m.G0
	o = 16
	b = E - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	p = 2
	F = m.G0
	h = F - o
	m.G0 = h
	q = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&q != 0 {
		goto c
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, J, 16900653)
	a = m.M
	f = I
a:
	m.G0 = h + 16
	if f == 0 {
		l = n
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Y = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, W, X)
	a = m.M
	if Y != -1 {
		goto d
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if C == B {
		D = B
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aa
e:
	if D != 0 {
		l = n
		goto b
	}
d:
	l = 19619644
b:
	m.G0 = b + 16
	return l
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4626(m, 16942208, e, p, p)
	a = m.M
	if K == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	r = e & 3
	if uint32(e) < 4 {
		w = 0
		x = b
		goto f
	}
	s = 0
	c = l1 + 28
	d = b
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	N = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	t = 4
	O = *(*int32)(unsafe.Add(a, uint32(d+t)))
	P = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(d+8)))
	R = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	u = 16
	v = d + u
	i = s + t
	if e&2147483644 != i {
		s = i
		c = c + u
		d = v
		goto g
	}
	if r == 0 {
		f = g
		goto a
	}
	w = i
	x = v
f:
	y = r
	j = w<<2 + l1 + 16
	k = x
h:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	z = 4
	A = y + -1
	if A != 0 {
		y = A
		j = j + z
		k = k + z
		goto h
	}
	f = g
	goto a
}
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, w, f, g, x, y, e, z, n, h, o, p, c, A, q int32
	var r, j, k, s, b, l, t, u, i int32
	_, _ = z, A
	v = m.G0
	d = v - 16
	m.G0 = d
	if 1029 < uint32(l1+5) {
		goto c
	}
	b = l1<<4 + 19674560
a:
	if b != 0 {
		goto d
	}
	i = 0
b:
	m.G0 = d + 16
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	l = Fn2970(m, 19700676, d+8, 2)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		i = l
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		i = l
		goto b
	}
	Fn2323(m, b)
	a = m.M
	i = l
	goto b
c:
	if 2147483646 < uint32(l1+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = y + -1
	Fn2386(m, g)
	a = m.M
	h = g
g:
	o = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = l1 ^ o - o
	p = 8
	*(*int32)(unsafe.Add(a, uint32(h+p))) = int32(uint32(l1)>>30)&2 | p
	b = h
	goto a
e:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4493(m)
	a = m.M
	b = 0
	goto a
f:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		z = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = n + 1
i:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto g
h:
	q = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	r = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = r + 1
j:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(l1)>>30)&2 | 16
	j = c + 12
	k = l1 ^ q - q
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = k & 1073741823
	s = int32(uint32(k) >> 30)
	if s != 0 {
		j = j + 4
		k = s
		goto k
	}
	b = c
	goto a
}
func Fn3182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e == 0 {
		return 19731580
	}
	c = Fn888(m, e)
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	g = c
	goto a
}
func Fn3214(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, e, n, o, p, q, r, c, f, s, t, g, h, u, d int32
	var i, v, w, j, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if n != p {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		h = b + 16
		u = m.G0
		d = u - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		i = d + 12
		Fn3245(m, i)
		a = m.M
		v = Fn3325(m, i, 16814186, h)
		a = m.M
		if -1 < v {
			w = Fn3264(m, d+12)
			a = m.M
			j = w
		} else {
			Fn3249(m, d+12)
			a = m.M
			j = 0
		}
		m.G0 = d + 48
		k = j
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e+8)))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = c + 12
		Fn3245(m, f)
		a = m.M
		s = Fn3325(m, f, 16814178, b)
		a = m.M
		if -1 < s {
			t = Fn3264(m, c+12)
			a = m.M
			g = t
		} else {
			Fn3249(m, c+12)
			a = m.M
			g = 0
		}
		m.G0 = c + 48
		k = g
	}
	m.G0 = b + 32
	return k
}
func Fn3218(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, e, n, o, p, q, r, c, f, s, t, g, h, u, d int32
	var i, v, w, j, k int32
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if n != p {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		h = b + 16
		u = m.G0
		d = u - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
		i = d + 12
		Fn3245(m, i)
		a = m.M
		v = Fn3325(m, i, 16814084, h)
		a = m.M
		if -1 < v {
			w = Fn3264(m, d+12)
			a = m.M
			j = w
		} else {
			Fn3249(m, d+12)
			a = m.M
			j = 0
		}
		m.G0 = d + 48
		k = j
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(e+8)))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = c + 12
		Fn3245(m, f)
		a = m.M
		s = Fn3325(m, f, 16814074, b)
		a = m.M
		if -1 < s {
			t = Fn3264(m, c+12)
			a = m.M
			g = t
		} else {
			Fn3249(m, c+12)
			a = m.M
			g = 0
		}
		m.G0 = c + 48
		k = g
	}
	m.G0 = b + 32
	return k
}
func Fn3248(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	if l0 == 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = l0
	return
b:
	return
c:
	Fn2582(m, l0)
	a = m.M
	goto b
}
func Fn3255(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, p, e, ao, ap, q, aq, ar, as, r, s int32
	var t, u, v, w, x, y, z, A, at, B, C, au, av, D, E, F int32
	var aw, G, ax, ay, H, I, az, J, aA, K, f, g, aB, b, d, L int32
	var N, O, P, Q, h, aC, aD, R, aE, aF, aG, S, T, U, V, W int32
	var X, Y, Z, aa, ab, aH, ac, ad, aI, aJ, ae, af, ag, aK, ah, aL int32
	var aM, ai, aj, aN, ak, aO, al, i, am, an int32
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j != 19646544 {
		goto j
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if c != 0 {
		goto k
	}
	f = 0
a:
	return f
j:
	if j != 19610276 {
		goto l
	}
	g = 0
	aB = Fn1827(m, l1, g, l0, g, g)
	a = m.M
	return aB
k:
	k = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if k&64 != 0 {
		e = 127
		goto m
	}
	l = 2
	n = int32(uint32(k)>>(uint(l)%32)) & 7
	if n == l {
		goto n
	}
	o = 1114111
o:
	if n == 1 {
		goto p
	}
	p = o
q:
	e = p
m:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(ao) < uint32(e) {
		goto r
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= ap-q {
		H = q
		goto b
	}
r:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq != 0 {
		goto c
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if ar != 0 {
		goto c
	}
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(as)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	s = l1 + 16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&64 != 0 {
		y = 127
		goto t
	}
	u = 2
	v = int32(uint32(t)>>(uint(u)%32)) & 7
	if v == u {
		goto u
	}
	w = 1114111
v:
	if v == 1 {
		goto w
	}
	x = w
x:
	y = x
t:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = y
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if z&32 == 0 {
		goto y
	}
	if z&64 != 0 {
		goto z
	}
	A = 28
A:
	B = l1 + A
B:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = B
	C = 0
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if au != 0 {
		D = C
		E = C
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	D = int32(uint32(av)>>2) & 7
	E = c
C:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = E
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = D
	F = l0 + 20
	aw = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aw + c
	f = 0
	goto a
n:
	o = 65535
	goto o
p:
	p = 255
	goto q
d:
	f = K
	goto a
b:
	I = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, az, H, l1, I, c)
	a = m.M
	J = l0 + 20
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + c
	K = I
	goto d
c:
	G = -1
	ax = Fn3247(m, l0, c, e)
	a = m.M
	if ax == G {
		K = G
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = ay
	goto b
u:
	w = 65535
	goto v
w:
	x = 255
	goto x
y:
	at = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	B = at
	goto B
z:
	A = 20
	goto A
l:
	b = Fn2333(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d != 0 {
		goto D
	}
	i = 0
e:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = an
	if an != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	return i
D:
	L = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if L&64 != 0 {
		h = 127
		goto E
	}
	N = 2
	O = int32(uint32(L)>>(uint(N)%32)) & 7
	if O == N {
		goto F
	}
	P = 1114111
G:
	if O == 1 {
		goto H
	}
	Q = P
I:
	h = Q
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aC) < uint32(h) {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d <= aD-R {
		ai = R
		goto g
	}
J:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 0 {
		goto h
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if aF != 0 {
		goto h
	}
	aG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(aG)
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	T = b + 16
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U&64 != 0 {
		Z = 127
		goto L
	}
	V = 2
	W = int32(uint32(U)>>(uint(V)%32)) & 7
	if W == V {
		goto M
	}
	X = 1114111
N:
	if W == 1 {
		goto O
	}
	Y = X
P:
	Z = Y
L:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(T)))
	if aa&32 == 0 {
		goto Q
	}
	if aa&64 != 0 {
		goto R
	}
	ab = 28
S:
	ac = b + ab
T:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ac
	ad = 0
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if aI != 0 {
		ae = ad
		af = ad
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(b+16)))
	ae = int32(uint32(aJ)>>2) & 7
	af = d
U:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = af
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = ae
	ag = l0 + 20
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + d
	i = 0
	goto e
F:
	P = 65535
	goto G
H:
	Q = 255
	goto I
i:
	i = al
	goto e
g:
	aj = 0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, aN, ai, b, aj, d)
	a = m.M
	ak = l0 + 20
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + d
	al = aj
	goto i
h:
	ah = -1
	aL = Fn3247(m, l0, d, h)
	a = m.M
	if aL == ah {
		al = ah
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ai = aM
	goto g
M:
	X = 65535
	goto N
O:
	Y = 255
	goto P
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ac = aH
	goto T
R:
	ab = 20
	goto S
}
func Fn3256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, d, L, b, c, g, h, i, j, k, e, N, O, l, P int32
	var Q, R, n, o, p, q, r, s, t, u, v, w, S, x, y, T int32
	var U, z, A, B, V, C, W, X, D, E, Y, F, Z, G, f, H int32
	var I int32
	if l1 == 0 {
		J = Fn3257(m, l0, 16979853, 6)
		a = m.M
		return J
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 19610276 {
		d = 0
		L = Fn1827(m, l1, d, l0, d, d)
		a = m.M
		return L
	}
	b = Fn2334(m, l1)
	a = m.M
	if b == 0 {
		return -1
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c != 0 {
		goto f
	}
	f = 0
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
f:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if g&64 != 0 {
		e = 127
		goto g
	}
	h = 2
	i = int32(uint32(g)>>(uint(h)%32)) & 7
	if i == h {
		goto h
	}
	j = 1114111
i:
	if i == 1 {
		goto j
	}
	k = j
k:
	e = k
g:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(N) < uint32(e) {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= O-l {
		D = l
		goto c
	}
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	if P != 0 {
		goto d
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if Q != 0 {
		goto d
	}
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(R)
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	o = b + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p&64 != 0 {
		u = 127
		goto n
	}
	q = 2
	r = int32(uint32(p)>>(uint(q)%32)) & 7
	if r == q {
		goto o
	}
	s = 1114111
p:
	if r == 1 {
		goto q
	}
	t = s
r:
	u = t
n:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = u
	v = *(*int32)(unsafe.Add(a, uint32(o)))
	if v&32 == 0 {
		goto s
	}
	if v&64 != 0 {
		goto t
	}
	w = 28
u:
	x = b + w
v:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = x
	y = 0
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if T != 0 {
		z = y
		A = y
		goto w
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	z = int32(uint32(U)>>2) & 7
	A = c
w:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	B = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V + c
	f = 0
	goto a
h:
	j = 65535
	goto i
j:
	k = 255
	goto k
e:
	f = G
	goto a
c:
	E = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3299(m, Y, D, b, E, c)
	a = m.M
	F = l0 + 20
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + c
	G = E
	goto e
d:
	C = -1
	W = Fn3247(m, l0, c, e)
	a = m.M
	if W == C {
		G = C
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	D = X
	goto c
o:
	s = 65535
	goto p
q:
	t = 255
	goto r
s:
	S = *(*int32)(unsafe.Add(a, uint32(b+28)))
	x = S
	goto v
t:
	w = 20
	goto u
}
func Fn3269(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[68]))))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<8|l0&127<<1)+uint32(_consts[69]))))
		b = f
	}
	c = b << 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	if g&64 == 0 {
		return d + l0
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&65535<<2)+uint32(_consts[72])))
	return h
}
func Fn3281(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[68]))))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<8|l0&127<<1)+uint32(_consts[69]))))
		b = f
	}
	c = b << 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	if g&64 == 0 {
		return d + l0
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&65535<<2)+uint32(_consts[72])))
	return h
}
func Fn3282(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[68]))))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<8|l0&127<<1)+uint32(_consts[69]))))
		b = f
	}
	c = b << 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))))
	if g&64 == 0 {
		return d + l0
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&65535<<2)+uint32(_consts[72])))
	return h
}
func Fn3368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, r, s, t, e, j, k, h, l, u, f, b, v, w, x int32
	var y, z, c, n, A, o, g, i, d, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == r {
		goto b
	}
	Fn4458(m, t, s, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&28 != 4 {
		goto e
	}
	if h&32 == 0 {
		goto f
	}
	if h&64 != 0 {
		goto g
	}
	l = 28
h:
	f = l0 + l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, w, 16883995)
	a = m.M
	d = v
a:
	return d
e:
	B = Fn3363(m, l0, l1, 256)
	a = m.M
	return B
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = u
	goto i
g:
	l = 20
	goto h
j:
	if f == 0 {
		goto k
	}
	if b == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = x*24 + 19690980
		goto a
	}
k:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, z, 16905618)
		a = m.M
		d = y
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
m:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(A)
	g = c
n:
	if f == 0 {
		i = g
		goto c
	}
	if b == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = i
	goto a
l:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		g = o
		goto n
	}
	i = 0
	goto c
}
func Fn3373(m *base.Module, l0 int32) int32 {
	a := m.M
	var J, l, K, n, L, t, o, N, p, e, u, v, w, x, q, y int32
	var z, A, r, B, C, O, i, f, P, g, Q, R, S, T, D, U int32
	var V, c, E, W, X, Y, Z, aa, ab, ac, F, s, h, ad, b, ae int32
	var af, ag, ah, ai, G, aj, j, ak, k, al, H, I, am, an, ao, ap int32
	var aq, ar, as, d int32
	_, _ = al, ao
	if l0&3 == 0 {
		e = l0
		goto b
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if J != 0 {
		goto f
	}
	f = l0 - l0
g:
	P = 0
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76])))
	if Q == P {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	T = Fn3308(m, l0, f, R, S, 0)
	a = m.M
	return T
c:
	f = i - l0
	goto g
b:
	u = e + -5
	v = e + -4
i:
	w = 4
	x = u + w
	q = v + w
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = q
		goto i
	}
	A = x
	r = q
j:
	B = 1
	C = A + B
	O = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if O != 0 {
		A = C
		r = r + B
		goto j
	}
	i = C
	goto c
f:
	l = l0 + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if K == 0 {
		i = l
		goto c
	}
	n = l0 + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if L == 0 {
		i = n
		goto c
	}
	t = 3
	o = l0 + t
	if o&t == 0 {
		e = o
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if N == 0 {
		i = o
		goto c
	}
	p = l0 + 4
	if p&3 != 0 {
		i = p
		goto c
	}
	e = p
	goto b
h:
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	if D != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
		V = Fn3339(m, l0, f, D, U)
		a = m.M
		return V
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	E = 1
	if c == 0 {
		s = E
		goto e
	}
	W = Fn9553(m, c, 17219112)
	a = m.M
	if W == 0 {
		s = E
		goto e
	}
	X = Fn9553(m, c, 17219140)
	a = m.M
	if X != 0 {
		goto k
	}
	h = 2
d:
	ad = m.G0
	b = ad - 48
	m.G0 = b
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f))))
	if ae != 0 {
		goto l
	}
	af = Fn9540(m, l0)
	a = m.M
	if f == af {
		goto m
	}
l:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, ah, 16888779)
	a = m.M
	d = ag
a:
	m.G0 = b + 48
	return d
e:
	h = s
	goto d
k:
	Y = Fn9553(m, c, 17219204)
	a = m.M
	if Y == 0 {
		h = 3
		goto d
	}
	Z = Fn9553(m, c, 17219236)
	a = m.M
	if Z == 0 {
		h = 4
		goto d
	}
	aa = Fn9553(m, c, 17219264)
	a = m.M
	if aa == 0 {
		h = 5
		goto d
	}
	ab = Fn9553(m, c, 17219332)
	a = m.M
	if ab == 0 {
		h = 6
		goto d
	}
	ac = Fn9553(m, c, 17219388)
	a = m.M
	if ac != 0 {
		goto n
	}
	F = 7
o:
	s = F
	goto e
n:
	F = 8
	goto o
m:
	ai = Fn5822(m, l0, b+44, b+40, b+36, 0, h)
	a = m.M
	switch ai + 3 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	case 3:
		goto r
	}
	ao = Fn4493(m)
	a = m.M
	d = 0
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = Fn3305(m, ap, aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2578(m, as)
	a = m.M
	d = ar
	goto a
p:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, an, 16844067)
	a = m.M
	d = am
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = G + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	j = 0
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	k = Fn909(m, ak, 16811068, b)
	a = m.M
	if k == j {
		d = j
		goto a
	}
	al = Fn4126(m, k)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		d = j
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		d = j
		goto a
	}
	Fn2323(m, k)
	a = m.M
	d = j
	goto a
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, e, r, s, t, u, j, v, w, c, k, x, y, z, A, B int32
	var C, D, l, i, f, E, b, F, G, H, I, J, n, K, g, L int32
	var h, N, o, p, O, P, Q, R, S, T, U, d int32
	_, _ = N, Q
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	if r != q {
		s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
		t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
		u = Fn3308(m, l0, l1, s, t, 0)
		a = m.M
		return u
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	if j != 0 {
		v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
		w = Fn3339(m, l0, l1, j, v)
		a = m.M
		return w
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	k = 1
	if c == 0 {
		i = k
		goto c
	}
	x = Fn9553(m, c, 17219112)
	a = m.M
	if x == 0 {
		i = k
		goto c
	}
	y = Fn9553(m, c, 17219140)
	a = m.M
	if y != 0 {
		goto d
	}
	f = 2
b:
	E = m.G0
	b = E - 48
	m.G0 = b
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1))))
	if F != 0 {
		goto e
	}
	G = Fn9540(m, l0)
	a = m.M
	if l1 == G {
		goto f
	}
e:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, I, 16888779)
	a = m.M
	d = H
a:
	m.G0 = b + 48
	return d
c:
	f = i
	goto b
d:
	z = Fn9553(m, c, 17219204)
	a = m.M
	if z == 0 {
		f = 3
		goto b
	}
	A = Fn9553(m, c, 17219236)
	a = m.M
	if A == 0 {
		f = 4
		goto b
	}
	B = Fn9553(m, c, 17219264)
	a = m.M
	if B == 0 {
		f = 5
		goto b
	}
	C = Fn9553(m, c, 17219332)
	a = m.M
	if C == 0 {
		f = 6
		goto b
	}
	D = Fn9553(m, c, 17219388)
	a = m.M
	if D != 0 {
		goto g
	}
	l = 7
h:
	i = l
	goto c
g:
	l = 8
	goto h
f:
	J = Fn5822(m, l0, b+44, b+40, b+36, 0, f)
	a = m.M
	switch J + 3 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	case 3:
		goto k
	}
	Q = Fn4493(m)
	a = m.M
	d = 0
	goto a
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+44))
	S = *(*int32)(unsafe.Add(a, uint32(b)+40))
	T = Fn3305(m, R, S)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2578(m, U)
	a = m.M
	d = T
	goto a
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, P, 16844067)
	a = m.M
	d = O
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = K
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	g = 0
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	h = Fn909(m, L, 16811068, b)
	a = m.M
	if h == g {
		d = g
		goto a
	}
	N = Fn4126(m, h)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		d = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	if p != 0 {
		d = g
		goto a
	}
	Fn2323(m, h)
	a = m.M
	d = g
	goto a
}
func Fn3411(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, t, e, j, k, h, l, u, f, b, v, w, x int32
	var y, z, c, n, A, o, g, i, d, B int32
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto d
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn3310(m, 16861263)
	a = m.M
	if e == r {
		goto b
	}
	Fn4458(m, t, s, e)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h&28 != 4 {
		goto e
	}
	if h&32 == 0 {
		goto f
	}
	if h&64 != 0 {
		goto g
	}
	l = 28
h:
	f = l0 + l
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < b {
		goto j
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, w, 16883995)
	a = m.M
	d = v
a:
	return d
e:
	B = Fn3363(m, l0, 0, 256)
	a = m.M
	return B
f:
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	f = u
	goto i
g:
	l = 20
	goto h
j:
	if f == 0 {
		goto k
	}
	if b == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = x*24 + 19690980
		goto a
	}
k:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, z, 16905618)
		a = m.M
		d = y
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
m:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(A)
	g = c
n:
	if f == 0 {
		i = g
		goto c
	}
	if b == 0 {
		i = g
		goto c
	}
	base.MemoryCopy(m, g+16, f, b)
	d = g
	goto a
c:
	d = i
	goto a
l:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		g = o
		goto n
	}
	i = 0
	goto c
}
func Fn3436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, C, D, E, n, o, f, p, q, F, G, H, I, g int32
	var c, h, r, s, i, t, u, v, w, d, x, y, e, b, J, K int32
	var L, z, N, O, A, B int32
	if l1 != 0 {
		goto f
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == j {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if C != 0 {
		e = j
		goto a
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, k, E, 16896653)
	a = m.M
	b = D
c:
	if b == 0 {
		return 0
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	z = L
i:
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	O = Fn3437(m, l0, z, N)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return O
a:
	b = e
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19608672 {
		goto j
	}
	if n != 19637168 {
		goto k
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		e = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	b = l1
	goto c
k:
	f = Fn591(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4473(m, q, F)
	a = m.M
	if G == p {
		e = p
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, q, I, 16903895)
	a = m.M
	b = H
	goto c
l:
	g = 0
	c = Fn1692(m, g)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	h = Fn1709(m, c, f)
	a = m.M
	if h != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		d = g
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	i = 0
	if s == i {
		v = i
		w = c
		goto e
	}
	d = i
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		e = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		e = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	e = d
	goto a
e:
	Fn2323(m, w)
	a = m.M
	d = v
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(t <= 1073741823) {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		d = c
		goto b
	}
	v = c
	w = h
	goto e
h:
	z = b + 16
	goto i
}
func Fn3495(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, h, i, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		d = 8
		e = l0 + d
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(b+d)))
		if h <= c {
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return 0
		}
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+20))))
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
		return i*24 + 19724404
	}
	return 0
}
func Fn3502(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, i, j, k, l, e, f, n, c int32
	_ = l
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&d != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if e&32 == 0 {
			n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			c = n
		} else {
			if e&64 != 0 {
				f = 20
			} else {
				f = 28
			}
			c = l0 + f
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[6]))
		l = Fn4454(m, k, 16954429, b)
		a = m.M
		c = j
	}
	m.G0 = b + 16
	return c
}
func Fn3530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, C, D, E, n, o, f, p, q, F, G, H, I, g int32
	var c, h, r, s, i, t, u, v, w, d, x, y, e, b, J, K int32
	var L, z, N, O, A, B int32
	if l1 != 0 {
		goto f
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == j {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if C != 0 {
		e = j
		goto a
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, k, E, 16896653)
	a = m.M
	b = D
c:
	if b == 0 {
		return 0
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	z = L
i:
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	O = Fn3437(m, l0, z, N)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	return O
a:
	b = e
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19608672 {
		goto j
	}
	if n != 19637168 {
		goto k
	}
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		e = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	b = l1
	goto c
k:
	f = Fn591(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4473(m, q, F)
	a = m.M
	if G == p {
		e = p
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4466(m, q, I, 16903895)
	a = m.M
	b = H
	goto c
l:
	g = 0
	c = Fn1692(m, g)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	h = Fn1709(m, c, f)
	a = m.M
	if h != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		d = g
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	i = 0
	if s == i {
		v = i
		w = c
		goto e
	}
	d = i
b:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		e = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		e = d
		goto a
	}
	Fn2323(m, f)
	a = m.M
	e = d
	goto a
e:
	Fn2323(m, w)
	a = m.M
	d = v
	goto b
m:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(t <= 1073741823) {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		d = c
		goto b
	}
	v = c
	w = h
	goto e
h:
	z = b + 16
	goto i
}
func Fn3617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, i, c, f, j, b, k, g, h int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1314(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if c != 0 {
		f = c
		goto a
	}
	return 0
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn1316(m, l0, j, f, l1)
	a = m.M
	if b == 0 {
		return 0
	}
	k = Fn3609(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return k
}
func Fn3623(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, s, t, u, g, c, h, i, v, j, k, l, n int32
	var o, p, q, d int32
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(e+104)))
	if f == b {
		d = b
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if -1 < r {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	g = u + -1
	c = t + g*28
	h = c + 91548
	if 10 < uint32(g) {
		goto c
	}
	i = c + 97240
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if v == l0 {
		goto e
	}
	j = i
f:
	k = j + 24
g:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		d = b
		goto a
	}
	n = l
	o = 0
h:
	p = o + 1
	q = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if q != 0 {
		n = q
		o = p
		goto h
	}
	d = p
a:
	return d
b:
	k = l0 + f
	goto g
c:
	i = h
	goto d
e:
	j = h
	goto f
}
func Fn3638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	f = Fn2355(m, b, l1, l2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, g, 16801931)
	a = m.M
	return -1
}
func Fn3640(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	f = Fn591(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, h, 16801931)
	a = m.M
	return g
}
func Fn3663(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	f = Fn2345(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, g, 16801931)
	a = m.M
	return -1
}
func Fn3689(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	f = Fn501(m, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, g, 16801931)
	a = m.M
	return -1
}
func Fn3690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	f = Fn597(m, b, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[82]))
	Fn4467(m, g, 16801931)
	a = m.M
	return -1
}
func Fn3712(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, b, A, l, B, h, C, n, o, D, i, d, j, E, p int32
	var e, q, r, c, s, t, f, F, u, k, G, H, v, g, w, x int32
	y = 0
	z = m.G0
	b = z - 32
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	l = A + 88
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	h = 16
	C = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	n = *(*int32)(unsafe.Add(a, _consts[83]))
	o = b + h
	D = m.G0
	i = D - h
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o
	d = Fn3324(m, 16925868, o)
	a = m.M
	if d != 0 {
		j = 0
		E = *(*int32)(unsafe.Add(a, _consts[83]))
		if n != 0 {
			p = n
		} else {
			p = E
		}
		e = Fn3700(m, d, p, 1, l0, 0)
		a = m.M
		if e != 0 {
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < q {
				c = j
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = r
				if r != 0 {
					c = j
				} else {
					Fn2323(m, e)
					a = m.M
					c = j
				}
			}
		} else {
			c = -1
		}
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
			f = c
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
				f = c
			} else {
				Fn2323(m, d)
				a = m.M
				f = c
			}
		}
	} else {
		f = -1
	}
	m.G0 = i + 16
	if -1 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		F = m.G0
		u = 16
		k = F - u
		m.G0 = k
		*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
		Fn4472(m, 16960194, b, 0)
		a = m.M
		m.G0 = k + u
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	v = H + 88
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	if g == G {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				Fn2323(m, g)
				a = m.M
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn3726(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l1 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16864795)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 6
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var t, u, g, h, d, i, j, v, w, c, k, e, f, l, n, o int32
	var p, q, x, y, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, u, 16901786)
		a = m.M
		return t
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(v) < uint32(j) {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = w
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	x = Fn4493(m)
	a = m.M
	b = x
e:
	if b == 0 {
		return 0
	}
	s = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	y = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16883007)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 13
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16849810)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16892909)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16868927)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 17
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16888540)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 18
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16807248)
		a = m.M
		return s
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, t, 16848371)
		a = m.M
		return s
	}
	g = 32
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4493(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2579(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, i, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 19646544 {
		goto b
	}
	if b != 19575216 {
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, h, 16835331)
		a = m.M
		return -1
	}
b:
	if l0 == 19619644 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		return c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	d = Fn1701(m, i, l0)
	a = m.M
	if d < 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if f != 0 {
		goto a
	}
	Fn2323(m, l0)
	a = m.M
a:
	if !(0 <= d) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return -1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 0
}
func Fn3858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, f, j, g, k, h, l, d, b, c int32
	switch l1 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+248)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if i < 1073741824 {
		d = i
		b = e
		goto a
	}
	c = e
b:
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	c = b
	goto b
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0+536)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= l {
		c = h
		goto b
	}
	d = l
	b = h
	goto a
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+528)))
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if k < 1073741824 {
		d = k
		b = g
		goto a
	}
	c = g
	goto b
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+412)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j < 1073741824 {
		d = j
		b = f
		goto a
	}
	c = f
	goto b
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, k, l, n, o, c, p, q, r, d, f, s, g, t int32
	var h, e int32
	_ = n
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if k&1 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = Fn4454(m, l, 16962100, b)
	a = m.M
	e = -1
a:
	m.G0 = b + 16
	return e
b:
	o = m.G0
	c = o - 16
	m.G0 = c
	p = Fn1789(m, l0, c+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		d = p
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, r, 16788227)
	a = m.M
	d = -1
c:
	m.G0 = c + 16
	if d != -1 {
		goto d
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == f {
		h = f
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
e:
	if h != 0 {
		e = -1
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	e = 0
	goto a
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, d, e, f int32
	g = base.B2i32(l0 == 19619644)
	if l0 == 19619644 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 19646544 {
		i = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, i, 16835296)
		a = m.M
		return -1
	}
b:
	if g != 0 {
		b = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		return b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	c = Fn1701(m, j, l0)
	a = m.M
	if c < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto a
	}
	Fn2323(m, l0)
	a = m.M
a:
	if !(0 <= c) {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		return -1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = l0
	return 0
}
func Fn3886(m *base.Module, l0 int32) {
	a := m.M
	var c, d, j, k, b, l, e, n, o, f, p, q, g, r, s, h int32
	var t, u, i, v, w, C, D, x, y, z, E, A, B int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, d)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if l == 0 {
		goto i
	}
	Fn2582(m, l)
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if f == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if g == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if h == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if i == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto f
	}
	Fn2323(m, i)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if C != 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if D == 0 {
		goto g
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 0 {
		goto g
	}
	Fn2582(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if y == 0 {
		goto k
	}
	Fn2582(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if z == 0 {
		goto l
	}
	Fn2582(m, z)
	a = m.M
l:
	Fn2582(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto h
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	return
}
func Fn3888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, e, z, A, j, k, d, l, n, f, o, B, C, p, g int32
	var b, q, h, i, r, s, t, u, v, D, E, w, c, F, G int32
	_, _, _ = y, A, G
	if !(uint32(l0) < 1073741825) {
		x = *(*int32)(unsafe.Add(a, _consts[4]))
		y = Fn1228(m, x)
		a = m.M
		return 0
	}
	if l0 != 0 {
		goto a
	}
	e = 0
b:
	if !(uint32(e) < 4294967284) {
		z = *(*int32)(unsafe.Add(a, _consts[4]))
		A = Fn1228(m, z)
		a = m.M
		return 0
	}
	j = e + 12
	k = 4
	d = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	l = *(*int32)(unsafe.Add(a, uint32(d+k)))
	n = e + 19
	f = n & -8
	o = l + f
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(B) < uint32(o) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+12)))
	r = d
	s = l
	t = o
	u = C
d:
	*(*int32)(unsafe.Add(a, uint32(r+4))) = t
	v = u + s
	if v != 0 {
		goto e
	}
f:
	D = Fn4493(m)
	a = m.M
	c = D
g:
	if c != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	G = Fn1228(m, F)
	a = m.M
	return 0
a:
	e = l0<<2 + -4
	goto b
h:
	if j == 0 {
		goto i
	}
	base.MemoryFill(m, c, int32(0), j)
i:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	return c
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(E+8)))
	if w == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = w
j:
	c = v
	goto g
c:
	p = 8192
	if uint32(n) < uint32(p) {
		goto k
	}
	g = f
l:
	b = Fn2579(m, g+16)
	a = m.M
	if b == 0 {
		goto f
	}
	q = 8
	*(*int32)(unsafe.Add(a, uint32(b+q))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	*(*int32)(unsafe.Add(a, uint32(d+q))) = b
	i = (b+23)&-8 - h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	r = b
	s = i
	t = i + f
	u = h
	goto d
k:
	g = p
	goto l
}
func Fn3923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, e, t, f, u, g, v, h, b, i, j, w, k, l int32
	var n, o, p, q, c int32
	if l1 != 0 {
		goto d
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[84]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if e == d {
		f = d
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = t
e:
	u = Fn4470(m, f, r)
	a = m.M
	if u != 0 {
		c = d
		goto b
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = v + 88
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	if b == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	c = 1
b:
	return c
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	k = Fn1701(m, w, l1)
	a = m.M
	if k < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, l1)
	a = m.M
c:
	if -1 < k {
		goto f
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	if q != 0 {
		c = o
		goto b
	}
	Fn2323(m, l1)
	a = m.M
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	goto a
}
func Fn3937(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, e, p, h, i, q, r, s, j, t, u, b, k, l int32
	var c, n, o, v, w int32
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn3942(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, e, p, h, i, q, r, s, j, t, u, b, k, l int32
	var c, n, o, v, w int32
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn3947(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, e, p, h, i, q, r, s, j, t, u, b, k, l int32
	var c, n, o, v, w int32
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn3977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, i, b, j, y, z, k, A, l, f, g, B, n, c, o int32
	var C, D, p, E, q, F, d, r, s, e, t, G, u, v, h int32
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(x+56)))
	if i == w {
		goto b
	}
	b = i
g:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < j {
		goto c
	}
	if j != 1 {
		goto h
	}
	f = b
d:
	if f == 0 {
		goto i
	}
	g = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if n == g {
		d = g
		goto e
	}
	c = n
j:
	o = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < o {
		goto k
	}
	if o == 1 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+28)))
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	p = D & -2
	E = *(*int32)(unsafe.Add(a, uint32(p+120)))
	if uint32(p+E<<1+128) <= uint32(C) {
		goto f
	}
k:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 0 {
		c = q
		goto j
	}
	d = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		h = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	return d
a:
	return h
i:
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	e = Fn4086(m, s)
	a = m.M
	if e != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if t != 0 {
		goto m
	}
	return 19619644
b:
	f = 0
	goto d
c:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		b = l
		goto g
	}
	goto b
h:
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	k = z & -2
	A = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if uint32(y) < uint32(k+A<<1+128) {
		goto c
	}
	f = b
	goto d
f:
	F = *(*int32)(unsafe.Add(a, uint32(c+12)))
	d = F
	goto e
l:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
	h = e
	goto a
m:
	G = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if G != 0 {
		goto n
	}
	u = 19619644
o:
	return u
n:
	u = 0
	goto o
}
func Fn3981(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, b, k, g, f, l, n, h, i, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn1785(m, l1)
	a = m.M
	if b == 0 {
		d = e
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = b
		k = m.G0
		g = 16
		f = k - g
		m.G0 = f
		l = *(*int32)(unsafe.Add(a, _consts[4]))
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
		n = Fn5582(m, l, 16923266, 16963679, c)
		a = m.M
		m.G0 = f + g
		if n <= -1 {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
				d = e
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
					d = e
				} else {
					Fn2323(m, b)
					a = m.M
					d = e
				}
			}
		} else {
			d = b
		}
	}
	m.G0 = c + 16
	return d
}
func Fn3985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, r, s, b, t, u, g, v, w, d, c, h, i, j, k int32
	var l, n, e, o, x, p, y int32
	if uint32(l2+-1) < 2 {
		goto b
	}
	q = Fn4626(m, 16841352, l2, 1, 2)
	a = m.M
	if q != 0 {
		goto c
	}
	return 0
a:
	if b != 0 {
		goto d
	}
	g = 0
e:
	if g != 0 {
		goto f
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, w, 16904206)
	a = m.M
	return v
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = s
	goto a
b:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 != 1 {
		b = f
		goto a
	}
	r = Fn591(m, f)
	a = m.M
	return r
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn4588(m, 19607584)
	a = m.M
	if c == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
i:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	o = c + -4
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | x&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = d
	p = j + 3824
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = e
g:
	return c
d:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+64)))
	g = base.B2i32(u != 0)
	goto e
}
func Fn4008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, e, f, c int32
	_ = f
	d = m.G0
	b = d - 16
	m.G0 = b
	if 24575 < uint32(l2) {
		*(*int32)(unsafe.Add(a, uint32(l0+792))) = l1 + 8192
		*(*int32)(unsafe.Add(a, uint32(l0+784))) = l2 + l1
		*(*int32)(unsafe.Add(a, uint32(l0+788))) = l1 + 16384
		c = 0
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = 24576
		e = *(*int32)(unsafe.Add(a, _consts[12]))
		f = Fn4454(m, e, 16816461, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn4031(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, q, r, s, i, e, c, t, u, f, j, d, k, l, b, n int32
	var o, p, v, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if q == 0 {
		goto d
	}
	if -51 < h {
		g = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	s = Fn9480(m, r)
	a = m.M
	Fn5228(m, s, 1, 16781453, 16985227, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return g
d:
	i = 0
	if i < h {
		g = i
		goto a
	}
	e = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = 0
	t = *(*int32)(unsafe.Add(a, _consts[85]))
	u = m.G0
	f = u - 16
	m.G0 = f
	j = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	if d == c {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	b = Fn3324(m, 16931565, c)
	a = m.M
	if b == 0 {
		goto c
	}
	Fn4458(m, l0, t, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	m.G0 = f + 16
	p = -1
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = v + p
	g = p
	goto a
}
func Fn4079(m *base.Module) int32 {
	a := m.M
	var g, t, h, b, i, u, v, j, w, k, l, c, x, d, n, o int32
	var p, y, q, f, r, s, e int32
	g = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(t+56)))
	if h == g {
		e = g
		goto a
	}
	b = h
e:
	i = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < i {
		goto f
	}
	if i == 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+28)))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	j = v & -2
	w = *(*int32)(unsafe.Add(a, uint32(j+120)))
	if uint32(j+w<<1+128) <= uint32(u) {
		goto d
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k != 0 {
		b = k
		goto e
	}
	e = g
a:
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l != 0 {
		e = l
		goto a
	}
	c = Fn4477(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1510(m, x&-2)
	a = m.M
	if d != 0 {
		goto g
	}
	if c == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
h:
	if d != 0 {
		e = d
		goto a
	}
	p = 0
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	q = y + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if f == p {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	e = 0
	goto a
b:
	goto h
g:
	Fn4456(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto b
}
func Fn4081(m *base.Module) int32 {
	a := m.M
	var h, c, d, b, e, i, j, f, k, g, l, n, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	d = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if d == h {
		goto b
	}
	b = d
c:
	e = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < e {
		goto d
	}
	if e == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+28)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	f = j & -2
	k = *(*int32)(unsafe.Add(a, uint32(f+120)))
	if uint32(f+k<<1+128) <= uint32(i) {
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g != 0 {
		b = g
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l+3844)))
	return n
a:
	o = *(*int32)(unsafe.Add(a, uint32(b+16)))
	return o
}
func Fn4093(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, d, l, c, b, t, u, n, e, f, o, p, q, g, r int32
	var v, s, h, i, w, x, y, z int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j != 19577000 {
		c = l0
		b = j
		goto c
	}
	k = l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(k+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l == 19577000 {
		k = d
		goto d
	}
	c = d
	b = l
c:
	if b == 19605664 {
		t = *(*int32)(unsafe.Add(a, uint32(c+16)))
		u = Fn3380(m, t, 0)
		a = m.M
		return u
	}
	if b == 19618264 {
		goto e
	}
	n = 19618264
	e = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if e != 0 {
		goto f
	}
	f = b
g:
	if f != n {
		goto h
	}
	i = 1
b:
	if i == 0 {
		goto i
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(c+8)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	return x
i:
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	return z
a:
	i = h
	goto b
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if q < 1 {
		h = p
		goto a
	}
	g = e + 16
	r = q
j:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == n {
		goto k
	}
	s = r + -1
	if s == 0 {
		h = p
		goto a
	}
	g = g + 4
	r = s
	goto j
l:
	h = 0
	goto a
h:
	o = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if o != 0 {
		f = o
		goto g
	}
	goto l
k:
	i = 1
	goto b
}
func Fn4125(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, b, n, o, d, f, c, p, g, h, i, j, q, r, s int32
	var e int32
	_ = s
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	if l0 != 0 {
		d = l0
	} else {
		d = 16795051
	}
	f = b + 12
	c = Fn3310(m, d)
	a = m.M
	if c != 0 {
		p = Fn1954(m, o, c, f)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		i = p
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		i = -1
	}
	if i < 0 {
		e = k
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if j != 0 {
			e = j
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			q = 0
			r = *(*int32)(unsafe.Add(a, _consts[88]))
			s = Fn4454(m, r, 17023042, b)
			a = m.M
			e = q
		}
	}
	m.G0 = b + 16
	return e
}
func Fn4213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, d, i, e, f int32
	var j, k, l, n int64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	c = -1
	h = Fn4173(m, l0, b+16, 19697832, 1)
	a = m.M
	if h == c {
		f = c
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		d = -1
		i = Fn4173(m, l0, b, 19703960, 2)
		a = m.M
		if i == d {
			e = d
		} else {
			e = 0
		}
		f = e
	}
	m.G0 = b + 32
	return f
}
func Fn4243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, g, z, e, h, A, B, d, i, j, C, k, D, E, F, b int32
	var l, n, o, c, f, p, q, G, H, I, r, s, t, u, v, w int32
	var x int32
	_ = G
	y = m.G0
	g = y - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	z = m.G0
	e = z - 48
	m.G0 = e
	h = e + 12
	Fn3245(m, h)
	a = m.M
	A = Fn3325(m, h, l2, l3)
	a = m.M
	if -1 < A {
		goto f
	}
	Fn3249(m, e+12)
	a = m.M
	d = 0
g:
	m.G0 = e + 48
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G0
	b = F - 32
	m.G0 = b
	l = Fn4520(m, i, j, 0)
	a = m.M
	if l != 0 {
		c = l
		goto c
	}
	n = 19619644
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < o {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = o + 1
	c = n
c:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = E + k
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = Fn5125(m, 17010724, b)
	a = m.M
	if f != 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q == 0 {
		v = c
		goto d
	}
a:
	m.G0 = b + 32
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	m.G0 = g + 16
	return -1
f:
	B = Fn3264(m, e+12)
	a = m.M
	d = B
	goto g
d:
	Fn2323(m, v)
	a = m.M
	goto a
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4458(m, H, I, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto a
	}
	v = f
	goto d
}
func Fn4251(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, D, n, o, p, q, E, F, G, e, c, g, r, s, t, u int32
	var f, b, H, I, v, h, w, x, i, y, z, j, k, A, B, C int32
	var d int32
	l = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	n = *(*int32)(unsafe.Add(a, uint32(D+12)))
	if n != 0 {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q == o {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if E != 0 {
		f = o
		goto a
	}
i:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, p, G, 16896653)
	a = m.M
	b = F
c:
	if b == 0 {
		d = l
		goto b
	}
	if b == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&2 != 0 {
		goto k
	}
j:
	Fn4503(m, 16937432, 3235)
	a = m.M
	i = -1
d:
	if i == 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		d = l
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	j = 0
	if z == j {
		C = j
		goto e
	}
	d = j
b:
	return d
a:
	b = f
	goto c
h:
	e = 0
	c = Fn1692(m, e)
	a = m.M
	if c == e {
		f = e
		goto a
	}
	g = Fn1709(m, c, n)
	a = m.M
	if g != 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		f = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		f = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = 0
	goto c
m:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto f
	}
	Fn2323(m, g)
	a = m.M
f:
	f = c
	goto a
e:
	Fn2323(m, b)
	a = m.M
	d = C
	goto b
l:
	k = Fn590(m, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = k
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = k
		goto b
	}
	C = k
	goto e
k:
	v = 0
	h = Fn1720(m, b, v, v)
	a = m.M
	if h == 0 {
		i = -1
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, h)
	a = m.M
g:
	i = 0
	goto d
}
func Fn4280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var x, c, y, z, A, h, B, C, i, d, D, b, j, E, F, k int32
	var G, H, e, l, f, n, o, p, I, J, g, q, r, K, L, s int32
	var t, u, v int32
	var w int64
	x = m.G0
	c = x - 32
	m.G0 = c
	y = Fn4559(m, l0, l1, c+12)
	a = m.M
	if y != 0 {
		goto d
	}
	v = -1
e:
	m.G0 = c + 32
	return v
d:
	z = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if l3 != -1 {
		i = l3
		goto c
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h != 0 {
		goto f
	}
	Fn5245(m, 16881216, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 0
	D = m.G0
	b = D - 48
	m.G0 = b
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z | A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	j = b + 28
	E = Fn4146(m, j, 3, 20)
	a = m.M
	if d <= E {
		goto g
	}
	t = -1
h:
	m.G0 = b + 48
	if t != 0 {
		goto i
	}
	u = -1
j:
	v = u
	goto e
k:
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	i = C
	goto c
f:
	B = *(*int32)(unsafe.Add(a, uint32(h+8)))
	goto k
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch F + -1 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
a:
	s = 1
o:
	Fn4147(m, j)
	a = m.M
	t = s
	goto h
b:
	s = 0
	goto o
n:
	r = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	L = Fn3915(m, K, l4, b+r)
	a = m.M
	if L != 0 {
		goto a
	}
	goto b
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 1 {
		goto a
	}
	f = e + 8
	n = l
	o = 0
p:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == 0 {
		g = n
		goto q
	}
	I = Fn3914(m, p, l4, b+4)
	a = m.M
	if I == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	g = J
q:
	q = o + 1
	if q < g {
		f = f + 4
		n = g
		o = q
		goto p
	}
	goto a
l:
	k = 4
	G = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	H = Fn3913(m, G, l4, b+k)
	a = m.M
	if H != 0 {
		goto a
	}
	goto b
i:
	u = d
	goto j
}
func Fn4305(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, e, j, z, n, A, k, f, B, b, C, D, E, c, o, p int32
	var q, F, r, s, t, u, g, h, l, v, w, d, x, G, H, I int32
	var i int32
	var J, K, L, N, O, P int64
	y = m.G0
	e = y - 16
	m.G0 = e
	if uint32(l2) < 2 {
		goto f
	}
	j = 0
	z = Fn4626(m, 16794836, l2, j, 1)
	a = m.M
	if z == j {
		i = j
		goto b
	}
f:
	n = 0
	if l2 < 1 {
		k = n
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = A
g:
	f = e + 12
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 19655544 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16926775)
	a = m.M
i:
	d = -1
a:
	m.G0 = b + 16
	if d < 0 {
		i = n
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x != 0 {
		i = x
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[88]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4458(m, I, H, l0)
	a = m.M
	i = G
b:
	m.G0 = e + 16
	return i
h:
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(c+136)))
	if o == E {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0+24)))
	K = *(*int64)(unsafe.Add(a, uint32(c+152)))
	if J != K {
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	N = *(*int64)(unsafe.Add(a, uint32(c+144)))
	if L == N {
		h = p
		goto c
	}
d:
	q = 12
	F = *(*int32)(unsafe.Add(a, uint32(o+q)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4680(m, F, l0, b+q)
	a = m.M
	if s < r {
		goto k
	}
	if s == 1 {
		goto l
	}
j:
	if k != 0 {
		h = k
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != 0 {
		h = t
		goto c
	}
	u = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	d = u
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	goto i
e:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		d = v
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	d = v
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	l = h
	goto e
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	O = *(*int64)(unsafe.Add(a, uint32(c+152)))
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = O
	P = *(*int64)(unsafe.Add(a, uint32(c+144)))
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = P
	if g != 0 {
		l = g
		goto e
	}
	d = 0
	goto a
}
func Fn4352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, A, B, i, C, c, j, d, k, l, D, n, e, o, p, q int32
	var E, r, s, b, F, g, t, f, u, v, w, x, y, z int32
	h = Fn9540(m, l1)
	a = m.M
	if -1 < h {
		goto e
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, B, 16876201)
	a = m.M
	c = A
f:
	if c == 0 {
		goto c
	}
	j = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k != -5524 {
		goto g
	}
	l = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	n = D + 88
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if e == l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	r = E
h:
	Fn4458(m, l0, r, c)
	a = m.M
	if d == 0 {
		goto a
	}
	s = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	return
e:
	i = 0
	C = Fn3308(m, l1, h, 1, i, i)
	a = m.M
	c = C
	goto f
g:
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[92])))
	if q != 0 {
		r = q
		goto h
	}
	goto b
a:
	goto d
i:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 0 {
		goto j
	}
	g = l0 + 88
	t = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	Fn1187(m, b, d)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	if f == t {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = d
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
}
func Fn4369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, C, D, j, d, E, n, o, F, p, q, r, G, h, b int32
	var i, e, s, t, u, k, v, H, I, J, K, L, N, w, f, x int32
	var y, z, A, g, l int32
	_ = K
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C == 19578504 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	D = m.G0
	j = D - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = c
	d = Fn3324(m, 16959592, c)
	a = m.M
	if d == 0 {
		goto b
	}
	E = Fn4461(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != -5524 {
		goto h
	}
	Fn4479(m)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	p = F
j:
	Fn4458(m, l0, p, d)
	a = m.M
	Fn4486(m, l0, E)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	m.G0 = j + 16
	l = -1
d:
	m.G0 = c + 16
	return l
g:
	G = m.G0
	h = G - 16
	m.G0 = h
	b = Fn5101(m, l1, 6)
	a = m.M
	if b != 0 {
		goto k
	}
	i = Fn4461(m, l0)
	a = m.M
	e = Fn3310(m, 16929077)
	a = m.M
	if e == 0 {
		goto c
	}
	Fn4368(m, l0, i, 0, e)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		g = -1
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v == 0 {
		z = k
		A = i
		goto e
	}
	g = k
a:
	m.G0 = h + 16
	if 0 <= g {
		goto l
	}
	l = -1
	goto d
h:
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92])))
	if o != 0 {
		p = o
		goto j
	}
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1757
	l = 0
	goto d
e:
	Fn2323(m, A)
	a = m.M
	g = z
	goto a
k:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&8 != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	K = Fn4454(m, J, 16959418, h)
	a = m.M
	f = -1
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		g = f
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		g = f
		goto a
	}
	z = f
	A = b
	goto e
m:
	L = Fn4364(m, l0, b, 8, 1758, l2)
	a = m.M
	if !(0 <= L) {
		f = -1
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2)))
	if N != 0 {
		goto n
	}
	w = -1
o:
	f = w
	goto f
n:
	w = 0
	goto o
}
func Fn4375(m *base.Module, l0 int32) {
	a := m.M
	var h, c, d, e, b, f, g int32
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	if h != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
			if d == 0 {
			} else {
				m.T0[d].(func(*base.Module, int32))(m, c)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		}
		e = l0 + 4
		b = *(*int32)(unsafe.Add(a, uint32(e)))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		Fn2578(m, l0)
		a = m.M
		return
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4413(m *base.Module, l0 int32) {
	a := m.M
	var ay, F, az, G, d, H, v, aA, l, I, aB, J, e, K, L, aC int32
	var N, O, aD, P, f, Q, w, aE, n, R, aF, S, g, T, U, aG int32
	var aH, o, aI, x, V, aJ, W, X, p, Y, q, aK, r, aL, Z, aM int32
	var aN, aO, aP, b, aa, ab, aQ, ac, h, ad, y, aR, s, ae, aS, af int32
	var i, ag, ah, aT, ai, aj, aU, ak, j, al, z, aV, t, am, aW, an int32
	var k, ao, ap, aX, c, A, aq, B, aY, aZ, ar, as, C, at, a0, a1 int32
	var u, a2, au, D, av, a3, a4, aw, a5, ax, a6, a7 int32
	var E, a8 int64
	_, _, _, _, _, _ = aI, aJ, aK, aL, aP, a2
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ay != 0 {
		goto d
	}
	F = l0 + 8
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1 <= az {
		goto e
	}
	l = 0
f:
	I = l0 + 4
	aB = *(*int32)(unsafe.Add(a, uint32(I)))
	if aB <= l {
		goto g
	}
	J = l
	e = l<<3 + l0 + 12
h:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if K == 0 {
		goto i
	}
	Fn2578(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
i:
	Fn4422(m, e)
	a = m.M
	L = J + 1
	aC = *(*int32)(unsafe.Add(a, uint32(I)))
	if L < aC {
		J = L
		e = e + 8
		goto h
	}
g:
	Fn2578(m, l0)
	a = m.M
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if N != 0 {
		goto j
	}
	O = l0 + 8
	aD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1 <= aD {
		goto k
	}
	n = 0
l:
	R = l0 + 4
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= n {
		goto m
	}
	S = n
	g = n<<3 + l0 + 12
n:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == 0 {
		goto o
	}
	Fn2578(m, T)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
o:
	Fn4422(m, g)
	a = m.M
	U = S + 1
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if U < aG {
		S = U
		g = g + 8
		goto n
	}
m:
	Fn2578(m, l0)
	a = m.M
	return
e:
	G = 0
	d = l0 + 12
p:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if H == 0 {
		goto q
	}
	Fn2578(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
q:
	Fn4422(m, d)
	a = m.M
	v = G + 1
	aA = *(*int32)(unsafe.Add(a, uint32(F)))
	if v < aA {
		G = v
		d = d + 8
		goto p
	}
	l = v
	goto f
j:
	E = *(*int64)(unsafe.Add(a, uint32(N+8)))
	aH = m.G0
	o = aH - 16
	m.G0 = o
	if E < 0 {
		goto r
	}
	aI = 920
	x = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if x != 0 {
		goto s
	}
	V = 1
t:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(V)
	if x == 0 {
		goto u
	}
	aJ = Fn5057(m, 19666088, -1, 0)
	a = m.M
u:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[94]))
	if X == W {
		q = W
		goto a
	}
	p = X
v:
	a8 = *(*int64)(unsafe.Add(a, uint32(p+3648)))
	if E != a8 {
		goto w
	}
	q = p
a:
	aK = 920
	r = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	aL = base.B2i32(r == 1)
	if r == 1 {
		goto x
	}
	Z = r
y:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(Z)
	if r == 1 {
		goto z
	}
	Fn5083(m, 19666088)
	a = m.M
z:
	if q != 0 {
		b = q
		goto b
	}
r:
	aM = Fn4469(m)
	a = m.M
	if aM != 0 {
		b = 0
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = E
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[95]))
	aP = Fn4454(m, aO, 16922122, o)
	a = m.M
	b = aN
b:
	m.G0 = o + 16
	aa = *(*int32)(unsafe.Add(a, _consts[9]))
	if aa != 0 {
		goto A
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	P = 0
	f = l0 + 12
B:
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if Q == 0 {
		goto C
	}
	Fn2578(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
C:
	Fn4422(m, f)
	a = m.M
	w = P + 1
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if w < aE {
		P = w
		f = f + 8
		goto B
	}
	n = w
	goto l
D:
	ai = *(*int32)(unsafe.Add(a, _consts[9]))
	if ai != 0 {
		goto E
	}
	Fn5245(m, 16794878, 16841581)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	V = x
	goto t
F:
	q = 0
	goto a
w:
	Y = *(*int32)(unsafe.Add(a, uint32(p+3644)))
	if Y != 0 {
		p = Y
		goto v
	}
	goto F
x:
	Z = 0
	goto y
A:
	if b != aa {
		goto D
	}
	ab = l0 + 8
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1 <= aQ {
		goto G
	}
	s = 0
H:
	ae = l0 + 4
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aS <= s {
		goto I
	}
	af = s
	i = s<<3 + l0 + 12
J:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 0 {
		goto K
	}
	Fn2578(m, ag)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
K:
	Fn4422(m, i)
	a = m.M
	ah = af + 1
	aT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ah < aT {
		af = ah
		i = i + 8
		goto J
	}
I:
	Fn2578(m, l0)
	a = m.M
	return
G:
	ac = 0
	h = l0 + 12
L:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if ad == 0 {
		goto M
	}
	Fn2578(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
M:
	Fn4422(m, h)
	a = m.M
	y = ac + 1
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if y < aR {
		ac = y
		h = h + 8
		goto L
	}
	s = y
	goto H
N:
	c = b + 20
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if A != 0 {
		goto O
	}
	aq = 1
P:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(aq)
	if A == 0 {
		goto Q
	}
	Fn5082(m, c)
	a = m.M
Q:
	B = b + 24
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if aY == aZ {
		goto R
	}
	ar = b + 3640
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	C = b + 16 + as*12
	*(*int32)(unsafe.Add(a, uint32(C+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(C+24))) = l0
	*(*int32)(unsafe.Add(a, uint32(C+20))) = 1762
	at = 1
	a0 = base.I32_rem_s(as+at, int32(300))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = a1 + at
R:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a2 = base.B2i32(u == 1)
	if u == 1 {
		goto S
	}
	au = u
T:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(au)
	if u == 1 {
		goto U
	}
	Fn5083(m, c)
	a = m.M
U:
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	av = D + 64
	a3 = Fn9358(m, av)
	a = m.M
	if a3 != 0 {
		goto V
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if a4 == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(D+4)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	if a5 != b {
		goto c
	}
	ax = aw + 12
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 | 4
c:
	a7 = Fn9362(m, av)
	a = m.M
	if a7 != 0 {
		goto W
	}
	return
E:
	if b != ai {
		goto N
	}
	aj = l0 + 8
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1 <= aU {
		goto X
	}
	t = 0
Y:
	am = l0 + 4
	aW = *(*int32)(unsafe.Add(a, uint32(am)))
	if aW <= t {
		goto Z
	}
	an = t
	k = t<<3 + l0 + 12
aa:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if ao == 0 {
		goto ab
	}
	Fn2578(m, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
ab:
	Fn4422(m, k)
	a = m.M
	ap = an + 1
	aX = *(*int32)(unsafe.Add(a, uint32(am)))
	if ap < aX {
		an = ap
		k = k + 8
		goto aa
	}
Z:
	Fn2578(m, l0)
	a = m.M
	return
X:
	ak = 0
	j = l0 + 12
ac:
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if al == 0 {
		goto ad
	}
	Fn2578(m, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
ad:
	Fn4422(m, j)
	a = m.M
	z = ak + 1
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if z < aV {
		ak = z
		j = j + 8
		goto ac
	}
	t = z
	goto Y
O:
	aq = A
	goto P
S:
	au = 0
	goto T
W:
	Fn5245(m, 16932189, 16929899)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	Fn5245(m, 16932189, 16929867)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4426(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, c, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	f = l0 + 4
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn4435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, j, f, g int64
	var h, i, b, k, c int32
	var l float64
	d = 0
	e = -1
	h = 8
	i = l2 + h
	*(*int64)(unsafe.Add(a, uint32(i))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l2))) = d
	if b == 0 {
		g = e
	} else {
		if b != 0 {
			j = *(*int64)(unsafe.Add(a, uint32(b+3648)))
			f = j
		} else {
			k = *(*int32)(unsafe.Add(a, _consts[96]))
			Fn4467(m, k, 16931478)
			a = m.M
			f = -1
		}
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1774
	*(*int64)(unsafe.Add(a, uint32(i))) = g
	c = Fn2576(m, 1, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+20))) = 1502
		l = Fn1450(m, l1)
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(c))) = l
		return 0
	}
	return -1
}
func Fn4443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, g, A, e, B, h, C, D, E, i, F, c, G, t, H, j int32
	var I, n, b, J, K, L, f, u, N, o, p, v, O, q, k, P int32
	var w, r, Q, R, x, S, s, T, d, U, y, V, l, W int32
	_ = P
	z = *(*int32)(unsafe.Add(a, uint32(l0+3672)))
	if z == 0 {
		Fn5279(m, l0)
		a = m.M
		return
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto d
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if l1 != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if A != l0 {
		goto f
	}
	n = 0
	b = g
a:
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != J {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+56)))
	L = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if K != L {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(f+3676))) = 1
	u = 0
	Fn5234(m, b, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+3724))) = b
	N = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(f+3728))) = N
	o = Fn5315(m, b)
	a = m.M
	if o == u {
		goto i
	}
	p = o
j:
	Fn5324(m, p)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if v != 0 {
		p = v
		goto j
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(f+3720)))
	Fn5326(m, O)
	a = m.M
	q = f + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	P = base.B2i32(k == 1)
	if k == 1 {
		goto k
	}
	w = k
l:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(w)
	if k == 1 {
		goto m
	}
	Fn5083(m, q)
	a = m.M
m:
	Fn5316(m, o, 0)
	a = m.M
	r = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn4822(m, Q)
	a = m.M
	Fn5236(m, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn4819(m, R)
	a = m.M
	Fn5237(m, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn5343(m, x)
	a = m.M
	Fn5279(m, x)
	a = m.M
	if l2 == 0 {
		s = n
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = S
n:
	T = 0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == T {
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if U == 0 {
		goto p
	}
	Fn4341(m, d)
	a = m.M
p:
	y = d + 16
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V & -17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l
	*(*int32)(unsafe.Add(a, _consts[9])) = l
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4654(m, W, d, l)
	a = m.M
o:
	if s == 0 {
		goto q
	}
	Fn5299(m, s)
	a = m.M
q:
	return
b:
	F = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == F {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if G == 0 {
		goto s
	}
	Fn4341(m, c)
	a = m.M
s:
	t = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H & -17
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = j
	*(*int32)(unsafe.Add(a, _consts[9])) = j
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4654(m, I, c, j)
	a = m.M
r:
	if i == 0 {
		goto t
	}
	Fn5299(m, i)
	a = m.M
t:
	n = c
	b = i
	goto a
f:
	e = Fn5298(m, l0, 2)
	a = m.M
	if e == 0 {
		goto c
	}
	B = Fn5698(m)
	a = m.M
	h = e + 16
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C | 2
	*(*int32)(unsafe.Add(a, uint32(e+108))) = B
	D = *(*int32)(unsafe.Add(a, _consts[97]))
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[97])) = e
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = E | 8
c:
	i = e
	goto b
e:
	if l1 != g {
		i = l1
		goto b
	}
	n = 0
	b = l1
	goto a
h:
	Fn5245(m, 16841975, 16897828)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn5245(m, 16841975, 16788489)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = 0
	goto l
}
func Fn4449(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, i, d, j, b, k, l, n, r, s, t, o, u, e int32
	var f, p, q int32
	_ = r
	c = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < 1 {
		q = g
	} else {
		i = 0
		d = g
		j = h
		b = i
		k = i
		for {
			l = *(*int32)(unsafe.Add(a, uint32(d+b)))
			if l == 0 {
				e = d
				f = j
			} else {
				n = 0
				r = Fn4383(m, l, n)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(s+b)))
				Fn2578(m, t)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				*(*int32)(unsafe.Add(a, uint32(o+b))) = n
				u = *(*int32)(unsafe.Add(a, uint32(l0)))
				e = o
				f = u
			}
			p = k + 1
			if p < f {
				d = e
				j = f
				b = b + 4
				k = p
				continue
			}
			break
			break
		}
		q = e
	}
	Fn2582(m, q)
	a = m.M
	Fn2578(m, l0)
	a = m.M
	return
}
func Fn4482(m *base.Module, l0 int32) {
	a := m.M
	var h, i, d, b, c, e, f, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	d = *(*int32)(unsafe.Add(a, uint32(i+92)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if l0 == 19619644 {
		c = h
	} else {
		c = l0
	}
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, d, g, h, l, c, i, n, o, b, j, k int32
	e = 0
	f = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if d == e {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = h
			if h != 0 {
			} else {
				Fn2323(m, d)
				a = m.M
			}
		}
	}
	l = m.G0
	c = l - 48
	m.G0 = c
	i = c + 12
	Fn3245(m, i)
	a = m.M
	n = Fn3325(m, i, l2, l3)
	a = m.M
	if -1 < n {
		o = Fn3264(m, c+12)
		a = m.M
		b = o
	} else {
		Fn3249(m, c+12)
		a = m.M
		b = 0
	}
	m.G0 = c + 48
	if b == 0 {
	} else {
		Fn4458(m, l0, l1, b)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	y := m.M
	var d, x, f, a, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, b, u, e, v, w, c int32
	d = 2147483647
	if l0 < 0 {
		c = d
		goto c
	}
	if 254 < uint32(l0) {
		goto d
	}
	x = int32(*(*uint8)(unsafe.Add(y, uint32(l0)+uint32(_consts[98]))))
	if l0 != x {
		c = d
		goto c
	}
d:
	switch l0 {
	case 0, 17, 19, 20, 25, 26, 31, 32, 34, 58, 60, 61, 62, 63, 67, 74, 75, 76, 80, 81, 82, 83, 84, 85, 86, 87, 88, 91, 92, 93, 96, 128, 181, 182, 196, 197, 200, 201, 237, 238, 239, 244, 252, 253, 254, 255, 256, 257, 260, 261, 262, 263, 264, 265:
		f = 0
		goto e
	case 1, 10, 36, 95, 98, 105, 157, 158, 166, 167, 168, 198, 199, 202, 203, 204, 208, 209, 233, 235, 248:
		goto f
	case 2, 3, 5, 6, 8, 13, 22, 28, 42, 52, 54, 55, 66, 68, 72, 73, 107, 109, 113, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 205, 206, 207, 234, 236, 247:
		goto g
	case 4, 7, 35, 151, 152, 153, 251:
		goto h
	case 9, 11, 12, 14, 15, 16, 18, 21, 23, 24, 27, 29, 30, 33, 37, 38, 39, 40, 51, 56, 59, 69, 70, 71, 79, 89, 90, 94, 99, 100, 101, 102, 110, 111, 112, 114, 115, 117, 118, 119, 179, 180, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194, 195, 210, 211, 212, 213, 214, 215, 216, 217, 218, 240, 241, 242, 243, 245, 246, 258, 259, 266:
		goto i
	case 41:
		goto j
	case 43:
		goto k
	case 44, 46, 47, 48, 49, 57, 103, 116:
		goto l
	case 45:
		goto m
	case 50:
		goto n
	case 53:
		goto o
	case 64:
		goto p
	case 65:
		goto q
	case 77:
		goto r
	case 78:
		goto s
	case 97:
		goto t
	case 104:
		goto u
	case 106:
		goto v
	case 108:
		goto w
	default:
	case 144:
		goto x
	case 145:
		goto y
	case 146:
		goto z
	case 147:
		goto A
	case 148:
		goto B
	case 149:
		goto C
	case 150:
		goto D
	case 154:
		goto E
	case 155:
		goto F
	case 156:
		goto G
	case 159:
		goto H
	case 160:
		goto I
	case 161:
		goto J
	case 162:
		goto K
	case 163:
		goto L
	case 164:
		goto M
	case 165:
		goto N
	case 249:
		goto O
	case 250:
		goto P
	}
	f = -1
e:
	a = f
a:
	switch l0 {
	case 0, 8, 9, 11, 17, 18, 25, 26, 27, 28, 29, 34, 35, 36, 58, 59, 60, 61, 62, 63, 66, 67, 74, 75, 76, 96, 99, 100, 101, 102, 103, 109, 110, 111, 113, 114, 115, 128, 136, 144, 145, 146, 152, 154, 156, 164, 165, 181, 182, 185, 193, 200, 201, 205, 206, 207, 208, 209, 234, 237, 238, 239, 240, 241, 242, 243, 244, 247, 252, 253, 254, 255, 256, 257, 260, 262, 266:
		t = 0
		goto Q
	case 1, 2, 3, 4, 10, 12, 13, 14, 19, 20, 21, 31, 32, 33, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 69, 72, 73, 80, 81, 82, 83, 84, 85, 87, 89, 90, 92, 93, 98, 107, 112, 119, 129, 130, 131, 132, 133, 134, 135, 137, 138, 139, 140, 141, 142, 143, 147, 148, 149, 150, 151, 153, 155, 157, 158, 159, 160, 161, 162, 163, 166, 167, 168, 169, 170, 171, 172, 173, 191, 192, 198, 210, 211, 212, 213, 214, 215, 235, 245, 246, 249, 250, 251, 258, 259, 261, 264, 265:
		goto R
	case 5, 6, 15, 16, 23, 24, 30, 70, 71, 86, 88, 94, 174, 179, 180, 187, 188, 189, 199, 203, 218, 233, 263:
		goto S
	case 7, 22, 68, 105, 175, 176, 177, 178, 202, 204, 236:
		goto T
	case 41:
		goto U
	case 57:
		goto V
	case 64:
		goto W
	case 65, 77, 78, 97, 104, 106, 108, 116, 118, 216, 217:
		goto X
	case 79:
		goto Y
	case 91:
		goto Z
	case 95:
		goto aa
	case 117:
		goto ab
	default:
	case 183:
		goto ac
	case 184:
		goto ad
	case 186:
		goto ae
	case 190:
		goto af
	case 194:
		goto ag
	case 195:
		goto ah
	case 196:
		goto ai
	case 197:
		goto aj
	case 248:
		goto ak
	}
	t = -1
Q:
	b = t
b:
	if a < 0 {
		c = d
		goto c
	}
	if b < 0 {
		c = d
		goto c
	}
	u = b - a
	if l2 != 0 {
		goto al
	}
	e = 0
am:
	if l0&2147483646 != 264 {
		goto an
	}
	v = e
ao:
	if l0 != 263 {
		goto ap
	}
	w = e
aq:
	c = w
c:
	return c
j:
	a = 5
	goto a
w:
	a = l1 + 1
	goto a
v:
	a = l1 + 1
	goto a
u:
	a = l1 + 1
	goto a
t:
	a = l1 + 2
	goto a
s:
	a = l1 + 1
	goto a
r:
	a = l1 + 1
	goto a
P:
	a = l1 + 3
	goto a
O:
	a = l1 + 2
	goto a
q:
	a = l1 + 1
	goto a
p:
	a = l1 + 4
	goto a
N:
	a = l1 + 2
	goto a
M:
	a = l1 + 2
	goto a
L:
	a = l1 + 2
	goto a
K:
	a = l1 + 2
	goto a
J:
	a = l1 + 2
	goto a
I:
	a = l1 + 2
	goto a
H:
	a = l1 + 2
	goto a
G:
	a = l1 + 3
	goto a
F:
	a = l1 + 3
	goto a
E:
	a = l1 + 3
	goto a
o:
	a = l1 + 3
	goto a
i:
	a = 1
	goto a
h:
	a = 4
	goto a
D:
	a = l1 + 2
	goto a
C:
	a = l1 + 2
	goto a
B:
	a = l1 + 2
	goto a
A:
	a = l1 + 2
	goto a
z:
	a = l1 + 2
	goto a
y:
	a = l1 + 2
	goto a
x:
	a = l1 + 2
	goto a
n:
	a = l1 + 2
	goto a
m:
	a = l1 << 1
	goto a
l:
	a = l1
	goto a
k:
	a = l1&1 | 2
	goto a
f:
	a = 3
	goto a
g:
	a = 2
	goto a
U:
	b = 6
	goto b
ab:
	b = l1&255 + l1>>8 + 1
	goto b
aa:
	s = 1
	b = l1&s + s
	goto b
aj:
	r = 1
	b = l1&r + r
	goto b
ai:
	q = 1
	b = l1&q + q
	goto b
Z:
	p = 1
	b = l1&p + p
	goto b
ah:
	o = 1
	b = l1&o + o
	goto b
ag:
	n = 1
	b = l1&n + n
	goto b
af:
	l = 1
	b = l1&l + l
	goto b
ae:
	k = 1
	b = l1&k + k
	goto b
ad:
	j = 1
	b = l1&j + j
	goto b
ac:
	i = 1
	b = l1&i + i
	goto b
Y:
	h = 1
	b = l1&h + h
	goto b
ak:
	g = 1
	b = l1&g + g
	goto b
X:
	b = l1
	goto b
W:
	b = l1 + 3
	goto b
V:
	b = l1 + 1
	goto b
T:
	b = 3
	goto b
S:
	b = 2
	goto b
R:
	b = 1
	goto b
al:
	e = u
	goto am
an:
	v = u
	goto ao
ap:
	w = v
	goto aq
}
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.M
	var f, g, h, e, b, c, i, j, k, o, a, l, n int32
	f = l0 + 40
	g = l0 + 32
	h = *(*int32)(unsafe.Add(d, uint32(g)))
	if uint32(h) <= uint32(f) {
		goto b
	}
	e = f
	b = h
c:
	c = *(*int32)(unsafe.Add(d, uint32(e)))
	if base.B2i32(l1 == 1779)&c != 0 {
		a = b
		goto a
	}
	if c == 1 {
		a = b
		goto a
	}
	i = 3
	if c&i == i {
		a = b
		goto a
	}
	j = c & -2
	if j == 0 {
		a = b
		goto a
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	d = m.M
	if k != 0 {
		n = k
		goto d
	}
	o = *(*int32)(unsafe.Add(d, uint32(g)))
	a = o
a:
	l = e + 4
	if uint32(l) < uint32(a) {
		e = l
		b = a
		goto c
	}
b:
	n = 0
d:
	return n
}
func Fn4583(m *base.Module, l0 int32) {
	a := m.M
	var e, o, p, c, b, q, r, s, t, u, v, w, x, d, y, f int32
	var z, A, B, g, h, i, j, k, l, C, n, D int32
	_, _, _, _, _, _, _, _, _, _, _ = q, r, s, t, u, v, w, x, y, A, B
	e = l0 + -8
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto b
	}
	p = m.G0
	c = p - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 1941
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16938269
	b = *(*int32)(unsafe.Add(a, _consts[86]))
	q = Fn9489(m, b, 17032171, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16872583
	r = Fn9489(m, b, 17032007, c+48)
	a = m.M
	s = Fn9475(m, b)
	a = m.M
	t = Fn9501(m, 16929485, 16, 1, b)
	a = m.M
	u = Fn9475(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16836435
	v = Fn9489(m, b, 16835000, c+16)
	a = m.M
	w = Fn9492(m, 10, b)
	a = m.M
	x = Fn9475(m, b)
	a = m.M
	if uint32(l0) < 256 {
		goto a
	}
	if l0 == -842150451 {
		goto a
	}
	if l0 == -572662307 {
		goto a
	}
	if l0 == -33686019 {
		goto a
	}
	if 4294967039 < uint32(l0) {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if uint32(d) < 256 {
		goto a
	}
	if d == -842150451 {
		goto a
	}
	if d == -572662307 {
		goto a
	}
	if d == -33686019 {
		goto a
	}
	if uint32(d) < 4294967040 {
		goto c
	}
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	y = Fn9489(m, b, 17035940, c)
	a = m.M
d:
	B = Fn9475(m, b)
	a = m.M
	g = 16930281
	Fn5245(m, g, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h+3836)))
	j = i + 4
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	l = l0 + -4
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k | C&3
	n = h + 3824
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	return
c:
	f = *(*int32)(unsafe.Add(a, uint32(d+84)))
	z = Fn9480(m, b)
	a = m.M
	Fn5769(m, z, l0+(f<<17>>31-base.B2i32(f&24 != 0))<<3)
	a = m.M
	Fn2320(m, l0)
	a = m.M
	A = Fn9492(m, 10, b)
	a = m.M
	goto d
}
func Fn4591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, d, i, e, j, v, f, w, k, g, c, l, x, n, o int32
	var y, z, p, A, h, B, C, b, q, r int32
	var s int64
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = u + l1
	i = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	e = (int32(uint32(i)>>14)&1 + base.B2i32(i&24 != t)) << 3
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(d) <= uint32(e^2147483647) {
		goto c
	}
	v = Fn1228(m, j)
	a = m.M
	b = v
b:
	if b == 0 {
		goto d
	}
	q = d + -8
	if q == 0 {
		goto e
	}
	base.MemoryFill(m, b+8, int32(0), q)
e:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
f:
	Fn2386(m, b)
	a = m.M
d:
	return b
c:
	f = Fn2589(m, e+d)
	a = m.M
	if f == 0 {
		w = Fn1228(m, j)
		a = m.M
		b = w
		goto b
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = s
	k = f + e
	*(*int64)(unsafe.Add(a, uint32(k+-8))) = s
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	c = *(*int32)(unsafe.Add(a, uint32(g+8)))
	l = c + 3752
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	n = x + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c+3748)))
	if n <= o {
		goto a
	}
	if o == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+3732)))
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+3808)))
	if z != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if p == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if A != 0 {
		goto a
	}
g:
	h = g + 12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if B&16 != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C | 16
a:
	b = k
	goto b
}
func Fn4592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, d, e, f, b, k, l, g, n, o, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = 3
	e = (i + j*l1 + d) & -4
	f = *(*int32)(unsafe.Add(a, uint32(c+84)))
	b = (int32(uint32(f)>>14)&1 + base.B2i32(f&24 != 0)) << (uint(d) % 32)
	if uint32(e) <= uint32(b^2147483647) {
		g = Fn2591(m, l0-b, b+e)
		a = m.M
		if g != 0 {
			h = g + b
			*(*int32)(unsafe.Add(a, uint32(h+8))) = l1
			return h
		}
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1228(m, n)
		a = m.M
		return o
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn1228(m, k)
	a = m.M
	return l
}
func Fn4612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	c = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&c != 0 {
		d = 8
		k = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		l = Fn4600(m, l0, l0+16, k, l1, b+d, 0)
		a = m.M
		e = l
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, j, 16900702)
		a = m.M
		e = i
	}
	m.G0 = b + 16
	return e
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	c = 4
	g = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&c != 0 {
		d = 8
		k = *(*int32)(unsafe.Add(a, uint32(l0+d)))
		l = Fn4600(m, l0, l0+16, k, l1, b+d, 0)
		a = m.M
		e = l
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, j, 16900702)
		a = m.M
		e = i
	}
	m.G0 = b + 16
	return e
}
func Fn4614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, c, h int32
	_ = h
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	if l3 != 19619644 {
		f = *(*int32)(unsafe.Add(a, uint32(l3+4)))
		g = *(*int32)(unsafe.Add(a, uint32(f+12)))
		c = g
	} else {
		c = 16896318
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	h = Fn4454(m, e, 16823403, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, j, f, b, k, l, n, o, p, q, r, d int32
	_, _, _ = i, n, r
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if h == 19611248 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if o == 0 {
				d = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = l0
				p = 0
				q = *(*int32)(unsafe.Add(a, _consts[6]))
				r = Fn4454(m, q, 16804505, c)
				a = m.M
				d = p
			}
		} else {
			i = 0
			j = m.G0
			f = 16
			b = j - f
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = 16938006
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2949
			k = *(*int32)(unsafe.Add(a, _consts[4]))
			l = *(*int32)(unsafe.Add(a, _consts[5]))
			n = Fn4459(m, k, l, 16855515, b)
			a = m.M
			m.G0 = b + f
			d = 0
		}
	}
	m.G0 = c + 16
	return d
}
func Fn4630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, j, f, b, k, l, n, o, p, q, r, d int32
	_, _, _ = i, n, r
	g = m.G0
	c = g - 16
	m.G0 = c
	e = 1
	if l1 == 0 {
		d = e
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if h == 19637168 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if o == 0 {
				d = e
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = l0
				p = 0
				q = *(*int32)(unsafe.Add(a, _consts[6]))
				r = Fn4454(m, q, 16804087, c)
				a = m.M
				d = p
			}
		} else {
			i = 0
			j = m.G0
			f = 16
			b = j - f
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b))) = 16938006
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2967
			k = *(*int32)(unsafe.Add(a, _consts[4]))
			l = *(*int32)(unsafe.Add(a, _consts[5]))
			n = Fn4459(m, k, l, 16855515, b)
			a = m.M
			m.G0 = b + f
			d = 0
		}
	}
	m.G0 = c + 16
	return d
}
func Fn4695(m *base.Module, l0 int32) {
	a := m.M
	var n, e, c, f, d, o, g, h, p, q, r, i, s, t, u, j int32
	var b, k, l, v, w int32
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if l0 == n+114792 {
	} else {
		e = l0 + -8
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		if c == 0 {
		} else {
			f = -4
			d = l0 + f
			o = *(*int32)(unsafe.Add(a, uint32(d)))
			g = o & f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
			h = c + 4
			p = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = p&3 | g
			q = 0
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			r = *(*int32)(unsafe.Add(a, _consts[9]))
			i = r + 3824
			s = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = s + -1
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = t & 1
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if u == 0 {
		} else {
			Fn3649(m, l0)
			a = m.M
		}
		j = l0 + 8
		b = *(*int32)(unsafe.Add(a, uint32(j)))
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j))) = 0
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = l
				if l != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		w = *(*int32)(unsafe.Add(a, uint32(v+160)))
		m.T0[w].(func(*base.Module, int32))(m, l0)
		a = m.M
	}
	return
}
func Fn4721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, d, b, i, j, k, l, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = m.T0[f].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+c&(h+-1)<<2)))
	if d == 0 {
		goto a
	}
	b = d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i != c {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l1, j)
	a = m.M
	if l == 0 {
		goto b
	}
	return b
a:
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e != 0 {
		b = e
		goto c
	}
	goto a
	goto a
}
func Fn4739(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 3888
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 3892
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn4792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, e, j, s, f, g, k, t, u, v, c, w, x, y int32
	var z, A, B, C, h, l, n, b, o, p, i int32
	_ = B
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	e = Fn2348(m, r, 16870169)
	a = m.M
	if e != 0 {
		goto c
	}
	i = 0
b:
	m.G0 = d + 16
	return i
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	s = m.G0
	f = s - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if e == j {
		goto d
	}
	c = Fn2348(m, e, 16847370)
	a = m.M
	if c != 0 {
		goto e
	}
	b = 0
a:
	m.G0 = f + 16
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		i = b
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		i = b
		goto b
	}
	Fn2323(m, e)
	a = m.M
	i = b
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if k == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if t != 0 {
		b = 0
		goto a
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4466(m, g, v, 16896653)
	a = m.M
	b = u
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	w = Fn2373(m, c)
	a = m.M
	if w != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn4459(m, g, A, 16904163, f)
	a = m.M
	h = z
h:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = h
		goto a
	}
	Fn2323(m, c)
	a = m.M
	b = h
	goto a
g:
	C = Fn910(m, g, c, 16963679, d)
	a = m.M
	h = C
	goto h
}
func Fn4795(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, f, g, r, h, c, s, i, j, k, t, u, l, d, v int32
	var n, o, p, w, e int32
	q = m.G0
	b = q - 16
	m.G0 = b
	f = -1
	g = l0 + 3844
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	h = b + 12
	c = Fn3310(m, 16940472)
	a = m.M
	if c != 0 {
		s = Fn1954(m, r, c, h)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		k = s
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		k = -1
	}
	if k < 1 {
		e = f
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0+3872))) = t
		u = *(*int32)(unsafe.Add(a, uint32(g)))
		l = b + 12
		d = Fn3310(m, 16940456)
		a = m.M
		if d != 0 {
			v = Fn1954(m, u, d, l)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					Fn2323(m, d)
					a = m.M
				}
			}
			p = v
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
			p = -1
		}
		if p < 1 {
			e = f
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l0+3876))) = w
			e = 0
		}
	}
	m.G0 = b + 16
	return e
}
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, x, y, z, f, A, B, C, d, k, D, l, E, n, o, F int32
	var G, g, H, I, J, i, p, K, q, L, r, b, N, c, O, s int32
	var P, Q, R, S, T, t, u, U, V, h, W, X, Y, Z, v, aa int32
	var w, e int32
	_, _, _, _ = Q, T, V, Y
	if l2 == 3 {
		goto c
	}
	j = 3
	x = Fn4626(m, 16802673, l2, j, j)
	a = m.M
	if x == 0 {
		return 0
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = m.G0
	f = z - 16
	m.G0 = f
	A = Fn1789(m, y, f+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == 0 {
		d = A
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, C, 16788227)
	a = m.M
	d = -1
d:
	m.G0 = f + 16
	if d != -1 {
		goto e
	}
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if l == k {
		n = k
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = E
f:
	if n != 0 {
		return 0
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = m.G0
	g = G - 16
	m.G0 = g
	H = Fn1789(m, F, g+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == 0 {
		i = H
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, J, 16788227)
	a = m.M
	i = -1
g:
	m.G0 = g + 16
	if i != -1 {
		b = i
		goto b
	}
	p = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if q == p {
		r = p
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = L
h:
	if r == 0 {
		goto i
	}
	return 0
b:
	N = m.G0
	c = N - 32
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if O == 19578504 {
		goto j
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = Fn4454(m, P, 16798601, s)
	a = m.M
	e = s
a:
	m.G0 = c + 32
	return e
i:
	b = -1
	goto b
j:
	if !(uint32(d) < 6) {
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[12]))
		T = Fn4454(m, S, 17018688, c)
		a = m.M
		e = R
		goto a
	}
	if b&196608 == 0 {
		goto k
	}
	t = 196624
	if b&t != t {
		u = 0
		U = *(*int32)(unsafe.Add(a, _consts[12]))
		V = Fn4454(m, U, 16779707, u)
		a = m.M
		e = u
		goto a
	}
k:
	if b&262144 != 0 {
		goto l
	}
	h = b & -196609
m:
	if !(uint32(h) < 65536) {
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
		W = 0
		X = *(*int32)(unsafe.Add(a, _consts[12]))
		Y = Fn4454(m, X, 16782333, c+16)
		a = m.M
		e = W
		goto a
	}
	Z = 0
	v = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn5327(m, v)
	a = m.M
	aa = Fn4953(m, o, d, h)
	a = m.M
	Fn5328(m, v)
	a = m.M
	if aa != 0 {
		goto n
	}
	w = 19619644
o:
	e = w
	goto a
l:
	h = b&-459521 | 768
	goto m
n:
	w = Z
	goto o
}
func Fn5013(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 32
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5061(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, l, e, h, i, n, j, o, p, q, d, r, k, f int32
	var s, t int32
	_, _, _, _ = n, p, q, r
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g&1 == 0 {
		goto a
	}
	b = g
c:
	c = b & -2
	if c == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == b {
		goto e
	}
	h = e
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if e != b {
		f = e
		goto b
	}
	i = c + 4
	n = Fn9358(m, i)
	a = m.M
	j = c + 76
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
	p = Fn9349(m, c+28)
	a = m.M
	q = Fn9362(m, i)
	a = m.M
g:
	return
a:
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	t = Fn9480(m, s)
	a = m.M
	Fn5228(m, t, 1, 16782568, 16930547, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto a
b:
	if f&1 != 0 {
		b = f
		goto c
	}
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = base.B2i32(d == b)
	if d == b {
		goto i
	}
	k = d
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	if d == b {
		goto g
	}
	f = d
	goto b
e:
	h = l
	goto f
i:
	k = 0
	goto j
}
func Fn5065(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var i, b, d, e, c, f, j, g, k, l, h int32
	_ = k
	i = m.G0
	b = i - 16
	m.G0 = b
b:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		goto c
	}
	e = 1
	if d != e {
		goto a
	}
	h = e
d:
	m.G0 = b + 16
	return h
a:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	g = 1
	k = Fn5156(m, l0, b+15, g, l1, 0, l2)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	h = base.B2i32(l == g)
	goto d
c:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 0 {
		goto e
	}
	f = 2
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	if c != 0 {
		goto b
	}
	goto a
e:
	f = c
	goto f
}
func Fn5114(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, c, d, k, l, n, e, o, f, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(h) <= uint32(b) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return i
b:
	return -1
c:
	return g
e:
	f = Fn5094(m, 1, l0)
	a = m.M
	if f == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = p
	goto c
a:
	o = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn4467(m, o, 16926666)
	a = m.M
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l
g:
	if e != -1 {
		g = e
		goto c
	}
	goto a
f:
	n = Fn9478(m, c)
	a = m.M
	e = n
	goto g
}
func Fn5116(m *base.Module) int32 {
	a := m.M
	var o, e, j, p, q, k, g, r, h, i, b, s, c, f, t, u int32
	var v, w, x, l, n, y, z, A, d int32
	_, _ = w, A
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, _consts[100]))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if p&8 == o {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(j+28)))
	k = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[101])))
	if k != 0 {
		goto d
	}
c:
	g = 0
	r = Fn889(m, e, 19635216, g, g, g)
	a = m.M
	return r
d:
	h = 19635216
	i = 0
	b = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, i, i, i)
	a = m.M
	s = m.G0
	c = s - 64
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if b != 0 {
		goto e
	}
	if f == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if t != 0 {
		d = 0
		goto a
	}
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	w = Fn4459(m, e, v, 16854222, c+16)
	a = m.M
	d = u
a:
	m.G0 = c + 64
	return d
e:
	if f == 0 {
		d = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if x == 0 {
		d = b
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = h
	A = Fn4489(m, e, z, 16794399, c+48)
	a = m.M
	d = y
	goto a
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, c, d, e, b, f, k, g, h, i int32
	if l0 == 0 {
	} else {
		if l2 == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l3+28)))
			c = j + 12
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			e = l1 << 2
			b = *(*int32)(unsafe.Add(a, uint32(d+e)))
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < f {
				g = d
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
				k = *(*int32)(unsafe.Add(a, uint32(c)))
				g = k
			}
			*(*int32)(unsafe.Add(a, uint32(g+e))) = l0
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
		}
	}
	return l0
}
func Fn5130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, R, b, w, x, k, d, f, o, S, g, h, p, y, z, c int32
	var T, U, i, q, l, e, r, s, A, B, C, D, E, t, F, G int32
	var H, I, J, K, V, L, N, u, O, P, Q, v, n int32
	j = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == j {
		z = j
		goto l
	}
	x = 0
	k = l0 + 1
	d = x
	f = x
	o = w
d:
	switch o & 255 {
	case 0:
		goto m
	default:
	case 9, 32, 35, 38, 44, 58:
		g = d
		h = f
		goto b
	case 40, 91, 123:
		goto n
	case 41, 93, 125:
		goto o
	}
	g = d
	h = f + base.B2i32(d == 0)
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = k + 1
	if 0 < g {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	if p&255 != j {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	z = h
l:
	c = z
p:
	if c < 0 {
		n = j
		goto c
	}
	if c != 0 {
		goto q
	}
	n = 19619644
c:
	m.G0 = b + 16
	return n
o:
	g = d + -1
	h = f
	goto b
n:
	g = d + 1
	h = f + base.B2i32(d == 0)
	goto b
m:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, S, 16800365)
	a = m.M
	c = -1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if c == 1 {
		U = Fn5127(m, b+8, b+4)
		a = m.M
		n = U
		goto c
	}
	i = b + 8
	q = b + 4
	l = 0
	if c < l {
		Q = l
		goto e
	}
	e = Fn2792(m, c)
	a = m.M
	if e == 0 {
		goto r
	}
	if c == 0 {
		goto f
	}
	r = e + 16
	s = 1 - c
s:
	A = Fn5127(m, i, q)
	a = m.M
	if A != 0 {
		goto t
	}
	Fn5133(m, i, q, l, 0-s)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto g
	}
a:
	v = 0
h:
	n = v
	goto c
g:
	Fn2323(m, e)
	a = m.M
	goto a
r:
	Fn5133(m, i, q, l, c)
	a = m.M
	v = 0
	goto h
e:
	v = Q
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = 0
	if F == G {
		P = t
		goto i
	}
	H = t
	I = F
u:
	J = I & 255
	K = J + -32
	if 26 < uint32(K) {
		goto v
	}
	if int32(1)<<(uint(K)%32)&67112961 != 0 {
		goto j
	}
v:
	if J == 9 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, V, 16800391)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	D = 1
	E = s + D
	if E != D {
		r = r + 4
		s = E
		goto s
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 0
	Q = e
	goto e
k:
	P = u
	goto i
j:
	u = H + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != G {
		H = u
		I = O
		goto u
	}
	goto k
	goto k
}
func Fn5131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, R, b, w, x, k, d, f, o, S, g, h, p, y, z, c int32
	var T, U, i, q, l, e, r, s, A, B, C, D, E, t, F, G int32
	var H, I, J, K, V, L, N, u, O, P, Q, v, n int32
	j = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == j {
		z = j
		goto l
	}
	x = 0
	k = l0 + 1
	d = x
	f = x
	o = w
d:
	switch o & 255 {
	case 0:
		goto m
	default:
	case 9, 32, 35, 38, 44, 58:
		g = d
		h = f
		goto b
	case 40, 91, 123:
		goto n
	case 41, 93, 125:
		goto o
	}
	g = d
	h = f + base.B2i32(d == 0)
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = k + 1
	if 0 < g {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	if p&255 != j {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	z = h
l:
	c = z
p:
	if c < 0 {
		n = j
		goto c
	}
	if c != 0 {
		goto q
	}
	n = 19619644
c:
	m.G0 = b + 16
	return n
o:
	g = d + -1
	h = f
	goto b
n:
	g = d + 1
	h = f + base.B2i32(d == 0)
	goto b
m:
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, S, 16800365)
	a = m.M
	c = -1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if c == 1 {
		U = Fn5127(m, b+8, b+4)
		a = m.M
		n = U
		goto c
	}
	i = b + 8
	q = b + 4
	l = 0
	if c < l {
		Q = l
		goto e
	}
	e = Fn2792(m, c)
	a = m.M
	if e == 0 {
		goto r
	}
	if c == 0 {
		goto f
	}
	r = e + 16
	s = 1 - c
s:
	A = Fn5127(m, i, q)
	a = m.M
	if A != 0 {
		goto t
	}
	Fn5133(m, i, q, l, 0-s)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto g
	}
a:
	v = 0
h:
	n = v
	goto c
g:
	Fn2323(m, e)
	a = m.M
	goto a
r:
	Fn5133(m, i, q, l, c)
	a = m.M
	v = 0
	goto h
e:
	v = Q
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = 0
	if F == G {
		P = t
		goto i
	}
	H = t
	I = F
u:
	J = I & 255
	K = J + -32
	if 26 < uint32(K) {
		goto v
	}
	if int32(1)<<(uint(K)%32)&67112961 != 0 {
		goto j
	}
v:
	if J == 9 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, V, 16800391)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	D = 1
	E = s + D
	if E != D {
		r = r + 4
		s = E
		goto s
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 0
	Q = e
	goto e
k:
	P = u
	goto i
j:
	u = H + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != G {
		H = u
		I = O
		goto u
	}
	goto k
	goto k
}
func Fn5145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, l, n, c, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	e = l1 & 255
	if d == e {
		k = b
		goto a
	}
	f = b
	g = d
d:
	h = g & 255
	i = h + -32
	if 26 < uint32(i) {
		goto e
	}
	if int32(1)<<(uint(i)%32)&67112961 != 0 {
		goto b
	}
e:
	if h == 9 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, n, 16800391)
	a = m.M
	return l
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + base.B2i32(l1 != 0)
	return 1
c:
	k = c
	goto a
b:
	c = f + 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j != e {
		f = c
		g = j
		goto d
	}
	goto c
	goto c
}
func Fn5180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, e, l, f, c, g, n, o, p, q, h, r, s, t int32
	var u int32
	var i, v, w, j, x int64
	k = m.G0
	b = k - 16
	m.G0 = b
	d = l2 + 104
	e = l1 + 8
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 1 {
		goto a
	}
	f = 0
	c = f
	g = f
b:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	p = *(*int32)(unsafe.Add(a, uint32(o+c)))
	Fn4872(m, b, d, n, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q != 0 {
		goto c
	}
	h = g + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if h < r {
		c = c + 4
		g = h
		goto b
	}
a:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
e:
	m.G0 = b + 16
	return
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	t = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	*(*int32)(unsafe.Add(a, uint32(l2+4))) = t
	x = *(*int64)(unsafe.Add(a, uint32(l1+20)))
	*(*int64)(unsafe.Add(a, uint32(l2+8))) = x
	u = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	*(*int32)(unsafe.Add(a, uint32(l2+128))) = u
	goto e
}
func Fn5182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, x, q, g, b, r, h, i, j, c, y, d, k, l, n, s int32
	var o, e, t, u, f, z, v, w int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p < 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = p
	g = x
d:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	r = b + -4
e:
	h = r + 4
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto f
	}
	if i != 61 {
		r = h
		goto e
	}
f:
	if i != 0 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	d = (j - b) >> 2
j:
	k = 0
	if d == k {
		f = k
		goto a
	}
	l = b
	n = l1
	s = d
k:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto b
	}
	if e != o {
		goto b
	}
	t = 4
	u = s + -1
	if u != 0 {
		l = l + t
		n = n + t
		s = u
		goto k
	}
	f = k
a:
	if f != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1+d<<2)))
	if z == 0 {
		w = b
		goto m
	}
l:
	v = q + -1
	if v != 0 {
		q = v
		g = g + 4
		goto d
	}
c:
	w = 0
m:
	return w
i:
	c = 0
n:
	y = *(*int32)(unsafe.Add(a, uint32(b+c)))
	if y != 0 {
		c = c + 4
		goto n
	}
	d = (c + 0) >> 2
	goto j
g:
	j = h
	goto h
b:
	if e < o {
		f = -1
		goto a
	}
	f = base.B2i32(o < e)
	goto a
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, d, n, f, g, x, y, h, o, i, j, z, p, A, q, e int32
	var c, B, r, s, C, b, D, E, F, t, G, k, u, H, v, I int32
	var J, l int32
	var K int64
	w = m.G0
	d = w - 16
	m.G0 = d
	if l0 == 0 {
		goto a
	}
	Fn9261(m)
	a = m.M
	n = Fn9533(m, l2, 61)
	a = m.M
	if n != l2 {
		goto c
	}
	c = 0
d:
	if c == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	r = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = r
	s = d + 12
	C = m.G0
	b = C - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	Fn9520(m, b, 0)
	a = m.M
	K = Fn9522(m, b, 10, 1, 2147483648)
	a = m.M
	if s == r {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = *(*int32)(unsafe.Add(a, uint32(b)+40))
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(s))) = c + (D - E) + F
e:
	m.G0 = b + 128
	t = base.I32_wrap_i64(K)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	if t < 0 {
		goto f
	}
	u = t
g:
	H = *(*int32)(unsafe.Add(a, _consts[23]))
	if H == 68 {
		goto h
	}
	v = u
i:
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if J != 0 {
		goto j
	}
	l = v
k:
	if l <= G {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
a:
	m.G0 = d + 16
	return
c:
	f = 0
	g = n - l2
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2+g))))
	if x != 0 {
		e = f
		goto b
	}
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[102]))
	if h == y {
		e = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if o == 0 {
		e = f
		goto b
	}
	i = o
	j = h + 4
l:
	z = Fn9542(m, l2, i, g)
	a = m.M
	if z != 0 {
		goto m
	}
	p = i + g
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if A == 61 {
		goto n
	}
m:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q != 0 {
		i = q
		j = j + 4
		goto l
	}
	e = f
b:
	c = e
	goto d
n:
	e = p + 1
	goto b
f:
	u = k
	goto g
h:
	v = k
	goto i
j:
	l = k
	goto k
}
func Fn5226(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, d, e, f, g, l, n, o, p, q, h, r, s int32
	var i, c, t, u int64
	j = m.G0
	b = j - 336
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k != 0 {
		goto a
	}
	d = 0
	base.MemoryFill(m, b+40, d, int32(268))
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b+60))) = e
	i = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b+16))) = i
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = i
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+52))) = c
	*(*int64)(unsafe.Add(a, uint32(b+148))) = c
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int32)(unsafe.Add(a, uint32(b+100))) = d
	*(*int64)(unsafe.Add(a, uint32(b+156))) = c
	*(*int64)(unsafe.Add(a, uint32(b+164))) = c
	*(*int64)(unsafe.Add(a, uint32(b+172))) = c
	*(*int32)(unsafe.Add(a, uint32(b+184))) = e
	*(*int64)(unsafe.Add(a, uint32(b+308))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+228))) = e
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b+200))) = f
	*(*int32)(unsafe.Add(a, uint32(b+208))) = e
	*(*int32)(unsafe.Add(a, uint32(b+316))) = d
	*(*int64)(unsafe.Add(a, uint32(b+220))) = c
	*(*int32)(unsafe.Add(a, uint32(b+64))) = f
	*(*int32)(unsafe.Add(a, uint32(b+216))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	g = b + 16
	Fn5222(m, b+320, g)
	a = m.M
	Fn4878(m, g)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 336
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	switch n + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn5229(m, 16806656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	q = Fn9480(m, p)
	a = m.M
	h = 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5228(m, q, h, r, s, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9315(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5230(m *base.Module) {
	a := m.M
	var j, b, k, d, e, f, g, l, n, o, p, q, h, r, s int32
	var i, c, t, u int64
	j = m.G0
	b = j - 336
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[103]))
	if k != 0 {
		goto a
	}
	d = 0
	base.MemoryFill(m, b+40, d, int32(268))
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b+60))) = e
	i = -4294967295
	*(*int64)(unsafe.Add(a, uint32(b+16))) = i
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = i
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+52))) = c
	*(*int64)(unsafe.Add(a, uint32(b+148))) = c
	*(*int64)(unsafe.Add(a, uint32(b+136))) = c
	*(*int32)(unsafe.Add(a, uint32(b+100))) = d
	*(*int64)(unsafe.Add(a, uint32(b+156))) = c
	*(*int64)(unsafe.Add(a, uint32(b+164))) = c
	*(*int64)(unsafe.Add(a, uint32(b+172))) = c
	*(*int32)(unsafe.Add(a, uint32(b+184))) = e
	*(*int64)(unsafe.Add(a, uint32(b+308))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(b+228))) = e
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b+200))) = f
	*(*int32)(unsafe.Add(a, uint32(b+208))) = e
	*(*int32)(unsafe.Add(a, uint32(b+316))) = d
	*(*int64)(unsafe.Add(a, uint32(b+220))) = c
	*(*int32)(unsafe.Add(a, uint32(b+64))) = f
	*(*int32)(unsafe.Add(a, uint32(b+216))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	g = b + 16
	Fn5222(m, b+320, g)
	a = m.M
	Fn4878(m, g)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if l != 0 {
		goto b
	}
a:
	m.G0 = b + 336
	return
b:
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	switch n + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	Fn5229(m, 16806656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[86]))
	q = Fn9480(m, p)
	a = m.M
	h = 1
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn5228(m, q, h, r, s, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn9315(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5231(m *base.Module, l0 int32) {
	a := m.M
	var o, p, c, q, r, s, t, u, d, v, w, x, y, z, A, B int32
	var C, e, D, b, E, h, F, G, H, I, i, g, j, J, K, L int32
	var N, O, P, Q, R, f, S int32
	var k, T, U, l, V, W, X, Y, Z, aa, ab, ac, n int64
	o = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	q = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	if q == o {
		goto c
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
d:
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	h = E + 3720
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int32)(unsafe.Add(a, uint32(F+900)))
	if G != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16923968
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16864105
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 48
f:
	m.G0 = c + 16
	return
c:
	r = 0
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[104])) = uint8(s)
	t = 19665168
	u = m.G0
	d = u - 16
	m.G0 = d
	v = *(*int32)(unsafe.Add(a, _consts[105]))
	w = *(*int32)(unsafe.Add(a, _consts[106]))
	x = *(*int32)(unsafe.Add(a, _consts[107]))
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	z = *(*int32)(unsafe.Add(a, _consts[109]))
	if z == r {
		goto g
	}
	base.MemoryCopy(m, t, int32(17278496), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[110])) = 8750607829840520312
g:
	Fn5450(m, d, 19674472)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
i:
	m.G0 = d + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto f
h:
	*(*int32)(unsafe.Add(a, _consts[106])) = w
	*(*int32)(unsafe.Add(a, _consts[107])) = x
	*(*int32)(unsafe.Add(a, _consts[108])) = y
	Fn5185(m, 19670984)
	a = m.M
	B = Fn5698(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[105])) = v
	*(*int32)(unsafe.Add(a, _consts[111])) = B
	*(*int32)(unsafe.Add(a, _consts[109])) = 1
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	goto i
e:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	I = *(*int32)(unsafe.Add(a, uint32(H+904)))
	if I == 0 {
		goto j
	}
	i = e + 8
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	j = g + 4136
	J = *(*int32)(unsafe.Add(a, uint32(g+3720)))
	Fn4892(m, b+32, j, J)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if K == 0 {
		goto k
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Fn4868(m, b+16)
	a = m.M
	f = -1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f & 16863865
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & 16892289
	*(*int32)(unsafe.Add(a, uint32(l0))) = int32(uint32(f) >> 31)
	goto a
j:
	Fn5225(m, b+32, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if S == 0 {
		goto l
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
k:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	N = Fn5336(m)
	a = m.M
	if L != N {
		goto m
	}
	Fn5163(m, b+32, j)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if O != 0 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b))) = aa
		Fn4868(m, b)
		a = m.M
		f = -1
		goto b
	}
m:
	P = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[113]))) = Q
	R = Fn5603(m, e)
	a = m.M
	f = R >> 31
	goto b
l:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn5283(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+3704)))
	if c == 0 {
		e = 0
		b = *(*int32)(unsafe.Add(a, _consts[4]))
		if b == e {
			h = *(*int32)(unsafe.Add(a, _consts[86]))
			i = Fn9480(m, h)
			a = m.M
			Fn5228(m, i, 1, 16864217, 17018182, -1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b+8)))
			if f == l0 {
				*(*int32)(unsafe.Add(a, uint32(l0+3704))) = b
				return 0
			}
			g = *(*int32)(unsafe.Add(a, _consts[96]))
			Fn4467(m, g, 16841921)
			a = m.M
			return -1
		}
	} else {
		d = *(*int32)(unsafe.Add(a, _consts[114]))
		Fn4467(m, d, 16879812)
		a = m.M
		return -1
	}
}
func Fn5314(m *base.Module) {
	a := m.M
	var e, b, c, d, f, g int32
	e = 0
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == e {
		f = *(*int32)(unsafe.Add(a, _consts[86]))
		g = Fn9480(m, f)
		a = m.M
		Fn5228(m, g, 1, 16788538, 17018182, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[9])) = c
		*(*int32)(unsafe.Add(a, _consts[4])) = c
		Fn5280(m, b, 1, c)
		a = m.M
		d = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if b != d+114856 {
			Fn2578(m, b)
			a = m.M
			return
		}
		base.MemoryCopy(m, b, int32(17459824), int32(840))
		*(*int32)(unsafe.Add(a, uint32(d+3700))) = b
		return
	}
}
func Fn5332(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, c, o, p, q, r, e, s, f, g, t, h int32
	var i, u, v, j, w int32
	_ = r
	k = 0
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == k {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if l != 0 {
	}
	d = b + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n & -17
	c = 0
	*(*int32)(unsafe.Add(a, uint32(b+32))) = c
	*(*int32)(unsafe.Add(a, _consts[9])) = c
	*(*int32)(unsafe.Add(a, _consts[4])) = c
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn4651(m, o, b, c)
	a = m.M
b:
	if l0 == 0 {
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if q != 0 {
		goto e
	}
	Fn4007(m, l0)
	a = m.M
e:
	Fn4653(m, l0)
	a = m.M
	r = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = l0
	e = 8
	s = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	*(*int32)(unsafe.Add(a, _consts[9])) = s
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	f = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if g&e != 0 {
		j = g
		goto f
	}
	t = 0
	h = *(*int32)(unsafe.Add(a, _consts[97]))
	if h == t {
		goto g
	}
	i = h + 16
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = u & -9
g:
	*(*int32)(unsafe.Add(a, _consts[97])) = l0
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	j = v | 8
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = j | 16
	w = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if w == 0 {
		goto a
	}
	Fn4342(m, l0)
	a = m.M
a:
	return b
d:
	Fn5245(m, 16875604, 16890690)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn5245(m, 16875604, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, b, f, h, i, g, d, j int32
	e = l0 + 160
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 != c+12 {
		*(*int32)(unsafe.Add(a, uint32(l0+164))) = l1
		return
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = b + h
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(l0+164))) = b + i<<2 + 12
	g = l0 + 172
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == f {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(d+4)))
		Fn2574(m, d, j)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = c
	return
}
func Fn5365(m *base.Module) int32 {
	a := m.M
	var b, c, g, h, d, e, f, i, j int32
	_ = h
	b = *(*int32)(unsafe.Add(a, _consts[9]))
	c = Fn2575(m, 4)
	a = m.M
	if c == 0 {
		g = *(*int32)(unsafe.Add(a, _consts[4]))
		h = Fn1228(m, g)
		a = m.M
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115])))
	if e == d {
		goto c
	}
	f = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))) = f
	if e != d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	return c
b:
	Fn2578(m, c)
	a = m.M
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4467(m, j, 16892514)
	a = m.M
	return i
c:
	f = d + 1
	goto d
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, o, p, i, q, d, b, e, r, s, t, u, v, w, c int32
	var j, k, x, y, f, l, n int32
	_ = x
	if l1 != 0 {
		b = l1
		goto c
	}
	g = 16976304
	h = Fn9540(m, g)
	a = m.M
	if -1 < h {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, p, 16876201)
	a = m.M
	d = o
f:
	if d != 0 {
		b = d
		goto c
	}
	return 0
c:
	e = 1
	r = Fn9480(m, l0)
	a = m.M
	s = Fn9266(m, r)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn5356(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(t+136)))
	if u != 0 {
		goto g
	}
	j = 0
h:
	if j == 0 {
		goto i
	}
	k = Fn5375(m, l0, b, l3)
	a = m.M
	if l2 == 0 {
		f = k
		goto d
	}
	x = Fn9472(m, l0)
	a = m.M
	f = k
d:
	if l1 != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return f
e:
	i = 0
	q = Fn3308(m, g, h, 1, i, i)
	a = m.M
	d = q
	goto f
i:
	y = Fn5376(m, l0, b, l2, l3)
	a = m.M
	f = y
	goto d
a:
	j = c
	goto h
g:
	if b == 0 {
		c = e
		goto a
	}
	v = Fn3444(m, b, 16978997)
	a = m.M
	if v == 0 {
		c = e
		goto a
	}
	w = Fn3444(m, b, 16976304)
	a = m.M
	c = base.B2i32(w == 0)
	goto a
}
func Fn5420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, e, d, u, v, w, x, h, y, z, A, B, C, D, c, E int32
	var i, F, G, H, b, j, I, J, k, K, f, l, n, L, o, N int32
	var g, p, q, r, s int32
	_ = F
	t = 0
	e = Fn9540(m, l1)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	if u == t {
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
		if h == 0 {
			A = Fn5310(m, d)
			a = m.M
			B = *(*int32)(unsafe.Add(a, uint32(A+76)))
			C = Fn3358(m, B)
			a = m.M
			D = Fn3371(m, l1, e, C, 0)
			a = m.M
			c = D
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
			z = Fn3339(m, l1, e, h, y)
			a = m.M
			c = z
		}
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
		w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
		x = Fn3308(m, l1, e, v, w, 0)
		a = m.M
		c = x
	}
	if c != 0 {
		i = Fn5377(m, l0, c, 0)
		a = m.M
		if i != -1 {
		} else {
			F = 0
			G = *(*int32)(unsafe.Add(a, _consts[4]))
			Fn5378(m, G, 1)
			a = m.M
			H = m.G0
			b = H - 16
			m.G0 = b
			j = *(*int32)(unsafe.Add(a, _consts[4]))
			I = Fn4461(m, j)
			a = m.M
			J = Fn5572(m, 19721924, b+8)
			a = m.M
			if -1 < J {
			} else {
				Fn4479(m)
				a = m.M
			}
			k = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if k == 0 {
			} else {
				K = Fn1434(m, k)
				a = m.M
				if -1 < K {
				} else {
					Fn4479(m)
					a = m.M
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+8))
				l = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = n
					if n != 0 {
					} else {
						Fn2323(m, f)
						a = m.M
					}
				}
			}
			L = Fn5572(m, 19721980, b+12)
			a = m.M
			if -1 < L {
			} else {
				Fn4479(m)
				a = m.M
			}
			o = *(*int32)(unsafe.Add(a, uint32(b)+12))
			if o == 0 {
			} else {
				N = Fn1434(m, o)
				a = m.M
				if -1 < N {
				} else {
					Fn4479(m)
					a = m.M
				}
				g = *(*int32)(unsafe.Add(a, uint32(b)+12))
				p = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = q
					if q != 0 {
					} else {
						Fn2323(m, g)
						a = m.M
					}
				}
			}
			Fn4451(m, j, I)
			a = m.M
			m.G0 = b + 16
		}
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = s
			if s != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
		return i
	}
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5378(m, E, 1)
	a = m.M
	return -1
}
func Fn5553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, d, i, s, j, t, k, u, e, l, f, n, v, o, w int32
	var p, x, g, q, y, z, A, B, C, r, D, E, b int32
	c = 1
	switch l3 + -2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
a:
	return b
b:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[90]))
	Fn4467(m, z, q)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn4518(m, A, B, C+r, D, E+r)
	a = m.M
	b = y
	goto a
f:
	l = 16942755
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n&64 == f {
		g = f
		goto c
	}
	v = Fn9540(m, l)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if v != o {
		g = f
		goto c
	}
	if n&32 == 0 {
		goto g
	}
	p = l1 + 20
h:
	x = Fn9530(m, p, l, o)
	a = m.M
	g = base.B2i32(x == 0)
c:
	if g == 0 {
		b = c
		goto a
	}
	q = 16942741
	goto b
e:
	h = 16942755
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if i&64 == d {
		e = d
		goto d
	}
	s = Fn9540(m, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != j {
		e = d
		goto d
	}
	if i&32 == 0 {
		goto i
	}
	k = l1 + 20
j:
	u = Fn9530(m, k, h, j)
	a = m.M
	e = base.B2i32(u == 0)
d:
	if e == 0 {
		b = c
		goto a
	}
	q = 16942714
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	k = t
	goto j
g:
	w = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	p = w
	goto h
}
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, A, d, c, b, n, o, p, q, r, s, i, t, B, e, u int32
	var C, f, D, E, g, F, G, H, I, j, v, k, w, l, x, y int32
	var z int32
	h = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	c = Fn2579(m, 12)
	a = m.M
	if c == h {
		goto d
	}
	b = Fn2579(m, 8208)
	a = m.M
	if b != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
a:
	Fn2582(m, c)
	a = m.M
d:
	B = Fn4493(m)
	a = m.M
	e = B
f:
	if e == 0 {
		z = h
		goto g
	}
	u = 0
	C = m.G0
	f = C - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	D = Fn5583(m, 16901738, 16963141, f)
	a = m.M
	if D < u {
		g = u
		goto h
	}
	E = Fn85(m, l0, l2, l1, l3, e, l4)
	a = m.M
	g = E
h:
	m.G0 = f + 16
	if g == 0 {
		j = h
		goto b
	}
	F = Fn4559(m, g, l1, d+12)
	a = m.M
	if F != 0 {
		goto i
	}
	j = 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v == 0 {
		goto j
	}
	k = v
k:
	w = *(*int32)(unsafe.Add(a, uint32(k+8)))
	Fn2582(m, k)
	a = m.M
	if w != 0 {
		k = w
		goto k
	}
j:
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, l)
	a = m.M
c:
	Fn2582(m, e)
	a = m.M
	z = j
g:
	m.G0 = d + 32
	return z
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	n = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	o = 8
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b+o))) = p
	q = 4
	*(*int32)(unsafe.Add(a, uint32(c+q))) = b
	*(*int32)(unsafe.Add(a, uint32(b+q))) = (b+23)&-8 - n
	r = Fn1692(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+o))) = r
	if r != 0 {
		e = c
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if s == 0 {
		goto a
	}
	i = s
l:
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	Fn2582(m, i)
	a = m.M
	if t != 0 {
		i = t
		goto l
	}
	goto a
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G | H
	I = Fn5524(m, g, l1, d+12)
	a = m.M
	j = I
	goto b
}
func Fn5571(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, l, n, d, o, e, c, p, f, g, h, q, r, s int32
	var i int32
	_ = r
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l+8)))
	d = *(*int32)(unsafe.Add(a, uint32(n+3840)))
	if d != 0 {
		e = b + 12
		c = Fn3310(m, l0)
		a = m.M
		if c != 0 {
			p = Fn1954(m, d, c, e)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				if g != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
			h = p
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			h = -1
		}
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			q = *(*int32)(unsafe.Add(a, _consts[96]))
			r = Fn4454(m, q, 16832533, b)
			a = m.M
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = s
	} else {
		o = *(*int32)(unsafe.Add(a, _consts[96]))
		Fn4467(m, o, 16899179)
		a = m.M
		i = j
	}
	m.G0 = b + 16
	return i
}
func Fn5608(m *base.Module) int32 {
	a := m.M
	var c, d, n, o, p, k, e, q, r, G, h, s, t, u, v, w int32
	var f, b, H, I, x, i, y, z, l, J, K, L, N, O, j, A int32
	var B, C, D, E, F, g int32
	c = 0
	d = Fn1692(m, c)
	a = m.M
	if d == c {
		f = c
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[117]))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == 0 {
		goto c
	}
	p = o
	k = n + 8
j:
	e = Fn3310(m, p)
	a = m.M
	if e != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		f = c
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		goto d
	}
	f = c
a:
	b = f
l:
	if b == 0 {
		g = c
		goto b
	}
	if b == 0 {
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&2 != 0 {
		goto n
	}
m:
	Fn4503(m, 16937432, 3235)
	a = m.M
	l = -1
e:
	if l != 0 {
		goto o
	}
	if b == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&2 != 0 {
		goto q
	}
p:
	Fn4503(m, 16937432, 3284)
	a = m.M
	j = 0
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		g = j
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		F = j
		goto f
	}
	g = j
b:
	return g
c:
	f = d
	goto a
s:
	if 1073741823 < h {
		goto g
	}
	v = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto g
	}
	Fn2323(m, e)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if w != 0 {
		p = w
		k = k + 8
		goto j
	}
	goto c
d:
	Fn2323(m, d)
	a = m.M
	b = 0
	goto l
k:
	G = Fn1701(m, d, e)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < G {
		goto s
	}
	if 1073741823 < h {
		goto h
	}
	s = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = c
		goto a
	}
	goto d
f:
	Fn2323(m, b)
	a = m.M
	g = F
	goto b
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		g = c
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = 0
	if D != 0 {
		g = E
		goto b
	}
	F = E
	goto f
n:
	x = 0
	i = Fn1720(m, b, x, x)
	a = m.M
	if i == 0 {
		l = -1
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto i
	}
	Fn2323(m, i)
	a = m.M
i:
	l = 0
	goto e
q:
	L = *(*int32)(unsafe.Add(a, uint32(b+12)))
	N = *(*int32)(unsafe.Add(a, uint32(b+8)))
	O = Fn2802(m, L, N)
	a = m.M
	j = O
	goto r
}
func Fn5650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, d, j, e, k, l, n, o, f int32
	var p, g, c float64
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 19603868 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = p
d:
	if base.F64_le(c, float64(0)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_trunc_sat_f64_u(base.F64_mul(c, float64(1e+06)))
	return 19619644
b:
	return f
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, o, 16884257)
	a = m.M
	f = n
	goto b
c:
	g = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(g, float64(-1)) != 0 {
		c = g
		goto d
	}
	b = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	d = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if d == b {
		e = b
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = j
e:
	if e != 0 {
		f = b
		goto b
	}
	goto a
	goto a
}
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, k, u, l, h, v, c, w, n, x, y, z, A, B, i, e int32
	var C, o, D, E, F, G, H, j, p, d, q, b, f, g, r, s int32
	_, _ = B, H
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(t+128)))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(u+132)))
	h = 19949004
	v = m.G0
	c = v - 32
	m.G0 = c
	w = Fn2836(m, h)
	a = m.M
	n = Fn1956(m, w, 19716948)
	a = m.M
	if n != 0 {
		i = 0
		e = Fn1792(m, n)
		a = m.M
		if e < i {
			b = i
		} else {
			C = Fn2836(m, h)
			a = m.M
			o = Fn1956(m, C, 19716980)
			a = m.M
			if o != 0 {
				j = 0
				p = Fn1792(m, o)
				a = m.M
				if p < j {
					b = j
				} else {
					d = Fn4590(m, h, e)
					a = m.M
					if d == 0 {
						b = j
					} else {
						*(*int32)(unsafe.Add(a, uint32(d+8))) = p
						*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
						if e == 0 {
						} else {
							q = e << 2
							if q == 0 {
							} else {
								base.MemoryFill(m, d+16, int32(0), q)
							}
						}
						b = d
					}
				}
			} else {
				D = Fn4469(m)
				a = m.M
				if D != 0 {
					b = i
				} else {
					E = *(*int32)(unsafe.Add(a, _consts[118]))
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19716980
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
					F = 0
					G = *(*int32)(unsafe.Add(a, _consts[6]))
					H = Fn4454(m, G, 16834592, c+16)
					a = m.M
					b = F
				}
			}
		}
	} else {
		x = Fn4469(m)
		a = m.M
		if x != 0 {
			b = 0
		} else {
			y = *(*int32)(unsafe.Add(a, _consts[118]))
			*(*int32)(unsafe.Add(a, uint32(c))) = 19716948
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[6]))
			B = Fn4454(m, A, 16834592, c)
			a = m.M
			b = z
		}
	}
	m.G0 = c + 32
	if b == 0 {
	} else {
		if l != 0 {
			f = l
		} else {
			f = 19619644
		}
		if k != 0 {
			g = k
		} else {
			g = 19619644
		}
		r = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+16))) = g
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < s {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = s + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+20))) = f
	}
	return b
}
func Fn5698(m *base.Module) int32 {
	a := m.M
	var h, b, i, j, k, e, l, f, c, n, d, o, p, g int32
	_, _ = l, p
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[119])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(k)
		}
		e = 19666336
		*(*int32)(unsafe.Add(a, _consts[121])) = 0
		l = Fn9332(m, e, 19551288)
		a = m.M
		f = 28
		c = *(*int32)(unsafe.Add(a, _consts[122]))
		if c < 0 {
			d = f
		} else {
			if c&2147483646 == 2 {
				d = f
			} else {
				n = *(*int32)(unsafe.Add(a, _consts[121]))
				*(*int32)(unsafe.Add(a, _consts[121])) = n&-2147483648 | c
				d = 0
			}
		}
		if d != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[123])) = e
		}
	}
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	if o == 19951440 {
	} else {
		p = Fn9334(m, 19951440)
		a = m.M
	}
	g = 19951440
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	m.G0 = b + 16
	return g
}
func Fn5725(m *base.Module, l0 int32) {
	a := m.M
	var g, d, h, e, y, i, j, z, A, B, k, C, D, b, l, n int32
	var c, o, p, E, q, r, f, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = *(*int32)(unsafe.Add(a, uint32(E+84)))
	r = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	if f == 0 {
	} else {
		s = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
		t = F & s
		*(*int32)(unsafe.Add(a, uint32(t))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(r))) = G
		u = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
		I = *(*int32)(unsafe.Add(a, _consts[9]))
		v = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	w = K + 3752
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	}
	Fn2592(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
	a = m.M
	return
}
func Fn5727(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, o, c, j, k, p, d, f, g, e, q, b, h, l, n, r int32
	var s, t int32
	i = 0
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	j = 8
	if l2 < j {
		goto c
	}
	k = j
d:
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	d = l1
	f = c + 15
	g = i
a:
	e = f + -1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+d&15))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	b = g + 1
	h = int32(uint32(d) >> 4)
	if h != 0 {
		d = h
		f = e
		g = b
		goto a
	}
	if b < k {
		d = h
		f = e
		g = b
		goto a
	}
	l = 2147483647
	if uint32(b) < uint32(l) {
		goto e
	}
	n = l
b:
	r = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = r
	s = Fn9189(m, l0, e, n)
	a = m.M
	if -1 < s {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[23]))
	if t == 27 {
		goto b
	}
f:
	m.G0 = c + 16
	return
c:
	k = l2
	goto d
e:
	n = b
	goto b
}
func Fn5755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, d, l, f, n, o, g, b, c, h, p, q, i, r, s, j int32
	var k int32
	e = 4
	d = int32(*(*uint16)(unsafe.Add(a, uint32(l0+e))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1+e))))
	if d != l {
		goto a
	}
	f = 6
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l1+f))))
	if n != o {
		goto a
	}
	if d != 0 {
		goto b
	}
	return 1
a:
	return 0
b:
	g = 12
	b = l0 + g
	c = l1 + g
	h = d
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if p != q {
		goto a
	}
	i = -4
	r = *(*int32)(unsafe.Add(a, uint32(b+i)))
	s = *(*int32)(unsafe.Add(a, uint32(c+i)))
	if r != s {
		goto a
	}
	j = 8
	k = h + -1
	if k != 0 {
		b = b + j
		c = c + j
		h = k
		goto c
	}
	return 1
}
func Fn5764(m *base.Module) int32 {
	a := m.M
	var k, e, f, l, n, d, o, g, p, h, i, c, b, q, j int32
	_, _, _, _, _ = k, l, n, o, q
	k = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(f)
	if e == 0 {
		goto e
	}
	l = Fn5057(m, 19670912, -1, 0)
	a = m.M
e:
	n = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	o = base.B2i32(d == 1)
	if d == 1 {
		goto f
	}
	g = d
g:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(g)
	p = *(*int32)(unsafe.Add(a, _consts[127]))
	if d == 1 {
		goto a
	}
	h = 19670912
	i = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if i&1 == 0 {
		goto b
	}
	c = i
h:
	if c&2 == 0 {
		goto i
	}
	Fn5157(m, h, 1905, h)
	a = m.M
a:
	return p
c:
	f = e
	goto d
f:
	g = 0
	goto g
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto b
i:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	q = base.B2i32(b == c&255)
	if b == c&255 {
		goto k
	}
	j = b
l:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto h
	}
	goto j
k:
	j = 0
	goto l
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	var i int64
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn4726(m, 1777, 1778, e, 2019, b+8)
	a = m.M
	if c == e {
		d = -1
		goto a
	}
	g = Fn4725(m, l2, 2030, c)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4723(m, l3, l1, c)
	a = m.M
	if -1 < h {
		d = 0
		goto a
	}
b:
	Fn4730(m, c)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
}
func Fn5787(m *base.Module) {
	a := m.M
	var k, e, f, l, n, o, p, d, q, g, h, i, c, b, r, j int32
	_, _, _, _, _ = k, l, p, q, r
	k = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(f)
	if e == 0 {
		goto e
	}
	l = Fn5057(m, 19670912, -1, 0)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	*(*int32)(unsafe.Add(a, _consts[130])) = o
f:
	p = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	q = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	g = d
h:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(g)
	if d == 1 {
		goto a
	}
	h = 19670912
	i = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	if i&1 == 0 {
		goto b
	}
	c = i
i:
	if c&2 == 0 {
		goto j
	}
	Fn5157(m, h, 1905, h)
	a = m.M
a:
	return
c:
	f = e
	goto d
g:
	g = 0
	goto h
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[126])))
	r = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	j = b
m:
	*(*uint8)(unsafe.Add(a, _consts[126])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	j = 0
	goto m
}
func Fn5791(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, b, c, h, o, p, i, j, k, e, f, l, n, q, r int32
	var s int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g != 0 {
		goto b
	}
	l = l1
	n = 0
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[131]))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[131]))))
	return q - s
b:
	d = l0 + 1
	b = l1
	c = g
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		e = b
		f = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c&255)+uint32(_consts[131]))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[131]))))
	if o != p {
		e = b
		f = c
		goto a
	}
	i = 1
	j = b + i
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		d = d + i
		b = j
		c = k
		goto d
	}
	e = j
	f = 0
a:
	l = e
	n = f & 255
	goto c
}
func Fn5852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var g, c, n, a, d, o, h, j, p, i, k, e, l, f int32
	g = -1
	c = 0
c:
	n = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	if n != 0 {
		c = c + 4
		goto c
	}
	a = (c + 0) >> 2
	d = 0
d:
	o = *(*int32)(unsafe.Add(b, uint32(l1+d)))
	if o != 0 {
		d = d + 4
		goto d
	}
	h = l2 + -1
	if 4096 < uint32(h) {
		f = g
		goto a
	}
	if uint32(h) <= uint32(a) {
		f = g
		goto a
	}
	if uint32(h-a) <= uint32((d+0)>>2) {
		f = g
		goto a
	}
	switch a {
	case 0:
		k = l0
		goto e
	case 1:
		i = a
		goto b
	default:
	}
	j = l0 + a<<2
	p = *(*int32)(unsafe.Add(b, uint32(j+-4)))
	if p == 47 {
		i = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(j))) = 47
	i = a + 1
b:
	k = l0 + i<<2
e:
	e = 0
f:
	l = *(*int32)(unsafe.Add(b, uint32(l1+e)))
	*(*int32)(unsafe.Add(b, uint32(k+e))) = l
	if l != 0 {
		e = e + 4
		goto f
	}
	f = 0
a:
	return f
}
func Fn5952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, i, d, n, o, p, j, z, q, b, r, s, A, B, C, D int32
	var E, F, G, H, I, J, k, t, K, u, v, e, w, f, L, g int32
	var N, x, O, P, Q, R, c, S, T, l int32
	var h, U int64
	_, _, _, _, _, _, _ = E, I, J, K, L, N, R
	y = m.G0
	i = y - 16
	m.G0 = i
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		p = l1
		goto f
	}
b:
	d = 0
	n = 1
	o = Fn4625(m, l1, l2, d, l3, 19855132, n, n, d, d, i+12)
	a = m.M
	if o == d {
		l = d
		goto c
	}
	p = o
f:
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	z = m.G0
	q = 48
	b = z - q
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(j+4)))
	s = *(*int32)(unsafe.Add(a, uint32(r+q)))
	if s == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if A != 0 {
		goto h
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(r+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	E = Fn4454(m, D, 16831349, b)
	a = m.M
	c = C
a:
	m.G0 = b + 48
	if c != 0 {
		goto i
	}
	l = 0
c:
	m.G0 = i + 16
	return l
i:
	S = *(*int32)(unsafe.Add(a, uint32(c+3664)))
	T = Fn1784(m, S)
	a = m.M
	l = T
	goto c
h:
	h = Fn1813(m, j)
	a = m.M
	if h != -1 {
		goto j
	}
	F = Fn4469(m)
	a = m.M
	if F == 0 {
		goto d
	}
	c = 0
	goto a
k:
	J = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	if k != 0 {
		goto l
	}
	t = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(t)
	if k == 0 {
		goto n
	}
	K = Fn5057(m, 19666088, -1, 0)
	a = m.M
n:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	if v == u {
		f = u
		goto e
	}
	e = v
o:
	U = *(*int64)(unsafe.Add(a, uint32(e+3648)))
	if h != U {
		goto p
	}
	f = e
e:
	L = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	N = base.B2i32(g == 1)
	if g == 1 {
		goto q
	}
	x = g
r:
	*(*uint8)(unsafe.Add(a, _consts[93])) = uint8(x)
	if g == 1 {
		goto s
	}
	Fn5083(m, 19666088)
	a = m.M
s:
	if f != 0 {
		c = f
		goto a
	}
	O = Fn4469(m)
	a = m.M
	if O == 0 {
		goto t
	}
	c = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[12]))
	I = Fn4454(m, H, 16959368, b+16)
	a = m.M
	c = G
	goto a
j:
	if -1 < h {
		goto k
	}
	goto d
l:
	t = k
	goto m
u:
	f = 0
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(e+3644)))
	if w != 0 {
		e = w
		goto o
	}
	goto u
q:
	x = 0
	goto r
t:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[95]))
	R = Fn4454(m, Q, 16922122, b+32)
	a = m.M
	c = P
	goto a
}
func Fn5961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, f, c, i, j, k, x, g, l, y, b, n, o, z, p, q int32
	var A, B, C, r, D, d, s, E, t, e, u, v, h int32
	w = m.G0
	f = w - 16
	m.G0 = f
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		k = l1
		goto e
	}
c:
	c = 0
	i = 1
	j = Fn4625(m, l1, l2, c, l3, 19855784, i, i, c, c, f+12)
	a = m.M
	if j == c {
		h = c
		goto d
	}
	k = j
e:
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	y = m.G0
	b = y - 32
	m.G0 = b
	n = -1
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	z = *(*int32)(unsafe.Add(a, uint32(o+3720)))
	p = z + 952
	if p == x {
		d = n
		goto a
	}
	q = o + 5524
	if q == 0 {
		d = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Fn4357(m, b+16, b+24, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B|C == 0 {
		goto f
	}
	d = 0
a:
	m.G0 = b + 32
	if d != 0 {
		goto g
	}
	h = 19571608
d:
	m.G0 = f + 16
	return h
g:
	s = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	t = E + 88
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if e == s {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	h = 19571624
	goto d
f:
	r = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if r == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if D != 0 {
		goto i
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	Fn4373(m, g, 0, b, 16939174, b)
	a = m.M
i:
	d = -1
	goto a
}
func Fn6000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	b = 0
a:
	return b
}
func Fn6012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, b, g, j, c, k, h, l, n, o, e int32
	f = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	g = -1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn4600(m, l2, f, f, 16846512, c+12, 1)
	a = m.M
	m.G0 = c + d
	if k == 0 {
		e = g
		goto a
	}
	if l1 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < l {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, n, 16906078)
	a = m.M
	e = g
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	*(*uint8)(unsafe.Add(a, uint32(h+l1))) = uint8(o)
	goto b
}
func Fn6061(m *base.Module, l0 int32) {
	a := m.M
	var b, e, c, f, d, n, g, h, o, p, q, i, r, s, t, j int32
	var u, k, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
	} else {
		f = -4
		d = l0 + f
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		g = n & f
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		h = c + 4
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = o&3 | g
		p = 0
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		q = *(*int32)(unsafe.Add(a, _consts[9]))
		i = q + 3824
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r + -1
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = s & 1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if t == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == 0 {
	} else {
		Fn2582(m, j)
		a = m.M
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		if l != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, b, d, e, f int32
	c = 0
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < g {
		goto d
	}
	return 0
a:
	return d
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == 0 {
		return -1
	}
	d = Fn2344(m, b, l1, 2)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	if d == 0 {
		c = c + 1
		goto c
	}
	goto a
	goto a
}
func Fn6084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var C, h, c, k, l, n, b, D, d, E, o, p, F, G, H, I int32
	var q, J, r, s, K, L, t, u, N, O, v, i, e, w, P, Q int32
	var R, x, S, j, T, U, y, z, V, W, X, Y, f, g, A, B int32
	_, _ = I, R
	C = m.G0
	h = C - 16
	m.G0 = h
	if l2 == 0 {
		goto c
	}
	if l3 != 1 {
		goto c
	}
	if l4 == 0 {
		n = l2
		goto e
	}
c:
	c = 0
	k = 1
	l = Fn4625(m, l2, l3, c, l4, 19857996, k, k, c, c, h+12)
	a = m.M
	if l == c {
		B = c
		goto f
	}
	n = l
e:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	D = m.G0
	d = D - 16
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if E&2 != 0 {
		goto g
	}
	p = 16893528
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4454(m, H, p, d)
	a = m.M
	q = G
i:
	m.G0 = d + 16
	J = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = *(*int32)(unsafe.Add(a, uint32(J)))
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s == r {
		goto d
	}
	K = Fn2866(m, s, r)
	a = m.M
	if K != 0 {
		goto d
	}
	L = Fn6056(m, l0, b)
	a = m.M
	g = L
a:
	if g == -1 {
		goto j
	}
	A = 19619644
k:
	B = A
f:
	m.G0 = h + 16
	return B
g:
	o = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if o != 0 {
		q = o
		goto i
	}
	p = 16899772
	goto h
d:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	N = *(*int32)(unsafe.Add(a, uint32(b+t)))
	if u != N {
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, O, 16921486)
		a = m.M
		g = -1
		goto a
	}
	v = 8
	i = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	e = *(*int32)(unsafe.Add(a, uint32(b+v)))
	if e^2147483647 < i {
		goto l
	}
	w = e + i
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Q = base.I32_div_s(int32(2147483647), P)
	if w <= Q {
		goto m
	}
l:
	R = Fn4493(m)
	a = m.M
	g = -1
	goto a
m:
	x = -1
	S = Fn6058(m, l0, w)
	a = m.M
	if S == x {
		f = x
		goto b
	}
	j = 0
	if e < 1 {
		f = j
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b+20)))
	U = *(*int32)(unsafe.Add(a, uint32(T+4)))
	y = U * e
	if y == 0 {
		f = j
		goto b
	}
	z = 12
	V = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = *(*int32)(unsafe.Add(a, uint32(W+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+z)))
	base.MemoryCopy(m, V+X*i, Y, y)
	f = j
b:
	g = f
	goto a
j:
	A = 0
	goto k
}
func Fn6103(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, c, h, i, j, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != 0 {
		d = 8
		e = l0 + d
		c = *(*int32)(unsafe.Add(a, uint32(e)))
		h = *(*int32)(unsafe.Add(a, uint32(b+d)))
		if h <= c {
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
		i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, b, c)
		a = m.M
		return j
	}
	return 0
}
func Fn6214(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, n, o, p, g, h, b, f, q, r, s, t, j, c, u, v int32
	var w, x, k, d, y, z, A, B, l, e int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19619052 {
		goto b
	}
	n = Fn2866(m, i, 19619052)
	a = m.M
	if n != 0 {
		goto b
	}
	o = Fn4492(m)
	a = m.M
	g = 0
f:
	h = 0
	b = Fn2882(m, h, 19861220, h, l0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	f = -1
	if b == 0 {
		e = f
		goto a
	}
	q = Fn2836(m, b)
	a = m.M
	if q != 0 {
		goto c
	}
	r = Fn2928(m, b)
	a = m.M
	if 0 <= r {
		goto c
	}
	j = -1
g:
	if j < 0 {
		e = f
		goto a
	}
	c = Fn2774(m, 19861240, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	if c == 0 {
		e = f
		goto a
	}
	u = Fn2836(m, c)
	a = m.M
	if u != 0 {
		goto d
	}
	v = Fn2928(m, c)
	a = m.M
	if 0 <= v {
		goto d
	}
	k = -1
h:
	if k < 0 {
		e = f
		goto a
	}
	d = Fn2774(m, 19861256, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	if d == 0 {
		e = f
		goto a
	}
	y = Fn2836(m, d)
	a = m.M
	if y != 0 {
		goto e
	}
	z = Fn2928(m, d)
	a = m.M
	if 0 <= z {
		goto e
	}
	l = -1
i:
	e = l >> 31
a:
	return e
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = p
	goto f
c:
	s = Fn2857(m, b)
	a = m.M
	t = Fn5134(m, l0, s, b)
	a = m.M
	j = t
	goto g
d:
	w = Fn2857(m, c)
	a = m.M
	x = Fn5134(m, l0, w, c)
	a = m.M
	k = x
	goto h
e:
	A = Fn2857(m, d)
	a = m.M
	B = Fn5134(m, l0, A, d)
	a = m.M
	l = B
	goto i
}
func Fn6228(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, z, b, A, c, e, h, i, B, j, k, l, C, n, o int32
	var D, E, F, d, p, G, q, r, s, H, t, u, I, J, v, w int32
	var K int32
	var L, N, f, O, P, x, Q, R, S, T int64
	if l2 == 3 {
		goto c
	}
	g = 3
	y = Fn4626(m, 16872791, l2, g, g)
	a = m.M
	if y == 0 {
		return 0
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if z != 0 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = Fn6235(m, l0+8, A)
	a = m.M
	if c == 0 {
		goto d
	}
	L = Fn6232(m, l0)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)))
	f = L - N
	O = *(*int64)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if e == 0 {
		goto e
	}
	h = e + 8
	P = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h))) = P + f
e:
	x = f - O
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	i = c + 40
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	j = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j
	if j != 0 {
		goto f
	}
	k = c + 16
	Q = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k))) = Q + f
g:
	n = c + 24
	R = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = R + x
	o = c + 32
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
	if e == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if E&2 == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e+20)))
	d = Fn6235(m, F+44, c)
	a = m.M
	if d == 0 {
		goto a
	}
	p = d + 40
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	q = G + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	if q != 0 {
		goto h
	}
	r = d + 16
	S = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(r))) = S + f
i:
	t = d + 24
	T = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = T + x
	u = d + 32
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
a:
	v = 16
	w = l0 + v
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(b+v))) = K
	*(*int32)(unsafe.Add(a, uint32(w))) = b
b:
	return 19619644
d:
	J = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = J
	goto a
f:
	l = c + 36
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
	goto g
h:
	s = d + 36
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	goto i
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, b, k, d, e int32
	if l2 == 4 {
		goto b
	}
	c = 4
	f = Fn4626(m, 16872828, l2, c, c)
	a = m.M
	if f == 0 {
		return 0
	}
b:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if g&4 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	b = Fn6209(m, h, i, j)
	a = m.M
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn6226(m, l0, k, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	return 19619644
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, D, c, n, o, p, E, F, b, G, h, q, f, H, I, J int32
	var r, K, s, i, t, j, u, L, N, O, v, P, Q, g, R, w int32
	var x, S, y, T, z, A, U, B, V, W, X, C, Y, Z, aa, ab int32
	var k, ac, d, l int32
	_, _ = N, Y
	e = l3
	D = m.G0
	c = D - 16
	m.G0 = c
	n = -1
	if e < 0 {
		l = n
		goto b
	}
	if 255 < uint32(e) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
	o = 2
	p = 67
f:
	*(*uint8)(unsafe.Add(a, uint32(c)+7)) = uint8(p)
	E = Fn6284(m, l0, c+7, o, l2, e, l1)
	a = m.M
	if E < 0 {
		l = n
		goto b
	}
	F = m.G0
	b = F - 48
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if G != 0 {
		d = 0
		goto a
	}
	h = -1
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(q+4)))
	H = Fn6295(m, q, l1, f)
	a = m.M
	if H < 0 {
		d = h
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if I < 4 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if J != 0 {
		goto h
	}
	i = 1
	t = 0
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	u = j + i
	L = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if u <= L {
		g = j
		goto c
	}
	if j < i^1073741823 {
		goto j
	}
	N = Fn4493(m)
	a = m.M
	d = h
a:
	m.G0 = b + 48
	l = d
b:
	m.G0 = c + 16
	return l
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	o = 5
	p = 66
	goto f
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if W != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	X = 112
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(X)
	C = b + 16
	Y = Fn5146(m, C|1, 29, 17035074, b)
	a = m.M
	Z = Fn9540(m, C)
	a = m.M
	k = Z
d:
	ac = Fn6267(m, l0, b+16, k)
	a = m.M
	d = ac >> 31
	goto a
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	K = base.B2i32(r == -1)
	if r == -1 {
		goto l
	}
	s = 1
m:
	i = s
	t = K
	goto i
l:
	s = 10
	goto m
c:
	R = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	w = R + 16
	if t == 0 {
		A = g
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+56))) = g
	x = w + g
	S = -2
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(S)
	*(*int64)(unsafe.Add(a, uint32(x))) = -72340172838076674
	y = l0 + 36
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	z = T + 9
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	A = z
n:
	U = 148
	*(*uint8)(unsafe.Add(a, uint32(w+A))) = uint8(U)
	B = l0 + 36
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
	d = 0
	goto a
j:
	O = base.I32_div_s(u, int32(2))
	v = O * 3
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = v
	P = Fn817(m, l0+32, v)
	a = m.M
	if P < 0 {
		d = h
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	g = Q
	goto c
k:
	if !(255 < f) {
		*(*uint8)(unsafe.Add(a, uint32(b)+17)) = uint8(f)
		aa = 113
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(aa)
		k = 2
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+17)) = f
	ab = 114
	*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(ab)
	k = 5
	goto d
}
func Fn6310(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, j, f, b, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c <= l1 {
	} else {
		d = c<<2 + -4
		e = c + -1
		for {
			j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			f = j + d
			b = *(*int32)(unsafe.Add(a, uint32(f)))
			if b == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(f))) = 0
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						Fn2323(m, b)
						a = m.M
					}
				}
			}
			i = e + -1
			if l1 <= i {
				d = d + -4
				e = i
				continue
			}
			break
			break
		}
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	}
	return
}
func Fn6318(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, am, h, f, r, an, z, A, B, s, C, D, ao, E, t, ap int32
	var c, i, F, G, aq, H, I, J, K, ar, u, L, v, N, O, b int32
	var as, j, k, at, au, P, g, Q, R, S, T, w, U, av, V, aw int32
	var d, W, X, Y, Z, ax, l, n, ay, az, aa, ab, ac, x, ad, ae int32
	var e, aA, aB, aC, aD, af, ag, ah, ai, y, aj, aE, ak, aF, o, al int32
	var p int32
	q = 0
	am = m.G0
	h = am - 16
	m.G0 = h
	f = Fn1927(m)
	a = m.M
	if f != 0 {
		goto j
	}
	b = 0
a:
	m.G0 = h + 16
	if b == 0 {
		p = q
		goto b
	}
	as = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if k == as {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = au + -1
	Fn2386(m, k)
	a = m.M
	g = k
l:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(4))
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	w = g + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = w
	U = g + -4
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | av&3
	V = Q + 3824
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = w
	d = g
m:
	if d != 0 {
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		p = q
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		p = q
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
b:
	return p
j:
	r = 8
	an = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	z = *(*int32)(unsafe.Add(a, uint32(an+r)))
	A = z + r
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto e
	}
	s = 4
	C = B
	D = 0
o:
	ao = *(*int32)(unsafe.Add(a, uint32(z+12)))
	E = ao + s
	t = *(*int32)(unsafe.Add(a, uint32(E+-4)))
	if t == 0 {
		u = C
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	c = Fn1809(m, t)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	i = Fn5125(m, 16963162, h)
	a = m.M
	if i != 0 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	v = 0
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		b = v
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		b = v
		goto a
	}
	Fn2323(m, f)
	a = m.M
	b = v
	goto a
e:
	b = f
	goto a
f:
	L = D + 1
	if uint32(L) < uint32(u) {
		s = s + 8
		C = u
		D = L
		goto o
	}
	goto e
p:
	aq = Fn1964(m, f, c, i)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto h
	}
	Fn2323(m, i)
	a = m.M
h:
	if aq < 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(A)))
	u = ar
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = b
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = Y + 1
q:
	Z = 19611248
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	if n == ax {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = az + -1
	Fn2386(m, n)
	a = m.M
	e = n
s:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d
	*(*int32)(unsafe.Add(a, uint32(e+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aA = *(*int32)(unsafe.Add(a, _consts[132]))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+85))))
	if aB&64 != 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+85))))
	if aD&64 == 0 {
		o = e
		goto d
	}
t:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+3836)))
	ah = ag + 4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(ai))) = y
	aj = e + -4
	aE = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ai | aE&3
	ak = af + 3824
	aF = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aF + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = ag
	*(*int32)(unsafe.Add(a, uint32(ah))) = y
	al = e
u:
	p = al
	goto b
v:
	d = 0
	goto m
k:
	P = Fn4590(m, 19637168, 1)
	a = m.M
	if P != 0 {
		g = P
		goto l
	}
	goto v
d:
	al = o
	goto u
r:
	aa = Fn4590(m, 19637168, 2)
	a = m.M
	if aa != 0 {
		e = aa
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = ac
	if ac != 0 {
		goto i
	}
	Fn2323(m, Z)
	a = m.M
i:
	x = 0
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		o = x
		goto d
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		o = x
		goto d
	}
	Fn2323(m, d)
	a = m.M
	o = x
	goto d
}
func Fn6325(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, w, x, ad, y, p, q, r, ae, z, g, af, A, B, ag int32
	var s, C, ah, D, E, b, ai, h, i, aj, ak, F, f, G, H, I int32
	var J, t, K, al, L, am, c, N, O, P, Q, an, j, k, ao, ap int32
	var R, S, T, u, U, V, d, aq, ar, as, at, W, X, Y, Z, v int32
	var aa, au, ab, av, l, ac, n int32
	o = 0
	e = Fn1927(m)
	a = m.M
	if e != 0 {
		goto h
	}
	b = 0
c:
	if b == 0 {
		n = o
		goto a
	}
	ai = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	if i == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48]))) = ak + -1
	Fn2386(m, i)
	a = m.M
	f = i
j:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(4))
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	t = f + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = t
	K = f + -4
	al = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | al&3
	L = G + 3824
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = t
	c = f
k:
	if c != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		n = o
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		n = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return n
h:
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	ad = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if ad == 0 {
		b = e
		goto c
	}
	y = 0
	p = y
	q = x
	r = y
m:
	ae = *(*int32)(unsafe.Add(a, uint32(q+12)))
	z = *(*int32)(unsafe.Add(a, uint32(ae+p)))
	if z == 0 {
		s = q
		goto n
	}
	g = Fn1812(m, r)
	a = m.M
	if g == 0 {
		goto d
	}
	af = Fn1964(m, e, g, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto e
	}
	Fn2323(m, g)
	a = m.M
e:
	if af < 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	s = ag
n:
	C = r + 1
	ah = *(*int32)(unsafe.Add(a, uint32(s+16)))
	if uint32(C) < uint32(ah) {
		p = p + 4
		q = s
		r = C
		goto m
	}
	b = e
	goto c
d:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	Fn2323(m, e)
	a = m.M
f:
	b = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b
	P = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = P + 1
o:
	Q = 19611248
	an = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if k == an {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = ap + -1
	Fn2386(m, k)
	a = m.M
	d = k
q:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	aq = *(*int32)(unsafe.Add(a, _consts[132]))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+85))))
	if ar&64 != 0 {
		goto r
	}
	as = *(*int32)(unsafe.Add(a, uint32(c+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+85))))
	if at&64 == 0 {
		l = d
		goto b
	}
r:
	W = *(*int32)(unsafe.Add(a, _consts[9]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = d + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = v
	aa = d + -4
	au = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | au&3
	ab = W + 3824
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = v
	ac = d
s:
	n = ac
	goto a
t:
	c = 0
	goto k
i:
	F = Fn4590(m, 19637168, 1)
	a = m.M
	if F != 0 {
		f = F
		goto j
	}
	goto t
b:
	ac = l
	goto s
p:
	R = Fn4590(m, 19637168, 2)
	a = m.M
	if R != 0 {
		d = R
		goto q
	}
	S = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = T
	if T != 0 {
		goto g
	}
	Fn2323(m, Q)
	a = m.M
g:
	u = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		l = u
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		l = u
		goto b
	}
	Fn2323(m, c)
	a = m.M
	l = u
	goto b
}
func Fn6339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, o, p, A, i, q, r, j, k, B, s, C, t, b, D, f int32
	var g, E, F, d, G, u, h, v, c, H, w, l, n, x, e, y int32
	_, _ = G, H
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(z+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p == 0 {
		i = o
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = o + A<<3 + 16
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if q == 0 {
		j = i
		goto c
	}
	r = Fn5587(m, q)
	a = m.M
	if r == -1 {
		goto d
	}
	j = r + i
c:
	if j != -1 {
		b = j
		goto e
	}
d:
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if s == k {
		t = k
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = C
f:
	if t != 0 {
		y = k
		goto g
	}
	b = -1
e:
	if 1024 < uint32(b) {
		goto h
	}
	e = b<<4 + 19674560
a:
	y = e
g:
	return y
h:
	if 1073741823 < uint32(b) {
		goto i
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = F + -1
	Fn2386(m, g)
	a = m.M
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	v = 8
	*(*int32)(unsafe.Add(a, uint32(h+v))) = v
	e = h
	goto a
i:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	H = Fn4493(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2589(m, 16)
	a = m.M
	if d == 0 {
		G = Fn4493(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	u = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = u + 1
m:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = w + 1
n:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 16
	l = b
	n = c + 12
o:
	*(*int32)(unsafe.Add(a, uint32(n))) = l & 1073741823
	x = int32(uint32(l) >> 30)
	if x != 0 {
		l = x
		n = n + 4
		goto o
	}
	e = c
	goto a
}
func Fn6356(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6357(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn6375(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, k, h, c, i, j int32
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k + 4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6376(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, f, g, k, h, c, i, j int32
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	h = k + 4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn6383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, r, s, l, t, D, u, E, b, h, f, F, i, j int32
	var G, H, g, I, v, k, w, d, J, x, n, o, y, e, z, K int32
	var A, B, C int32
	_, _ = I, J
	c = Fn4590(m, 19637168, 625)
	a = m.M
	if c != 0 {
		goto d
	}
	b = 0
e:
	if b == 0 {
		goto a
	}
	h = 16
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0+h+-4)))
	if 1024 < uint32(f) {
		goto g
	}
	e = f<<4 + 19674560
b:
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+h))) = e
	z = h + 4
	if z != 2512 {
		h = z
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	A = Fn1784(m, K)
	a = m.M
	if A == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+2512))) = A
	return b
a:
	return 0
h:
	base.MemoryFill(m, c+16, int32(0), int32(2500))
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	t = c + -4
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | D&3
	u = p + 3824
	E = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	b = c
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	goto h
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
g:
	if 1073741823 < uint32(f) {
		goto i
	}
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = H + -1
	Fn2386(m, j)
	a = m.M
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = f
	w = 8
	*(*int32)(unsafe.Add(a, uint32(k+w))) = w
	e = k
	goto b
i:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto l
	}
	J = Fn4493(m)
	a = m.M
	e = 0
	goto b
j:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		I = Fn4493(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	v = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = v + 1
m:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = x + 1
n:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	n = f
	o = d + 12
o:
	*(*int32)(unsafe.Add(a, uint32(o))) = n & 1073741823
	y = int32(uint32(n) >> 30)
	if y != 0 {
		n = y
		o = o + 4
		goto o
	}
	e = d
	goto b
}
func Fn6445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, n, B, c, o, p, C, q, D, r, E, s, F, t, h int32
	var G, H, I, u, J, v, i, K, L, N, w, O, j int32
	var P, Q int64
	var R, S, T, x, U, d, e float64
	var f, y, k, g, z, l float32
	A = m.G0
	b = A - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if n == 19579228 {
		goto h
	}
	B = Fn2866(m, n, 19579228)
	a = m.M
	if B == 0 {
		goto i
	}
h:
	P = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(x, float64(-1)) != 0 {
		d = x
		goto j
	}
	q = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if r == q {
		s = q
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = E
k:
	if s != 0 {
		goto l
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	d = U
j:
	f = base.F32_demote_f64(d)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F32_ne(base.F32_abs(f), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, F, 16800417)
	a = m.M
	u = -1
m:
	if u != 0 {
		j = -1
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+8))
	g = base.F32_demote_f64(e)
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	if base.F32_ne(base.F32_abs(g), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, J, 16800417)
	a = m.M
	w = -1
n:
	j = w
c:
	m.G0 = b + 16
	return j
i:
	c = Fn1056(m, l2)
	a = m.M
	if c == 0 {
		goto o
	}
	R = *(*float64)(unsafe.Add(a, uint32(c+16)))
	S = *(*float64)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(b))) = S
	goto a
o:
	C = Fn4469(m)
	a = m.M
	if C != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	T = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, O, 16781718)
	a = m.M
	j = -1
	goto c
b:
	if base.F64_eq(d, d) != 0 {
		k = f
		goto f
	}
	if base.I64_reinterpret_f64(d)&2251799813685248 != 0 {
		k = f
		goto f
	}
	t = base.I32_reinterpret_f32(f)
	if t&4194303 != 0 {
		goto p
	}
	y = f
q:
	k = y
f:
	h = base.I32_reinterpret_f32(k)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(h)
	G = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(G)
	H = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(H)
	I = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(I)
	u = 0
	goto m
p:
	y = base.F32_reinterpret_i32(t & -4194305)
	goto q
d:
	if base.F64_eq(e, e) != 0 {
		l = g
		goto g
	}
	if base.I64_reinterpret_f64(e)&2251799813685248 != 0 {
		l = g
		goto g
	}
	v = base.I32_reinterpret_f32(g)
	if v&4194303 != 0 {
		goto r
	}
	z = g
s:
	l = z
g:
	i = base.I32_reinterpret_f32(l)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(i)
	K = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(K)
	L = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(L)
	N = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(N)
	w = 0
	goto n
r:
	z = base.F32_reinterpret_i32(v & -4194305)
	goto s
}
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, e, g, h, r, i, s, j, t, k, u, l int32
	var v, w, c, x, y, z, A, B, C, D, d, E, F, G, H, I int64
	var J, K int64
	var L, N, O, n, P, o, Q float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 19579228 {
		goto c
	}
	q = Fn2866(m, f, 19579228)
	a = m.M
	if q == 0 {
		goto d
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
a:
	n = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(n, float64(-1)) != 0 {
		o = n
		goto e
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if j == i {
		k = i
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = t
f:
	if k != 0 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	o = P
e:
	c = base.I64_reinterpret_f64(o)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(c)
	x = int64(uint64(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(x)
	y = int64(uint64(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(y)
	z = int64(uint64(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(z)
	A = int64(uint64(c) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(A)
	B = int64(uint64(c) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(B)
	C = int64(uint64(c) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(C)
	D = int64(uint64(c) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(D)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	d = base.I64_reinterpret_f64(Q)
	*(*uint8)(unsafe.Add(a, uint32(l1+8))) = uint8(d)
	E = int64(uint64(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+9))) = uint8(E)
	F = int64(uint64(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+10))) = uint8(F)
	G = int64(uint64(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+11))) = uint8(G)
	H = int64(uint64(d) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+12))) = uint8(H)
	I = int64(uint64(d) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+13))) = uint8(I)
	J = int64(uint64(d) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(J)
	K = int64(uint64(d) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+15))) = uint8(K)
	l = 0
h:
	m.G0 = b + 16
	return l
d:
	e = Fn1056(m, l2)
	a = m.M
	if e == 0 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(e+16)))
	N = *(*float64)(unsafe.Add(a, uint32(e+8)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(b))) = N
	goto a
i:
	r = Fn4469(m)
	a = m.M
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	O = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = O
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, u, 16781718)
	a = m.M
	l = -1
	goto h
}
func Fn6464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, n, C, c, o, p, D, q, E, r, F, s, G, t, h int32
	var H, I, J, u, K, v, i, L, N, O, w, P, j, x int32
	var Q, R int64
	var S, T, U, y, V, d, e float64
	var f, z, k, g, A, l float32
	B = m.G0
	b = B - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if n == 19579228 {
		goto h
	}
	C = Fn2866(m, n, 19579228)
	a = m.M
	if C == 0 {
		goto i
	}
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
a:
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(y, float64(-1)) != 0 {
		d = y
		goto j
	}
	q = 0
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if r == q {
		s = q
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = F
k:
	if s != 0 {
		goto l
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	d = V
j:
	f = base.F32_demote_f64(d)
	if base.F64_eq(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F32_ne(base.F32_abs(f), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, G, 16800417)
	a = m.M
	u = -1
m:
	if u != 0 {
		j = -1
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+8))
	g = base.F32_demote_f64(e)
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto d
	}
	if base.F32_ne(base.F32_abs(g), math.Float32frombits(uint32(0x7f800000))) != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, K, 16800417)
	a = m.M
	w = -1
n:
	j = w
c:
	m.G0 = b + 16
	return j
i:
	c = Fn1056(m, l2)
	a = m.M
	if c == 0 {
		goto o
	}
	S = *(*float64)(unsafe.Add(a, uint32(c+16)))
	T = *(*float64)(unsafe.Add(a, uint32(c+8)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto a
o:
	D = Fn4469(m)
	a = m.M
	if D != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	U = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = U
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, P, 16781718)
	a = m.M
	j = -1
	goto c
b:
	if base.F64_eq(d, d) != 0 {
		k = f
		goto f
	}
	if base.I64_reinterpret_f64(d)&2251799813685248 != 0 {
		k = f
		goto f
	}
	t = base.I32_reinterpret_f32(f)
	if t&4194303 != 0 {
		goto p
	}
	z = f
q:
	k = z
f:
	h = base.I32_reinterpret_f32(k)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(h)
	H = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(H)
	I = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(I)
	x = 0
	J = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+x))) = uint8(J)
	u = x
	goto m
p:
	z = base.F32_reinterpret_i32(t & -4194305)
	goto q
d:
	if base.F64_eq(e, e) != 0 {
		l = g
		goto g
	}
	if base.I64_reinterpret_f64(e)&2251799813685248 != 0 {
		l = g
		goto g
	}
	v = base.I32_reinterpret_f32(g)
	if v&4194303 != 0 {
		goto r
	}
	A = g
s:
	l = A
g:
	i = base.I32_reinterpret_f32(l)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(i)
	L = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(L)
	N = int32(uint32(i) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(N)
	O = int32(uint32(i) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(O)
	w = 0
	goto n
r:
	A = base.F32_reinterpret_i32(v & -4194305)
	goto s
}
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, e, g, h, r, i, s, j, t, k, u, l int32
	var v, w, c, x, y, z, A, B, C, D, d, E, F, G, H, I int64
	var J, K int64
	var L, N, O, n, P, o, Q float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 19579228 {
		goto c
	}
	q = Fn2866(m, f, 19579228)
	a = m.M
	if q == 0 {
		goto d
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
a:
	n = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(n, float64(-1)) != 0 {
		o = n
		goto e
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if j == i {
		k = i
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = t
f:
	if k != 0 {
		goto g
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	o = P
e:
	c = base.I64_reinterpret_f64(o)
	*(*uint8)(unsafe.Add(a, uint32(l1+7))) = uint8(c)
	x = int64(uint64(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+6))) = uint8(x)
	y = int64(uint64(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+5))) = uint8(y)
	z = int64(uint64(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+4))) = uint8(z)
	A = int64(uint64(c) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+3))) = uint8(A)
	B = int64(uint64(c) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+2))) = uint8(B)
	C = int64(uint64(c) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+1))) = uint8(C)
	D = int64(uint64(c) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+0))) = uint8(D)
	Q = *(*float64)(unsafe.Add(a, uint32(b)+8))
	d = base.I64_reinterpret_f64(Q)
	*(*uint8)(unsafe.Add(a, uint32(l1+15))) = uint8(d)
	E = int64(uint64(d) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(l1+14))) = uint8(E)
	F = int64(uint64(d) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(l1+13))) = uint8(F)
	G = int64(uint64(d) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(l1+12))) = uint8(G)
	H = int64(uint64(d) >> 32)
	*(*uint8)(unsafe.Add(a, uint32(l1+11))) = uint8(H)
	I = int64(uint64(d) >> 40)
	*(*uint8)(unsafe.Add(a, uint32(l1+10))) = uint8(I)
	J = int64(uint64(d) >> 48)
	*(*uint8)(unsafe.Add(a, uint32(l1+9))) = uint8(J)
	K = int64(uint64(d) >> 56)
	*(*uint8)(unsafe.Add(a, uint32(l1+8))) = uint8(K)
	l = 0
h:
	m.G0 = b + 16
	return l
d:
	e = Fn1056(m, l2)
	a = m.M
	if e == 0 {
		goto i
	}
	L = *(*float64)(unsafe.Add(a, uint32(e+16)))
	N = *(*float64)(unsafe.Add(a, uint32(e+8)))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(b))) = N
	goto a
i:
	r = Fn4469(m)
	a = m.M
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	O = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = O
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, u, 16781718)
	a = m.M
	l = -1
	goto h
}
func Fn6496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, n, c, e, f, o, g, p, h, q, i, r, j int32
	var s, t int64
	var u, v, w, x, k float64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if d == 19579228 {
		goto d
	}
	n = Fn2866(m, d, 19579228)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(k, float64(-1)) != 0 {
		goto b
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == g {
		i = g
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
f:
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, r, 16781718)
	a = m.M
	j = -1
g:
	m.G0 = b + 16
	return j
e:
	c = Fn1056(m, l2)
	a = m.M
	if c == 0 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(c+16)))
	v = *(*float64)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
h:
	o = Fn4469(m)
	a = m.M
	if o != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
b:
	*(*float32)(unsafe.Add(a, uint32(l1)+4)) = base.F32_demote_f64(x)
	*(*float32)(unsafe.Add(a, uint32(l1))) = base.F32_demote_f64(k)
	j = 0
	goto g
}
func Fn6498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, d, n, c, e, f, o, g, p, h, q, i, r, j int32
	var s, t int64
	var u, v, w, x, k float64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if d == 19579228 {
		goto d
	}
	n = Fn2866(m, d, 19579228)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
a:
	x = *(*float64)(unsafe.Add(a, uint32(b)+8))
	k = *(*float64)(unsafe.Add(a, uint32(b)))
	if base.F64_ne(k, float64(-1)) != 0 {
		goto b
	}
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if h == g {
		i = g
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = q
f:
	if i == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, r, 16781718)
	a = m.M
	j = -1
g:
	m.G0 = b + 16
	return j
e:
	c = Fn1056(m, l2)
	a = m.M
	if c == 0 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(c+16)))
	v = *(*float64)(unsafe.Add(a, uint32(c+8)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*float64)(unsafe.Add(a, uint32(b))) = v
	goto a
h:
	o = Fn4469(m)
	a = m.M
	if o != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	w = Fn1450(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = w
	goto a
b:
	*(*float64)(unsafe.Add(a, uint32(l1)+8)) = x
	*(*float64)(unsafe.Add(a, uint32(l1))) = k
	j = 0
	goto g
}
func Fn6501(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, y, i, j, z, A, B, k, C, D, b, l int32
	var n, E, o, p, f, q, F, r, G, s, H, I, t, J, K, u int32
	var v, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[9]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	Fn519(m, l0+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(E+84)))
	p = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if f == 0 {
	} else {
		q = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = F & q
		*(*int32)(unsafe.Add(a, uint32(r))) = f
		G = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		s = f + 4
		H = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = H&3 | r
		I = *(*int32)(unsafe.Add(a, _consts[9]))
		t = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[9]))
	u = K + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2592(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = x
		if x != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn6513(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, e, f, o, c, g, p, q, h, i, r, s, d, j, t int32
	var u, k, l int32
	n = m.G0
	b = n - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
		i = 12
		r = *(*int32)(unsafe.Add(a, uint32(l0+i)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		s = m.G0
		d = s - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
		j = d + i
		Fn3245(m, j)
		a = m.M
		t = Fn3325(m, j, 17017156, b)
		a = m.M
		if -1 < t {
			u = Fn3264(m, d+12)
			a = m.M
			k = u
		} else {
			Fn3249(m, d+12)
			a = m.M
			k = 0
		}
		m.G0 = d + 48
		l = k
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
		f = b + 16
		o = m.G0
		c = o - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
		g = c + 12
		Fn3245(m, g)
		a = m.M
		p = Fn3325(m, g, 17017612, f)
		a = m.M
		if -1 < p {
			q = Fn3264(m, c+12)
			a = m.M
			h = q
		} else {
			Fn3249(m, c+12)
			a = m.M
			h = 0
		}
		m.G0 = c + 48
		l = h
	}
	m.G0 = b + 32
	return l
}
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, e, c, f, d, a, g, h, i, l, n, j int32
	k = m.G0
	e = 16
	c = k - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	d = l1 + e
	if d == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if f == 1 {
		i = d
		goto b
	}
a:
	a = 0
	g = 1
	h = Fn4625(m, d, f, l2, a, 19867440, g, g, a, a, c+12)
	b = m.M
	if h == a {
		j = a
		goto c
	}
	i = h
b:
	l = *(*int32)(unsafe.Add(b, uint32(i)))
	n = Fn6516(m, l0, l)
	b = m.M
	j = n
c:
	m.G0 = c + 16
	return j
}
func Fn6519(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l4))) = 0
	*(*int32)(unsafe.Add(a, uint32(l4+12))) = l1
	*(*int32)(unsafe.Add(a, uint32(l4+8))) = c
	d = Fn6540(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l4))) = d
	e = -1
	if d == c {
		b = e
	} else {
		f = Fn6540(m, l0, l2)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l4+4))) = f
		if f == 0 {
			b = e
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l4+8))) = l3
			b = 0
		}
	}
	return b
}
func Fn6554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, n, e, D, o, E, p, q, F, r, G, s, H, f, I, J int32
	var K, L, N, O, i, g, d, t, u, j, v, w, x, y, c, h int32
	var P, z, k, b, A, B, Q, R, l, S float64
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 19603868 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	k = P
c:
	b = base.F64_ceil(k)
	H = m.G0
	f = H - 16
	m.G0 = f
	A = base.F64_abs(b)
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto e
	}
	I = Fn1784(m, base.I32_trunc_sat_f64_s(b))
	a = m.M
	c = I
a:
	m.G0 = f + 16
	h = c
b:
	return h
d:
	n = Fn2873(m, l1, 19699528, 0)
	a = m.M
	if n != 0 {
		h = n
		goto b
	}
	e = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == e {
		p = e
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
f:
	if p != 0 {
		h = e
		goto b
	}
	z = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		k = z
		goto c
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
g:
	if s != 0 {
		h = e
		goto b
	}
	k = float64(-1)
	goto c
e:
	if base.F64_ne(A, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, K, 16845627)
		a = m.M
		c = J
		goto a
	}
	if base.F64_eq(b, b) == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, N, 16845668)
		a = m.M
		c = L
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto h
	}
	B = b
i:
	Q = Fn9435(m, B, f+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = O + -1
	g = base.I32_div_s(i, int32(30))
	d = Fn1781(m, g+1)
	a = m.M
	if d != 0 {
		goto j
	}
	c = 0
	goto a
h:
	B = base.F64_neg(b)
	goto i
j:
	if i < -29 {
		goto k
	}
	t = 2
	R = Fn9437(m, Q, i-g*30+1)
	a = m.M
	l = R
	u = g + t
	j = g<<(uint(t)%32) + d + 12
l:
	v = base.I32_trunc_sat_f64_u(l)
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	S = Fn9437(m, base.F64_sub(l, base.F64_convert_i32_u(v)), 30)
	a = m.M
	w = u + -1
	if 1 < w {
		l = S
		u = w
		j = j + -4
		goto l
	}
k:
	if base.F64_lt(b, float64(0)) == 0 {
		c = d
		goto a
	}
	x = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 2 - y&3 | y&-8
	c = d
	goto a
}
func Fn6567(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, n, e, D, o, E, p, q, F, r, G, s, H, f, I, J int32
	var K, L, N, O, i, g, d, t, u, j, v, w, x, y, c, h int32
	var P, z, k, b, A, B, Q, R, l, S float64
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if C != 19603868 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	k = P
c:
	b = base.F64_floor(k)
	H = m.G0
	f = H - 16
	m.G0 = f
	A = base.F64_abs(b)
	if base.F64_lt(A, float64(2.147483648e+09)) == 0 {
		goto e
	}
	I = Fn1784(m, base.I32_trunc_sat_f64_s(b))
	a = m.M
	c = I
a:
	m.G0 = f + 16
	h = c
b:
	return h
d:
	n = Fn2873(m, l1, 19700380, 0)
	a = m.M
	if n != 0 {
		h = n
		goto b
	}
	e = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if o == e {
		p = e
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = E
f:
	if p != 0 {
		h = e
		goto b
	}
	z = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(z, float64(-1)) != 0 {
		k = z
		goto c
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
g:
	if s != 0 {
		h = e
		goto b
	}
	k = float64(-1)
	goto c
e:
	if base.F64_ne(A, math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, K, 16845627)
		a = m.M
		c = J
		goto a
	}
	if base.F64_eq(b, b) == 0 {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, N, 16845668)
		a = m.M
		c = L
		goto a
	}
	if base.F64_lt(b, float64(0)) != 0 {
		goto h
	}
	B = b
i:
	Q = Fn9435(m, B, f+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i = O + -1
	g = base.I32_div_s(i, int32(30))
	d = Fn1781(m, g+1)
	a = m.M
	if d != 0 {
		goto j
	}
	c = 0
	goto a
h:
	B = base.F64_neg(b)
	goto i
j:
	if i < -29 {
		goto k
	}
	t = 2
	R = Fn9437(m, Q, i-g*30+1)
	a = m.M
	l = R
	u = g + t
	j = g<<(uint(t)%32) + d + 12
l:
	v = base.I32_trunc_sat_f64_u(l)
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	S = Fn9437(m, base.F64_sub(l, base.F64_convert_i32_u(v)), 30)
	a = m.M
	w = u + -1
	if 1 < w {
		l = S
		u = w
		j = j + -4
		goto l
	}
k:
	if base.F64_lt(b, float64(0)) == 0 {
		c = d
		goto a
	}
	x = d + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 2 - y&3 | y&-8
	c = d
	goto a
}
func Fn6580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 19603868 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto c
	}
	f = 19571624
d:
	g = f
e:
	return g
b:
	h = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(h, float64(-1)) != 0 {
		c = h
		goto a
	}
	b = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	d = *(*int32)(unsafe.Add(a, uint32(j+88)))
	if d == b {
		e = b
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+4)))
	e = k
f:
	if e != 0 {
		g = b
		goto e
	}
	c = float64(-1)
	goto a
c:
	f = 19571608
	goto d
}
func Fn6588(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, b, c float64
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l0)<<1) {
		if base.F64_le(l0, float64(0)) == 0 {
			c = l0
		} else {
			*(*int32)(unsafe.Add(a, _consts[23])) = 18
			c = math.Float64frombits(uint64(0x7ff8000000000000))
		}
		return c
	}
	if base.F64_gt(l0, float64(0)) == 0 {
		*(*int32)(unsafe.Add(a, _consts[23])) = 18
		if base.F64_eq(l0, float64(0)) != 0 {
			b = math.Float64frombits(uint64(0xfff0000000000000))
		} else {
			b = math.Float64frombits(uint64(0x7ff8000000000000))
		}
		return b
	}
	d = Fn9440(m, l0)
	a = m.M
	return d
}
func Fn6593(m *base.Module, l0 float64) float64 {
	z := m.M
	var a, l, n, e int64
	var o, f, g, p int32
	var q, r, b, h, i, s, t, u, j, k, c, v, w, d, x, y float64
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l0)<<1) {
		goto d
	}
	if base.F64_gt(l0, float64(0)) == 0 {
		goto e
	}
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370495 < a {
		goto f
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto g
	}
	d = math.Float64frombits(uint64(0xfff0000000000000))
a:
	return d
d:
	if base.F64_le(l0, float64(0)) == 0 {
		y = l0
		goto h
	}
	*(*int32)(unsafe.Add(z, _consts[23])) = 18
	y = math.Float64frombits(uint64(0x7ff8000000000000))
h:
	return y
e:
	*(*int32)(unsafe.Add(z, _consts[23])) = 18
	if base.F64_eq(l0, float64(0)) != 0 {
		goto i
	}
	x = math.Float64frombits(uint64(0x7ff8000000000000))
j:
	return x
c:
	d = w
	goto a
b:
	p = g + 614242
	q = base.F64_convert_i32_s(f + int32(uint32(p)>>20))
	r = base.F64_mul(q, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(p&1048575+1072079006)<<32|e&4294967295), float64(-1))
	h = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	i = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, h)) & -4294967296)
	s = float64(0.4342944818781689)
	t = base.F64_mul(i, s)
	u = base.F64_add(r, t)
	j = base.F64_div(b, base.F64_add(b, float64(2)))
	k = base.F64_mul(j, j)
	c = base.F64_mul(k, k)
	v = base.F64_add(base.F64_mul(j, base.F64_add(h, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), base.F64_sub(base.F64_sub(b, i), h))
	w = base.F64_add(u, base.F64_add(base.F64_add(t, base.F64_sub(r, u)), base.F64_add(base.F64_mul(v, s), base.F64_add(base.F64_mul(q, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(v, i), float64(2.5082946711645275e-11))))))
	goto c
k:
	n = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	e = n
	f = -1077
	g = base.I32_wrap_i64(int64(uint64(n) >> 32))
	goto b
f:
	if 9218868437227405311 < uint64(a) {
		w = l0
		goto c
	}
	o = -1023
	l = int64(uint64(a) >> 32)
	if l == 1072693248 {
		goto l
	}
	e = a
	f = o
	g = base.I32_wrap_i64(l)
	goto b
g:
	if -1 < a {
		goto k
	}
	d = base.F64_div(base.F64_sub(l0, l0), float64(0))
	goto a
l:
	if base.I32_wrap_i64(a) != 0 {
		e = a
		f = o
		g = 1072693248
		goto b
	}
	d = float64(0)
	goto a
i:
	x = math.Float64frombits(uint64(0xfff0000000000000))
	goto j
}
func Fn6595(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, b, c float64
	if uint64(base.I64_reinterpret_f64(l0)<<1) < 18437736874454810624 {
		goto b
	}
	if base.F64_le(l0, float64(0)) == 0 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
a:
	return c
b:
	if base.F64_gt(l0, float64(0)) != 0 {
		d = Fn9443(m, l0)
		a = m.M
		return d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 18
	if base.F64_eq(l0, float64(0)) != 0 {
		goto c
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
d:
	c = b
	goto a
c:
	b = math.Float64frombits(uint64(0xfff0000000000000))
	goto d
}
func Fn6685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, d, c, o, q, K, p, L, b, N, r, s, t, g, e, u int32
	var v, w, x, y, O, z, i, k, P, A, B, j, h, Q, C, D int32
	var f, E, R, F, l, G, H int32
	var n, S, T, I, U, V int64
	_, _, _ = K, P, Q
	J = m.G0
	d = J - 16
	m.G0 = d
	c = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o != 0 {
		goto e
	}
	q = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	if o != 0 {
		K = Fn5057(m, c, -1, 1)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = m.G0
	b = L - 144
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(p)+8))
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	S = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	I = n & 63
	s = base.I32_wrap_i64(I)
	if I == 0 {
		goto g
	}
	t = s
h:
	if n != 0 {
		goto i
	}
	g = s
j:
	e = g & 63
	if e != 0 {
		goto k
	}
	u = 64
l:
	if g != 0 {
		goto m
	}
	v = e
n:
	w = N + g - v
	Fn8741(m, b, w, int32(uint32(g)>>6))
	a = m.M
	x = 0
	base.MemoryFill(m, b+16, x, int32(128))
	if e == x {
		goto o
	}
	base.MemoryCopy(m, b+16, w+g&64, e)
o:
	y = b + 16 + e
	O = 128
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(O)
	z = y + 1
	i = (55 - base.I32_wrap_i64(n)) & 63
	if i == 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	base.MemoryFill(m, z, int32(0), i)
a:
	*(*int64)(unsafe.Add(a, uint32(z+i))) = n << 3
	Fn8741(m, b, b+16, int32(uint32(i+e+9)>>6))
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d+8))) = V
	m.G0 = b + 144
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	P = base.B2i32(k == 1)
	if k == 1 {
		goto p
	}
	A = k
q:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	if k == 1 {
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if B&1 == 0 {
		goto c
	}
	j = B
r:
	if j&2 == 0 {
		goto s
	}
	Fn5157(m, c, 1905, c)
	a = m.M
b:
	D = 16
	if d != 0 {
	}
	f = Fn2589(m, 33)
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	E = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = E + 1
u:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = D
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(R)
	l = f
v:
	if d == 0 {
		G = l
		goto d
	}
	base.MemoryCopy(m, l+16, d, D)
	H = l
w:
	m.G0 = d + 16
	return H
e:
	q = o
	goto f
g:
	t = 64
	goto h
i:
	g = t
	goto j
k:
	u = e
	goto l
m:
	v = u
	goto n
p:
	A = 0
	goto q
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	goto c
s:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = base.B2i32(h == j&255)
	if h == j&255 {
		goto y
	}
	C = h
z:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if h == j&255 {
		goto b
	}
	if h&1 != 0 {
		j = h
		goto r
	}
	goto x
y:
	C = 0
	goto z
d:
	H = G
	goto w
t:
	F = Fn4493(m)
	a = m.M
	if F != 0 {
		l = F
		goto v
	}
	G = 0
	goto d
}
func Fn6686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, h, c, o, s, T, p, U, b, V, t, u, v, e, d, w int32
	var x, y, z, A, W, B, i, l, X, C, D, j, f, Y, E, k int32
	var F, G, Z, H, q, g, aa, ab, I, J, r, ac, K, ad, L, ae int32
	var N, af, O, ag, ah, ai, P, Q int32
	var n, aj, ak, R, al, am int64
	_, _, _, _ = T, X, Y, aa
	S = m.G0
	h = S - 16
	m.G0 = h
	c = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if o != 0 {
		goto d
	}
	s = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if o != 0 {
		T = Fn5057(m, c, -1, 1)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = m.G0
	b = U - 144
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(p)+4))
	n = *(*int64)(unsafe.Add(a, uint32(p)+8))
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	aj = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	R = n & 63
	u = base.I32_wrap_i64(R)
	if R == 0 {
		goto f
	}
	v = u
g:
	if n != 0 {
		goto h
	}
	e = u
i:
	d = e & 63
	if d != 0 {
		goto j
	}
	w = 64
k:
	if e != 0 {
		goto l
	}
	x = d
m:
	y = V + e - x
	Fn8741(m, b, y, int32(uint32(e)>>6))
	a = m.M
	z = 0
	base.MemoryFill(m, b+16, z, int32(128))
	if d == z {
		goto n
	}
	base.MemoryCopy(m, b+16, y+e&64, d)
n:
	A = b + 16 + d
	W = 128
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(W)
	B = A + 1
	i = (55 - base.I32_wrap_i64(n)) & 63
	if i == 0 {
		goto a
	}
	if i == 0 {
		goto a
	}
	base.MemoryFill(m, B, int32(0), i)
a:
	*(*int64)(unsafe.Add(a, uint32(B+i))) = n << 3
	Fn8741(m, b, b+16, int32(uint32(i+d+9)>>6))
	a = m.M
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = am
	m.G0 = b + 144
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = base.B2i32(l == 1)
	if l == 1 {
		goto o
	}
	C = l
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
	if l == 1 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if D&1 == 0 {
		goto c
	}
	j = D
q:
	if j&2 == 0 {
		goto r
	}
	Fn5157(m, c, 1905, c)
	a = m.M
b:
	k = Fn3297(m, 32, 127)
	a = m.M
	if k != 0 {
		goto s
	}
	Q = 0
t:
	m.G0 = h + 16
	return Q
d:
	s = o
	goto e
f:
	v = 64
	goto g
h:
	e = v
	goto i
j:
	w = d
	goto k
l:
	x = w
	goto m
o:
	C = 0
	goto p
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto c
r:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = base.B2i32(f == j&255)
	if f == j&255 {
		goto v
	}
	E = f
w:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	if f == j&255 {
		goto b
	}
	if f&1 != 0 {
		j = f
		goto q
	}
	goto u
v:
	E = 0
	goto w
s:
	F = *(*int32)(unsafe.Add(a, uint32(k+16)))
	if F&32 == 0 {
		goto x
	}
	if F&64 != 0 {
		goto y
	}
	G = 28
z:
	H = k + G
A:
	q = 0
	g = H
B:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	I = h + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	r = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(J)>>(uint(r)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ac)
	K = 1
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	L = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+J&L))))
	*(*uint8)(unsafe.Add(a, uint32(g+K))) = uint8(ae)
	N = 2
	af = *(*int32)(unsafe.Add(a, _consts[125]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(I+K))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(O)>>(uint(r)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g+N))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[125]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+O&L))))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(ai)
	P = q + N
	if 16 != P {
		q = P
		g = g + r
		goto B
	}
	Q = k
	goto t
x:
	Z = *(*int32)(unsafe.Add(a, uint32(k+28)))
	H = Z
	goto A
y:
	G = 20
	goto z
}
func Fn6699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, d, e, o, y, O, p, P, b, Q, q, R, z, A, g, r int32
	var B, C, s, h, j, c, t, u, v, w, l, S, D, E, k, i int32
	var T, F, G, f, H, U, I, n, J, K int32
	var x, V, W, L int64
	_, _, _ = O, S, T
	N = m.G0
	d = N - 32
	m.G0 = d
	e = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if o != 0 {
		goto d
	}
	y = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(y)
	if o != 0 {
		O = Fn5057(m, e, -1, 1)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = m.G0
	b = P - 32
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	x = *(*int64)(unsafe.Add(a, uint32(p)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	R = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	V = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	L = x & 63
	z = base.I32_wrap_i64(L)
	if L == 0 {
		goto f
	}
	A = z
g:
	if x != 0 {
		goto h
	}
	g = z
i:
	r = g & 63
	if r != 0 {
		goto j
	}
	B = 64
k:
	if g != 0 {
		goto l
	}
	C = r
m:
	Fn8752(m, b, x-base.I64_extend_i32_u(g), Q+g-C, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	h = 16
	j = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(d))) = int32(uint32((s^base.I32_rotr(s, h))&j)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(d+4))) = int32(uint32((t^base.I32_rotr(t, h))&j)>>(uint(c)%32)) ^ base.I32_rotr(t, c)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+c))) = int32(uint32((u^base.I32_rotr(u, h))&j)>>(uint(c)%32)) ^ base.I32_rotr(u, c)
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = int32(uint32((v^base.I32_rotr(v, h))&j)>>(uint(c)%32)) ^ base.I32_rotr(v, c)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d+h))) = int32(uint32((w^base.I32_rotr(w, h))&j)>>(uint(c)%32)) ^ base.I32_rotr(w, c)
	m.G0 = b + 32
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	S = base.B2i32(l == 1)
	if l == 1 {
		goto n
	}
	D = l
o:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(D)
	if l == 1 {
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E&1 == 0 {
		goto b
	}
	k = E
p:
	if k&2 == 0 {
		goto q
	}
	Fn5157(m, e, 1905, e)
	a = m.M
a:
	G = 20
	if d != 0 {
	}
	f = Fn2589(m, 37)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19575216
	H = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = H + 1
s:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(f+8))) = G
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(f+36))) = uint8(U)
	n = f
t:
	if d == 0 {
		J = n
		goto c
	}
	base.MemoryCopy(m, n+16, d, G)
	K = n
u:
	m.G0 = d + 32
	return K
d:
	y = o
	goto e
f:
	A = 64
	goto g
h:
	g = A
	goto i
j:
	B = r
	goto k
l:
	C = B
	goto m
n:
	D = 0
	goto o
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto b
q:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	T = base.B2i32(i == k&255)
	if i == k&255 {
		goto w
	}
	F = i
x:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(F)
	if i == k&255 {
		goto a
	}
	if i&1 != 0 {
		k = i
		goto p
	}
	goto v
w:
	F = 0
	goto x
c:
	K = J
	goto u
r:
	I = Fn4493(m)
	a = m.M
	if I != 0 {
		n = I
		goto t
	}
	J = 0
	goto c
}
func Fn6700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, e, d, o, A, W, p, X, b, Y, q, Z, B, C, f, r int32
	var D, E, s, g, j, c, t, u, v, w, n, aa, F, G, k, h int32
	var ab, H, l, I, J, ac, K, x, i, ad, ae, L, N, y, af, O int32
	var ag, P, ah, Q, ai, R, aj, ak, al, S, T int32
	var z, am, an, U int64
	_, _, _, _ = W, aa, ab, ad
	V = m.G0
	e = V - 32
	m.G0 = e
	d = l0 + 8
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if o != 0 {
		goto c
	}
	A = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(A)
	if o != 0 {
		W = Fn5057(m, d, -1, 1)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	X = m.G0
	b = X - 32
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(p)+4))
	z = *(*int64)(unsafe.Add(a, uint32(p)+8))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Z
	am = *(*int64)(unsafe.Add(a, uint32(q)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	U = z & 63
	B = base.I32_wrap_i64(U)
	if U == 0 {
		goto e
	}
	C = B
f:
	if z != 0 {
		goto g
	}
	f = B
h:
	r = f & 63
	if r != 0 {
		goto i
	}
	D = 64
j:
	if f != 0 {
		goto k
	}
	E = r
l:
	Fn8752(m, b, z-base.I64_extend_i32_u(f), Y+f-E, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	g = 16
	j = -16711936
	c = 8
	*(*int32)(unsafe.Add(a, uint32(e))) = int32(uint32((s^base.I32_rotr(s, g))&j)>>(uint(c)%32)) ^ base.I32_rotr(s, c)
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = int32(uint32((t^base.I32_rotr(t, g))&j)>>(uint(c)%32)) ^ base.I32_rotr(t, c)
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e+c))) = int32(uint32((u^base.I32_rotr(u, g))&j)>>(uint(c)%32)) ^ base.I32_rotr(u, c)
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = int32(uint32((v^base.I32_rotr(v, g))&j)>>(uint(c)%32)) ^ base.I32_rotr(v, c)
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(e+g))) = int32(uint32((w^base.I32_rotr(w, g))&j)>>(uint(c)%32)) ^ base.I32_rotr(w, c)
	m.G0 = b + 32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	aa = base.B2i32(n == 1)
	if n == 1 {
		goto m
	}
	F = n
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(F)
	if n == 1 {
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if G&1 == 0 {
		goto b
	}
	k = G
o:
	if k&2 == 0 {
		goto p
	}
	Fn5157(m, d, 1905, d)
	a = m.M
a:
	l = Fn3297(m, 40, 127)
	a = m.M
	if l != 0 {
		goto q
	}
	T = 0
r:
	m.G0 = e + 32
	return T
c:
	A = o
	goto d
e:
	C = 64
	goto f
g:
	f = C
	goto h
i:
	D = r
	goto j
k:
	E = D
	goto l
m:
	F = 0
	goto n
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto b
p:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ab = base.B2i32(h == k&255)
	if h == k&255 {
		goto t
	}
	H = h
u:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(H)
	if h == k&255 {
		goto a
	}
	if h&1 != 0 {
		k = h
		goto o
	}
	goto s
t:
	H = 0
	goto u
q:
	I = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if I&32 == 0 {
		goto v
	}
	if I&64 != 0 {
		goto w
	}
	J = 28
x:
	K = l + J
y:
	x = 0
	i = K
z:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[125]))
	L = e + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	y = 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(N)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	O = 1
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	P = 15
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+N&P))))
	*(*uint8)(unsafe.Add(a, uint32(i+O))) = uint8(ah)
	Q = 2
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(R)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(i+Q))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[125]))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+R&P))))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(al)
	S = x + Q
	if 20 != S {
		x = S
		i = i + y
		goto z
	}
	T = l
	goto r
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l+28)))
	K = ac
	goto y
w:
	J = 20
	goto x
}
func Fn6716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, b, k, n, u, v, j, w, o, p, h, f, x, q, c int32
	var y, z, A, B, C, e, r, D, s, i, l, g int32
	_, _, _ = u, w, x
	t = m.G0
	d = t - 32
	m.G0 = d
	b = l0 + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto e
	}
	n = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if k != 0 {
		u = Fn5057(m, b, -1, 1)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8781(m, v, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = base.B2i32(j == 1)
	if j == 1 {
		goto g
	}
	o = j
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	if j == 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p&1 == 0 {
		goto d
	}
	h = p
i:
	if h&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < c {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16883995)
	a = m.M
	g = y
a:
	m.G0 = d + 32
	return g
e:
	n = k
	goto f
g:
	o = 0
	goto h
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto d
j:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(f == h&255)
	if f == h&255 {
		goto m
	}
	q = f
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if f == h&255 {
		goto c
	}
	if f&1 != 0 {
		h = f
		goto i
	}
	goto l
m:
	q = 0
	goto n
k:
	if d == 0 {
		goto o
	}
	if c == 1 {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = A*24 + 19690980
		goto a
	}
o:
	if c == 0 {
		g = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, C, 16905618)
		a = m.M
		g = B
		goto a
	}
	e = Fn2589(m, c+17)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = r + 1
q:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(D)
	i = e
r:
	if d == 0 {
		l = i
		goto b
	}
	if c == 0 {
		l = i
		goto b
	}
	base.MemoryCopy(m, i+16, d, c)
	g = i
	goto a
b:
	g = l
	goto a
p:
	s = Fn4493(m)
	a = m.M
	if s != 0 {
		i = s
		goto r
	}
	l = 0
	goto b
}
func Fn6717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, f, b, j, r, H, I, i, J, s, t, g, c, K, u, d int32
	var L, h, v, w, N, k, l, e, O, P, x, y, n, Q, z, R int32
	var A, S, B, T, C, U, V, W, D, o, E, p, X, Y, F, Z int32
	var aa, ab, q int32
	_, _, _, _, _ = H, J, K, O, X
	G = m.G0
	f = G - 32
	m.G0 = f
	b = l0 + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j != 0 {
		goto e
	}
	r = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if j != 0 {
		H = Fn5057(m, b, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8781(m, I, f)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = base.B2i32(i == 1)
	if i == 1 {
		goto g
	}
	s = i
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	if i == 1 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t&1 == 0 {
		goto b
	}
	g = t
i:
	if g&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < 1073741823 {
		goto k
	}
	L = Fn4493(m)
	a = m.M
	q = L
c:
	m.G0 = f + 32
	return q
e:
	r = j
	goto f
g:
	s = 0
	goto h
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = base.B2i32(c == g&255)
	if c == g&255 {
		goto m
	}
	u = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if c == g&255 {
		goto a
	}
	if c&1 != 0 {
		g = c
		goto i
	}
	goto l
m:
	u = 0
	goto n
k:
	h = Fn3297(m, d<<1, 127)
	a = m.M
	if h == 0 {
		q = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if v&32 == 0 {
		goto o
	}
	if v&64 != 0 {
		goto p
	}
	w = 28
q:
	k = h + w
r:
	if d < 1 {
		goto d
	}
	if d != 1 {
		goto s
	}
	E = 0
	p = k
t:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(F)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F&15))))
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ab)
d:
	q = h
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(h+28)))
	k = N
	goto r
p:
	w = 20
	goto q
s:
	l = 0
	e = k
u:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	x = f + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(y)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	z = 1
	R = *(*int32)(unsafe.Add(a, _consts[125]))
	A = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+y&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(S)
	B = 2
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(C)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[125]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+C&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(W)
	D = e + n
	o = l + B
	if d&2147483646 != o {
		l = o
		e = D
		goto u
	}
	if d&1 == 0 {
		goto d
	}
	E = o
	p = D
	goto t
}
func Fn6724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, d, b, k, n, u, v, j, w, o, p, h, f, x, q, c int32
	var y, z, A, B, C, e, r, D, s, i, l, g int32
	_, _, _ = u, w, x
	t = m.G0
	d = t - 64
	m.G0 = d
	b = l0 + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto e
	}
	n = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if k != 0 {
		u = Fn5057(m, b, -1, 1)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8790(m, v, d)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = base.B2i32(j == 1)
	if j == 1 {
		goto g
	}
	o = j
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(o)
	if j == 1 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p&1 == 0 {
		goto d
	}
	h = p
i:
	if h&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < c {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, z, 16883995)
	a = m.M
	g = y
a:
	m.G0 = d + 64
	return g
e:
	n = k
	goto f
g:
	o = 0
	goto h
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto d
j:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(f == h&255)
	if f == h&255 {
		goto m
	}
	q = f
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	if f == h&255 {
		goto c
	}
	if f&1 != 0 {
		h = f
		goto i
	}
	goto l
m:
	q = 0
	goto n
k:
	if d == 0 {
		goto o
	}
	if c == 1 {
		A = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = A*24 + 19690980
		goto a
	}
o:
	if c == 0 {
		g = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, C, 16905618)
		a = m.M
		g = B
		goto a
	}
	e = Fn2589(m, c+17)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = r + 1
q:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(D)
	i = e
r:
	if d == 0 {
		l = i
		goto b
	}
	if c == 0 {
		l = i
		goto b
	}
	base.MemoryCopy(m, i+16, d, c)
	g = i
	goto a
b:
	g = l
	goto a
p:
	s = Fn4493(m)
	a = m.M
	if s != 0 {
		i = s
		goto r
	}
	l = 0
	goto b
}
func Fn6725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, f, b, j, r, H, I, i, J, s, t, g, c, K, u, d int32
	var L, h, v, w, N, k, l, e, O, P, x, y, n, Q, z, R int32
	var A, S, B, T, C, U, V, W, D, o, E, p, X, Y, F, Z int32
	var aa, ab, q int32
	_, _, _, _, _ = H, J, K, O, X
	G = m.G0
	f = G - 64
	m.G0 = f
	b = l0 + 8
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j != 0 {
		goto e
	}
	r = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if j != 0 {
		H = Fn5057(m, b, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8790(m, I, f)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	J = base.B2i32(i == 1)
	if i == 1 {
		goto g
	}
	s = i
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(s)
	if i == 1 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if t&1 == 0 {
		goto b
	}
	g = t
i:
	if g&2 == 0 {
		goto j
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < 1073741823 {
		goto k
	}
	L = Fn4493(m)
	a = m.M
	q = L
c:
	m.G0 = f + 64
	return q
e:
	r = j
	goto f
g:
	s = 0
	goto h
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = base.B2i32(c == g&255)
	if c == g&255 {
		goto m
	}
	u = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(u)
	if c == g&255 {
		goto a
	}
	if c&1 != 0 {
		g = c
		goto i
	}
	goto l
m:
	u = 0
	goto n
k:
	h = Fn3297(m, d<<1, 127)
	a = m.M
	if h == 0 {
		q = 0
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+16)))
	if v&32 == 0 {
		goto o
	}
	if v&64 != 0 {
		goto p
	}
	w = 28
q:
	k = h + w
r:
	if d < 1 {
		goto d
	}
	if d != 1 {
		goto s
	}
	E = 0
	p = k
t:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[125]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(F)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[125]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+F&15))))
	*(*uint8)(unsafe.Add(a, uint32(p+1))) = uint8(ab)
d:
	q = h
	goto c
o:
	N = *(*int32)(unsafe.Add(a, uint32(h+28)))
	k = N
	goto r
p:
	w = 20
	goto q
s:
	l = 0
	e = k
u:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[125]))
	x = f + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(y)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	z = 1
	R = *(*int32)(unsafe.Add(a, _consts[125]))
	A = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+y&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(S)
	B = 2
	T = *(*int32)(unsafe.Add(a, _consts[125]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(C)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[125]))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+C&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(W)
	D = e + n
	o = l + B
	if d&2147483646 != o {
		l = o
		e = D
		goto u
	}
	if d&1 == 0 {
		goto d
	}
	E = o
	p = D
	goto t
}
func Fn6739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, b, l, p, z, q, r, A, h, n, s, B, C, D, k int32
	var E, t, u, i, f, F, v, c, G, H, I, J, K, e, w, L int32
	var x, j, o, g int32
	_, _, _, _ = z, D, E, F
	y = m.G0
	d = y - 64
	m.G0 = d
	b = l0 + 8
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l != 0 {
		goto e
	}
	p = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if l != 0 {
		z = Fn5057(m, b, -1, 1)
		a = m.M
	}
	q = 12
	r = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	A = m.G0
	h = A - 16
	m.G0 = h
	n = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if n&254 == q {
		goto g
	}
	s = (n + -8) & 255
	if 4 <= uint32(s) {
		goto h
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[133]))))
	Fn8804(m, n, r, d, B)
	a = m.M
g:
	m.G0 = h + 16
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	E = base.B2i32(k == 1)
	if k == 1 {
		goto i
	}
	t = k
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	if k == 1 {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if u&1 == 0 {
		goto d
	}
	i = u
k:
	if i&2 == 0 {
		goto l
	}
	Fn5157(m, b, 1905, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < c {
		goto m
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, H, 16883995)
	a = m.M
	g = G
a:
	m.G0 = d + 64
	return g
e:
	p = l
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(h))) = 16938329
	C = *(*int32)(unsafe.Add(a, _consts[86]))
	D = Fn9489(m, C, 17035231, h)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = 0
	goto j
d:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto d
l:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	F = base.B2i32(f == i&255)
	if f == i&255 {
		goto o
	}
	v = f
p:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(v)
	if f == i&255 {
		goto c
	}
	if f&1 != 0 {
		i = f
		goto k
	}
	goto n
o:
	v = 0
	goto p
m:
	if d == 0 {
		goto q
	}
	if c == 1 {
		I = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		g = I*24 + 19690980
		goto a
	}
q:
	if c == 0 {
		g = 19690960
		goto a
	}
	if !(uint32(c) < 2147483631) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, K, 16905618)
		a = m.M
		g = J
		goto a
	}
	e = Fn2589(m, c+17)
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	w = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = w + 1
s:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(L)
	j = e
t:
	if d == 0 {
		o = j
		goto b
	}
	if c == 0 {
		o = j
		goto b
	}
	base.MemoryCopy(m, j+16, d, c)
	g = j
	goto a
b:
	g = o
	goto a
r:
	x = Fn4493(m)
	a = m.M
	if x != 0 {
		j = x
		goto t
	}
	o = 0
	goto b
}
func Fn6740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, b, k, t, N, u, v, O, g, l, w, P, Q, R, j int32
	var S, x, y, h, c, T, z, d, U, i, A, B, V, n, o, e int32
	var W, X, C, D, p, Y, E, Z, F, aa, G, ab, H, ac, ad, ae int32
	var I, q, J, r, af, ag, K, ah, ai, aj, s int32
	_, _, _, _, _, _ = N, R, S, T, W, af
	L = m.G0
	f = L - 64
	m.G0 = f
	b = l0 + 8
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k != 0 {
		goto e
	}
	t = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(t)
	if k != 0 {
		N = Fn5057(m, b, -1, 1)
		a = m.M
	}
	u = 12
	v = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	O = m.G0
	g = O - 16
	m.G0 = g
	l = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if l&254 == u {
		goto g
	}
	w = (l + -8) & 255
	if 4 <= uint32(w) {
		goto h
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[133]))))
	Fn8804(m, l, v, f, P)
	a = m.M
g:
	m.G0 = g + 16
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	S = base.B2i32(j == 1)
	if j == 1 {
		goto i
	}
	x = j
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(x)
	if j == 1 {
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if y&1 == 0 {
		goto b
	}
	h = y
k:
	if h&2 == 0 {
		goto l
	}
	Fn5157(m, b, 1905, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d < 1073741823 {
		goto m
	}
	U = Fn4493(m)
	a = m.M
	s = U
c:
	m.G0 = f + 64
	return s
e:
	t = k
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(g))) = 16938329
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	R = Fn9489(m, Q, 17035231, g)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = 0
	goto j
b:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto b
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	T = base.B2i32(c == h&255)
	if c == h&255 {
		goto o
	}
	z = c
p:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(z)
	if c == h&255 {
		goto a
	}
	if c&1 != 0 {
		h = c
		goto k
	}
	goto n
o:
	z = 0
	goto p
m:
	i = Fn3297(m, d<<1, 127)
	a = m.M
	if i == 0 {
		s = 0
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if A&32 == 0 {
		goto q
	}
	if A&64 != 0 {
		goto r
	}
	B = 28
s:
	n = i + B
t:
	if d < 1 {
		goto d
	}
	if d != 1 {
		goto u
	}
	J = 0
	r = n
v:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[125]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(K)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, _consts[125]))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+K&15))))
	*(*uint8)(unsafe.Add(a, uint32(r+1))) = uint8(aj)
d:
	s = i
	goto c
q:
	V = *(*int32)(unsafe.Add(a, uint32(i+28)))
	n = V
	goto t
r:
	B = 20
	goto s
u:
	o = 0
	e = n
w:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[125]))
	C = f + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	p = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(D)>>(uint(p)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Y)
	E = 1
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	F = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+D&F))))
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(aa)
	G = 2
	ab = *(*int32)(unsafe.Add(a, _consts[125]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>(uint(p)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+H&F))))
	*(*uint8)(unsafe.Add(a, uint32(e+3))) = uint8(ae)
	I = e + p
	q = o + G
	if d&2147483646 != q {
		o = q
		e = I
		goto w
	}
	if d&1 == 0 {
		goto d
	}
	J = q
	r = I
	goto v
}
func Fn6754(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6755(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn6789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	e = b + 68
	h = b + 24
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8842(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+24)
	a = m.M
	Fn519(m, b+68)
	a = m.M
	l = 16
	if b != 0 {
	}
	c = Fn2589(m, 33)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 112
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 112
	m.G0 = b
	e = b + 68
	h = b + 24
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8843(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+24)
	a = m.M
	Fn519(m, b+68)
	a = m.M
	l = 20
	if b != 0 {
	}
	c = Fn2589(m, 37)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 112
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8844(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	l = 28
	if b != 0 {
	}
	c = Fn2589(m, 45)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8845(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 144
	m.G0 = b
	e = b + 100
	h = b + 56
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8846(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+56)
	a = m.M
	Fn519(m, b+100)
	a = m.M
	l = 48
	if b != 0 {
	}
	c = Fn2589(m, 65)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 144
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	e = b + 116
	h = b + 72
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8847(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 160
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8848(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	l = 28
	if b != 0 {
	}
	c = Fn2589(m, 45)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6796(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8849(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 144
	m.G0 = b
	e = b + 100
	h = b + 56
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8850(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+56)
	a = m.M
	Fn519(m, b+100)
	a = m.M
	l = 48
	if b != 0 {
	}
	c = Fn2589(m, 65)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 144
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	e = b + 116
	h = b + 72
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8851(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 160
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 128
	m.G0 = b
	e = b + 84
	h = b + 40
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	L = *(*int32)(unsafe.Add(a, uint32(b)+40))
	N = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8852(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+40)
	a = m.M
	Fn519(m, b+84)
	a = m.M
	l = 32
	if b != 0 {
	}
	c = Fn2589(m, 49)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 128
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, s, b, e, h, t, u, v, w, x, i, y, z, A, B, C int32
	var D, E, F, j, G, H, I, f, k, J, K, L, N, l, c, n int32
	var O, o, d, p, q, r int32
	g = 0
	s = m.G0
	b = s - 160
	m.G0 = b
	e = b + 116
	h = b + 72
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&16 == g {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, v, 16880272)
	a = m.M
b:
	f = -1
c:
	k = f
f:
	if k < 0 {
		r = g
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+116))
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8853(m, b, J, K, L, N)
	a = m.M
	Fn519(m, b+72)
	a = m.M
	Fn519(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2589(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[75]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = n + 1
i:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(O)
	d = c
j:
	if b == 0 {
		p = d
		goto d
	}
	base.MemoryCopy(m, d+16, b, l)
	q = d
k:
	r = q
g:
	m.G0 = b + 160
	return r
e:
	w = Fn517(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, x, 16928316)
		a = m.M
		goto b
	}
	i = -1
	y = Fn524(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[134]))
		Fn4467(m, A, 16863129)
		a = m.M
		Fn519(m, e)
		a = m.M
		k = -1
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 == 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, D, 16880272)
	a = m.M
a:
	Fn519(m, e)
	a = m.M
	goto b
l:
	E = Fn517(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, F, 16928316)
		a = m.M
		goto a
	}
	j = 0
	G = Fn524(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[134]))
	Fn4467(m, I, 16863129)
	a = m.M
	Fn519(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, u, v, h, i, j, w, f, k, b, e, l, n, c, o, p int32
	var q, r, x, s, t, d, y int32
	_ = x
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
g:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = Fn900(m, v, l2, l3, u)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		goto c
	}
	Fn2323(m, l2)
	a = m.M
c:
	if h != 0 {
		goto a
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	k = Fn4461(m, f)
	a = m.M
	b = Fn1927(m)
	a = m.M
	if b == w {
		goto b
	}
	e = Fn988(m, 16937951, l0, l1)
	a = m.M
	if e != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	Fn4487(m, k)
	a = m.M
i:
	d = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+520)))
	switch y {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	}
a:
	return h
h:
	c = Fn1511(m, f, e, b, 0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l1
	Fn4451(m, f, k)
	a = m.M
	x = Fn5731(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = 2
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 36
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(d+520))) = 2
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(d+304))) = 44
	goto a
}
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, G, l, H, n, o, p, I, i, q, J, c, K, d, L, b int32
	var r, s, e, N, t, u, f, O, v, w, g, P, x, y, Q, z int32
	var A, B, C, D, j, R, S, k int32
	var E, F int64
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if l == h {
		n = h
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = H
i:
	if n != 0 {
		k = h
		goto c
	}
	if l2 != 0 {
		goto j
	}
	o = l1 + 8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p != 0 {
		goto k
	}
	i = 41
l:
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	E = Fn8936(m, q)
	a = m.M
	F = Fn8938(m, q)
	a = m.M
	J = m.G0
	c = J - 32
	m.G0 = c
	K = Fn8942(m, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c+16))) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	d = Fn3330(m, 16783537, c)
	a = m.M
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = Fn903(m, L, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if b == 0 {
		goto b
	}
	e = Fn1784(m, i)
	a = m.M
	if e == 0 {
		goto a
	}
	N = Fn2355(m, b, 19709052, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	if N == -1 {
		goto a
	}
	f = Fn1786(m, E)
	a = m.M
	if f == 0 {
		goto a
	}
	O = Fn2354(m, b, 16851509, f)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto f
	}
	Fn2323(m, f)
	a = m.M
f:
	if O == -1 {
		goto a
	}
	g = Fn1786(m, F)
	a = m.M
	if g == 0 {
		goto a
	}
	P = Fn2354(m, b, 16793765, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto g
	}
	Fn2323(m, g)
	a = m.M
g:
	if P == -1 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4462(m, Q, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	m.G0 = c + 32
	return 0
c:
	return k
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if B == 0 {
		goto h
	}
	C = l1 + 40
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 0 {
		goto h
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	R = Fn6824(m, l1, B, D)
	a = m.M
	if R < j {
		k = j
		goto c
	}
h:
	S = Fn1784(m, l2)
	a = m.M
	k = S
	goto c
k:
	I = *(*int32)(unsafe.Add(a, uint32(p+304)))
	i = I
	goto l
}
func Fn6994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, f int32
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		b = h & -2
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, g, 16888962)
	a = m.M
	return -1
}
func Fn6996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, d, h, b, e, f int32
	if l1 != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = l0 + 16
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = l1
		b = h & -2
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		return 0
	}
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, g, 16888962)
	a = m.M
	return -1
}
func Fn7065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, c, l, n, d, g, e, h, o, i, j, b int32
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 33 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if k == 64 {
		b = 65340
		goto a
	}
b:
	c = 65535
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l+28)))
	d = n + f<<3
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		b = c
		goto a
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
	if uint32(e) < uint32(h) {
		b = c
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
	if uint32(o) < uint32(e) {
		b = c
		goto a
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(g+(e-h)<<1))))
	if i == 65534 {
		goto c
	}
	j = i
d:
	b = j & 65535
a:
	return b
c:
	j = -1
	goto d
}
func Fn7066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, i, j, c, f, d, g, k, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 65535 < uint32(b) {
		goto a
	}
	if b == 65340 {
		e = 8512
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	j = *(*int32)(unsafe.Add(a, uint32(i+24)))
	c = j + int32(uint32(b)>>5)&134217720
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if f == 0 {
		goto a
	}
	d = b & 255
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if uint32(d) < uint32(g) {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	if uint32(k) < uint32(d) {
		goto a
	}
	h = int32(*(*int16)(unsafe.Add(a, uint32(f+(d-g)<<1))))
	if -1 < h {
		e = h
		goto b
	}
a:
	e = 65535
b:
	return e & 65535
}
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, l, n, d, g, e, h, o, i, j, k, b int32
	f = 65535
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(f) < uint32(c) {
		b = f
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		n = *(*int32)(unsafe.Add(a, uint32(l+24)))
		d = n + int32(uint32(c)>>5)&134217720
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if g == 0 {
			b = 65535
		} else {
			e = c & 255
			h = int32(*(*uint8)(unsafe.Add(a, uint32(d+4))))
			if uint32(e) < uint32(h) {
				b = 65535
			} else {
				o = int32(*(*uint8)(unsafe.Add(a, uint32(d+5))))
				if uint32(o) < uint32(e) {
					b = 65535
				} else {
					i = int32(*(*int16)(unsafe.Add(a, uint32(g+(e-h)<<1))))
					j = -1
					if i < j {
						k = i & 32767
					} else {
						k = j
					}
					b = k
				}
			}
		}
	}
	return b & 65535
}
func Fn7133(m *base.Module, l0 int32) {
	a := m.M
	var f, d, g, e, q, h, i, r, s, t, j, u, v, b, k, c int32
	var l, n, w, o, p int32
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7179(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7180(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn7210(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, p, h, i, q, r, s, j, t, u, e, k int32
	var l, v, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = u & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = l
		if l != 0 {
		} else {
			Fn2323(m, e)
			a = m.M
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7214(m *base.Module, l0 int32) {
	a := m.M
	var b, f, c, g, d, p, h, i, q, r, s, j, t, u, e, k int32
	var l, v, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		g = -4
		d = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = c
		i = c + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = u & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = l
		if l != 0 {
		} else {
			Fn2323(m, e)
			a = m.M
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7229(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
	} else {
		Fn2582(m, d)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	Fn2592(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = h
		if h != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn7238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, w, b, x, p, g, y, z, h, A, f, B, i, d, q, r int32
	var s, t, j, k, C, D, u, l, c, E, F, G, H, v, I, J int32
	var K, L, N, O, n, o int32
	_ = D
	e = 0
	w = m.G0
	b = w - 1024
	m.G0 = b
	x = m.G0
	p = 16
	g = x - p
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = e
	z = Fn5582(m, y, 16897866, e, e)
	a = m.M
	m.G0 = g + p
	if z < 0 {
		o = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, h)
	a = m.M
	A = m.G0
	f = A - 400
	m.G0 = f
	B = Fn9317(m, f+10)
	a = m.M
	if B == 0 {
		goto d
	}
	j = -1
b:
	m.G0 = f + 400
	if h != 0 {
		goto e
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 1024
	return o
d:
	i = 65
	d = 0
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f+75+d))))
	*(*uint8)(unsafe.Add(a, uint32(b+d))) = uint8(q)
	if q == 0 {
		s = d
		goto g
	}
	r = d + 1
	if i != r {
		d = r
		goto f
	}
	s = i
g:
	if s != i {
		j = 0
		goto b
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b+64))) = uint8(t)
	j = t
	goto b
h:
	if -1 < j {
		goto i
	}
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[135]))
	D = Fn4495(m, C, k, k)
	a = m.M
	o = k
	goto a
e:
	Fn5299(m, h)
	a = m.M
	goto h
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1023)) = uint8(u)
	l = Fn9540(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if E == u {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	H = Fn3308(m, b, l, F, G, 0)
	a = m.M
	n = H
c:
	o = n
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	if v != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
		J = Fn3339(m, b, l, v, I)
		a = m.M
		n = J
		goto c
	}
	K = Fn5310(m, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+76)))
	N = Fn3358(m, L)
	a = m.M
	O = Fn3371(m, b, l, N, 0)
	a = m.M
	n = O
	goto c
}
func Fn7291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, b, c, e, f, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	d = i + 804
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 == 19619644 {
		c = h
	} else {
		c = l1
	}
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	return 19619644
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, s, t, u, b, h, v, c, w, d, x, i, j, e int32
	var k, l, y, f, z, n, A, B, C, D, g, o, E, F, G, H int32
	_ = D
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p != 0 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, r, 16804439)
		a = m.M
		return q
	}
d:
	if l1 == 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if s != 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, u, 16804048)
		a = m.M
		return t
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = 19886096
	v = m.G0
	c = v - 16
	m.G0 = c
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if w&2 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+448)))
	if d == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+44)))
	if x == h {
		g = d
		goto b
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(b+172)))
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j < 2 {
		goto a
	}
	e = i + 20
	k = j + -1
g:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if y&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+448)))
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if z == h {
		g = f
		goto b
	}
c:
	n = k + -1
	if n != 0 {
		e = e + 4
		k = n
		goto g
	}
a:
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = Fn4454(m, C, 16899538, c)
	a = m.M
	g = B
b:
	m.G0 = c + 16
	o = 12
	E = *(*int32)(unsafe.Add(a, uint32(g+o)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	H = Fn7308(m, E, F, G)
	a = m.M
	return H
}
func Fn7310(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7323(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, v, d, g, b, j, w, k, l, x, n, y, o, h, p, q int32
	var z, A, r, e, s, B, C, i, t, u, D, f int32
	c = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	g = d + 12
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == c {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4465(m, A)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		r = -1
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(b+52)))
		if w != 0 {
			o = Fn7325(m, b)
			a = m.M
			if o != 0 {
				*(*int32)(unsafe.Add(a, uint32(g))) = o
				h = 0
			} else {
				h = -1
			}
		} else {
			k = b + 58
			l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			if l&2 != 0 {
				y = *(*int32)(unsafe.Add(a, _consts[96]))
				Fn4467(m, y, 16892136)
				a = m.M
				h = -1
			} else {
				x = l | 2
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(x)
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < n {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
				}
				*(*int32)(unsafe.Add(a, uint32(g))) = b
				h = 1
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		r = h
	}
	switch r + 1 {
	default:
		f = c
	case 1:
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		s = *(*int32)(unsafe.Add(a, _consts[22]))
		if e != 0 {
			C = Fn903(m, s, e)
			a = m.M
			i = C
		} else {
			B = Fn888(m, s)
			a = m.M
			i = B
		}
		if i != 0 {
			Fn4456(m, i)
			a = m.M
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
			f = c
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
				f = c
			} else {
				Fn2323(m, e)
				a = m.M
				f = c
			}
		}
	case 2:
		D = *(*int32)(unsafe.Add(a, uint32(d)+12))
		f = D
	}
	m.G0 = d + 16
	return f
}
func Fn7326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, d, g, b, j, w, k, l, x, n, y, o, h, p, q int32
	var z, A, r, e, s, B, C, i, t, u, D, f int32
	c = 0
	v = m.G0
	d = v - 16
	m.G0 = d
	g = d + 12
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == c {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[22]))
		Fn4465(m, A)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		r = -1
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(b+52)))
		if w != 0 {
			o = Fn7325(m, b)
			a = m.M
			if o != 0 {
				*(*int32)(unsafe.Add(a, uint32(g))) = o
				h = 0
			} else {
				h = -1
			}
		} else {
			k = b + 58
			l = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
			if l&2 != 0 {
				y = *(*int32)(unsafe.Add(a, _consts[96]))
				Fn4467(m, y, 16892136)
				a = m.M
				h = -1
			} else {
				x = l | 2
				*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(x)
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < n {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
				}
				*(*int32)(unsafe.Add(a, uint32(g))) = b
				h = 1
			}
		}
		p = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			if q != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
		r = h
	}
	switch r + 1 {
	default:
		f = c
	case 1:
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		s = *(*int32)(unsafe.Add(a, _consts[22]))
		if e != 0 {
			C = Fn903(m, s, e)
			a = m.M
			i = C
		} else {
			B = Fn888(m, s)
			a = m.M
			i = B
		}
		if i != 0 {
			Fn4456(m, i)
			a = m.M
		} else {
		}
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
			f = c
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
				f = c
			} else {
				Fn2323(m, e)
				a = m.M
				f = c
			}
		}
	case 2:
		D = *(*int32)(unsafe.Add(a, uint32(d)+12))
		f = D
	}
	m.G0 = d + 16
	return f
}
func Fn7360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, s, t, g, b, c, h, u, v, i, w, x, y, z, A, j int32
	var k, l, n, d, o, B, p, C, D, e, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if f == 0 {
		return 19619644
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+57))))
	if s != 0 {
		t = Fn2682(m, f)
		a = m.M
		return t
	}
	g = 0
	b = Fn2682(m, g)
	a = m.M
	if b == g {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if h == 19634640 {
		goto e
	}
	u = Fn2866(m, h, 19634640)
	a = m.M
	if u == 0 {
		goto f
	}
e:
	v = Fn2691(m, b, c)
	a = m.M
	e = v
c:
	if e != 0 {
		goto g
	}
	return b
a:
	return 0
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if i == 19635216 {
		goto h
	}
	w = Fn2866(m, i, 19635216)
	a = m.M
	if w == 0 {
		goto d
	}
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 1 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if y != 19635216 {
		goto b
	}
	z = Fn4594(m, b)
	a = m.M
	if z != 0 {
		goto b
	}
	A = Fn4594(m, c)
	a = m.M
	if A == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j+3836)))
	l = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	d = b + -8
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	o = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n | B&3
	p = j + 3824
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(l))) = d
b:
	D = Fn2691(m, b, c)
	a = m.M
	e = D
	goto c
d:
	Fn4503(m, 16937459, 3121)
	a = m.M
	e = -1
	goto c
}
func Fn7377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, e, c, f, b, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 19646544 {
		goto c
	}
	d = Fn2333(m, l1)
	a = m.M
	if d != 0 {
		c = d
		goto a
	}
	return 0
a:
	f = l0 + 72
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	return 19619644
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		c = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	c = l1
	goto a
}
func Fn7381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, d, e, f, l, n, c int32
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		d = 0
		e = Fn2345(m, l1)
		a = m.M
		if d <= e {
			f = l0 + 58
			l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			n = l&247 | e<<3&8
			*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(n)
			c = d
		} else {
			c = -1
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = Fn4454(m, j, 16926243, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn7461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, d, b, f, g, h, n, o, c, p, q, r, e, i, s, j int32
	var t, k int32
	l = m.G0
	d = l - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		h = l1
		goto b
	}
a:
	b = 0
	f = 1
	g = Fn4625(m, l1, l2, b, l3, 19892728, f, f, b, b, d+12)
	a = m.M
	if g == b {
		goto c
	}
	h = g
b:
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	o = m.G0
	c = o - 16
	m.G0 = c
	p = Fn1789(m, n, c+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		e = p
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, r, 16788227)
	a = m.M
	e = -1
d:
	m.G0 = c + 16
	if e != -1 {
		goto e
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if j == i {
		k = i
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = t
f:
	if k == 0 {
		goto g
	}
c:
	m.G0 = d + 16
	return 0
g:
	Fn9225(m, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9225(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, d, b, i, j, k, q, r, c, s, t, u, e, f, v, l int32
	var w, n, o, x, y, z, A, g, h int32
	p = m.G0
	d = p - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		k = l1
		goto d
	}
a:
	b = 0
	i = 1
	j = Fn4625(m, l1, l2, b, l3, 19892956, i, i, b, b, d+12)
	a = m.M
	if j == b {
		h = b
		goto b
	}
	k = j
d:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1789(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		e = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, u, 16788227)
	a = m.M
	e = -1
e:
	m.G0 = c + 16
	if e != -1 {
		o = e
		goto f
	}
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if l == f {
		n = f
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = w
g:
	if n != 0 {
		h = f
		goto b
	}
	o = -1
f:
	x = Fn4657(m)
	a = m.M
	y = Fn9266(m, o)
	a = m.M
	Fn4658(m, x)
	a = m.M
	if y != 0 {
		goto h
	}
	g = 19619644
c:
	h = g
b:
	m.G0 = d + 16
	return h
h:
	z = *(*int32)(unsafe.Add(a, _consts[136]))
	if z != 0 {
		g = 19697868
		goto c
	}
	A = Fn5817(m)
	a = m.M
	g = A
	goto c
}
func Fn7500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, u, v, w, b, x, y, z, c, n, A, o, B, p, C, D int32
	var d, E, F, G, h, q, H, r, I, s, i, J, e, f, g, j int32
	var K, L, N, k, t int32
	_ = N
	if l2 == 2 {
		goto c
	}
	l = 2
	u = Fn4626(m, 16903576, l2, l, l)
	a = m.M
	if u == 0 {
		return 0
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.G0
	b = w - 16
	m.G0 = b
	x = Fn1789(m, v, b+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		c = x
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, z, 16788227)
	a = m.M
	c = -1
d:
	m.G0 = b + 16
	if c != -1 {
		goto e
	}
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
f:
	if p != 0 {
		return 0
	}
e:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = m.G0
	d = D - 16
	m.G0 = d
	E = Fn1789(m, C, d+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		h = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, G, 16788227)
	a = m.M
	h = -1
g:
	m.G0 = d + 16
	if h != -1 {
		i = h
		goto a
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if r == q {
		s = q
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = I
h:
	if s == 0 {
		goto i
	}
	return 0
a:
	J = m.G0
	e = J - 32
	m.G0 = e
	if i == 0 {
	}
	f = 0
	g = Fn9165(m, c, 1, f)
	a = m.M
	if g < f {
		goto j
	}
	if i != 0 {
		goto k
	}
	j = g | 1
l:
	if j == g {
		k = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	K = Fn9165(m, c, 2, e)
	a = m.M
	if -1 < K {
		k = f
		goto b
	}
j:
	L = *(*int32)(unsafe.Add(a, _consts[135]))
	N = Fn4497(m, L)
	a = m.M
	k = -1
b:
	m.G0 = e + 32
	if k < 0 {
		goto m
	}
	t = 19619644
n:
	return t
i:
	i = -1
	goto a
k:
	j = g & 2147483646
	goto l
m:
	t = 0
	goto n
}
func Fn7517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, j, k, l, e, q, n, o, d, c, r, p, g int32
	var s, t int32
	_, _, _ = q, r, t
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+73))) = uint8(h)
	b = l0 + 72
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 0 {
		goto d
	}
	i = h
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if f != 0 {
		goto a
	}
	j = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	n = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if e == 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o&1 == 0 {
		goto c
	}
	d = o
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
b:
	if k == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, g)
	a = m.M
	s = Fn9163(m, k)
	a = m.M
	t = Fn9191(m, s)
	a = m.M
	if g != 0 {
		goto j
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = f
	goto e
a:
	return 19619644
f:
	n = l
	goto g
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = base.B2i32(c == d&255)
	if c == d&255 {
		goto l
	}
	p = c
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto k
l:
	p = 0
	goto m
j:
	Fn5299(m, g)
	a = m.M
	goto a
}
func Fn7518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, j, k, l, e, q, n, o, d, c, r, p, g int32
	var s, t int32
	_, _, _ = q, r, t
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+73))) = uint8(h)
	b = l0 + 72
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if f != 0 {
		goto d
	}
	i = h
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if f != 0 {
		goto a
	}
	j = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(e == 1)
	if e == 1 {
		goto f
	}
	n = e
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if e == 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if o&1 == 0 {
		goto c
	}
	d = o
h:
	if d&2 == 0 {
		goto i
	}
	Fn5157(m, b, 1905, b)
	a = m.M
b:
	if k == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, g)
	a = m.M
	s = Fn9163(m, k)
	a = m.M
	t = Fn9191(m, s)
	a = m.M
	if g != 0 {
		goto j
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = f
	goto e
a:
	return 19619644
f:
	n = l
	goto g
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = base.B2i32(c == d&255)
	if c == d&255 {
		goto l
	}
	p = c
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto k
l:
	p = 0
	goto m
j:
	Fn5299(m, g)
	a = m.M
	goto a
}
func Fn7524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, y, z, h, f, e, b, A, B, C, D, E, c, i, F, j int32
	var k, l, n, o, p, q, r, d, s, G, t, H, u, g, v, w int32
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if x == 0 {
		goto c
	}
h:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, z, 16803638)
	a = m.M
	return y
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if h == 0 {
		goto i
	}
	g = base.B2i32(h == 7)
d:
	if g != 0 {
		goto j
	}
	v = 19571624
k:
	w = v
l:
	return w
i:
	f = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if e == f {
		goto m
	}
	if 0&base.B2i32(e == 7) == 0 {
		goto n
	}
m:
	b = Fn7527(m, l0, l1, f)
	a = m.M
	if b != 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, _consts[137]))
	B = Fn4474(m, A)
	a = m.M
	if B != 0 {
		goto p
	}
	d = -1
a:
	if d != -1 {
		g = d
		goto d
	}
	s = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if t == s {
		u = s
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = H
q:
	if u != 0 {
		w = f
		goto l
	}
	g = -1
	goto d
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto e
	}
	Fn2323(m, b)
	a = m.M
e:
	d = -1
	goto a
r:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, c)
	a = m.M
	goto b
n:
	if e != 7 {
		goto s
	}
	d = 0
	goto a
o:
	C = Fn2902(m, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	c = Fn2349(m, b, E)
	a = m.M
	if c == 0 {
		goto b
	}
	i = Fn1790(m, c)
	a = m.M
	if i != -1 {
		goto t
	}
	F = Fn4469(m)
	a = m.M
	if F != 0 {
		goto r
	}
t:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto f
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto g
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	d = base.B2i32(i&61440 == 40960)
	goto a
p:
	Fn4479(m)
	a = m.M
	d = 0
	goto a
s:
	d = base.B2i32(e == 4)
	goto a
j:
	v = 19571608
	goto k
}
func Fn7545(m *base.Module) int32 {
	a := m.M
	var n, b, e, h, o, p, q, r, s, f, i, c, j, t, k, g int32
	var l, d, u, v, w, x, y int32
	_ = s
	n = 0
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	e = b + 12
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if h&16 == n {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = o & -17
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3732)))
	if r == p {
		goto b
	}
	s = Fn4575(m, b, -1, 0)
	a = m.M
b:
	if h&8 == 0 {
		goto d
	}
	f = 0
	i = b + 104
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	j = b + 12
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t & -9
	if c == f {
		d = f
		goto a
	}
	Fn4464(m, b, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = -1
		goto a
	}
	g = -1
	l = k + g
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = g
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = g
a:
	if !(0 <= d) {
		return -1
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	v = Fn5698(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[111]))
	if base.B2i32(v == w) == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[138]))
	if u != x {
		goto c
	}
	y = Fn7546(m, b)
	a = m.M
	if !(0 <= y) {
		return -1
	}
c:
	return 0
}
func Fn7622(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, b, i, e, j, k, l, n, o, p, c, f, q, r, g int32
	h = m.G0
	d = 16
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = 12
	j = *(*int32)(unsafe.Add(a, uint32(i+e)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k | l<<8
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	p = m.G0
	c = p - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	f = c + e
	Fn3245(m, f)
	a = m.M
	q = Fn3325(m, f, 17016588, b)
	a = m.M
	if -1 < q {
		r = Fn3264(m, c+12)
		a = m.M
		g = r
	} else {
		Fn3249(m, c+12)
		a = m.M
		g = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return g
}
func Fn7694(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, f, g, l, n, h, o, b, e, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 17032561
	g = Fn9540(m, f)
	a = m.M
	if -1 < g {
		h = 0
		o = Fn3308(m, f, g, 1, h, h)
		a = m.M
		b = o
	} else {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, n, 16876201)
		a = m.M
		b = l
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		e = Fn920(m, 19714620, c+8, -2147483646, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			d = e
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				d = e
			} else {
				Fn2323(m, b)
				a = m.M
				d = e
			}
		}
	} else {
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn7714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b, k, l int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		b = j
	} else {
		b = 19619644
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	l = Fn7583(m, h, g, f, d<<8|e<<16|c, b, k, 19898828)
	a = m.M
	return l
}
func Fn7744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, e, k, f, g, l, n, o, h, p, s, q, i, j int32
	var t, u, v, w, x, d int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	c = 19619644
	if l1 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 19900044 {
		d = c
		goto a
	}
	k = 19900044
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto d
	}
	g = e
e:
	if g != k {
		goto f
	}
	j = 1
c:
	if j != 0 {
		d = c
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16785627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4454(m, w, 16826161, b)
	a = m.M
	d = v
a:
	m.G0 = b + 16
	return d
b:
	j = i
	goto c
d:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if o < 1 {
		i = n
		goto b
	}
	h = f + 16
	p = o
g:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == k {
		goto h
	}
	q = p + -1
	if q == 0 {
		i = n
		goto b
	}
	h = h + 4
	p = q
	goto g
i:
	i = 0
	goto b
f:
	l = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if l != 0 {
		g = l
		goto e
	}
	goto i
h:
	j = 1
	goto c
}
func Fn7745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, o, n, f, g, p, q, r int32
	var s, t, u, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 19900044 {
		goto c
	}
	h = 19900044
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto d
	}
	d = b
e:
	if d != h {
		goto f
	}
	g = 1
b:
	if g == 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, q, 16897175)
		a = m.M
		return p
	}
c:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	if s == l0 {
		goto h
	}
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, u, 16882136)
	a = m.M
	return t
a:
	g = f
	goto b
d:
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if k < 1 {
		f = j
		goto a
	}
	e = c + 16
	l = k
i:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == h {
		goto j
	}
	n = l + -1
	if n == 0 {
		f = j
		goto a
	}
	e = e + 4
	l = n
	goto i
k:
	f = 0
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if i != 0 {
		d = i
		goto e
	}
	goto k
j:
	g = 1
	goto b
h:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = Fn7591(m, l1, v, 1)
	a = m.M
	return w
}
func Fn7753(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, p, b, i, q, r, s, t, u, v, e, j, w, x, y, z int32
	var A, B, f, k, C, D, E, F, G, H, g, I, l, J, K, c int32
	var n, L, N, o, h int32
	d = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	i = 4
	q = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&i != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if d < s {
			v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			e = v
		} else {
			t = 0
			u = *(*int32)(unsafe.Add(a, _consts[25]))
			Fn4467(m, u, 16906327)
			a = m.M
			e = t
		}
	} else {
		Fn4503(m, 16937735, 107)
		a = m.M
		e = 0
	}
	if e == 0 {
		h = d
	} else {
		j = 4
		w = *(*int32)(unsafe.Add(a, uint32(l0+j)))
		x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
		if x&j != 0 {
			y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if 1 < y {
				B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
				f = B
			} else {
				z = 0
				A = *(*int32)(unsafe.Add(a, _consts[25]))
				Fn4467(m, A, 16906327)
				a = m.M
				f = z
			}
		} else {
			Fn4503(m, 16937735, 107)
			a = m.M
			f = 0
		}
		if f == 0 {
			h = d
		} else {
			k = 4
			C = *(*int32)(unsafe.Add(a, uint32(l0+k)))
			D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
			if D&k != 0 {
				E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				if 2 < E {
					H = *(*int32)(unsafe.Add(a, uint32(l0+24)))
					g = H
				} else {
					F = 0
					G = *(*int32)(unsafe.Add(a, _consts[25]))
					Fn4467(m, G, 16906327)
					a = m.M
					g = F
				}
			} else {
				Fn4503(m, 16937735, 107)
				a = m.M
				g = 0
			}
			if g == 0 {
				h = d
			} else {
				I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				l = 12
				J = *(*int32)(unsafe.Add(a, uint32(I+l)))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(b))) = J
				K = m.G0
				c = K - 48
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
				n = c + l
				Fn3245(m, n)
				a = m.M
				L = Fn3325(m, n, 17017274, b)
				a = m.M
				if -1 < L {
					N = Fn3264(m, c+12)
					a = m.M
					o = N
				} else {
					Fn3249(m, c+12)
					a = m.M
					o = 0
				}
				m.G0 = c + 48
				h = o
			}
		}
	}
	m.G0 = b + 16
	return h
}
func Fn7857(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, g, e, q, h, i, r, s, t, j, u, v, k, b int32
	var l, n, w, o, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 32
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		if p != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn7866(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, z, i, j, A, B, C, k, D, E, l, b int32
	var n, o, F, p, q, f, r, G, s, H, t, I, J, u, K, L int32
	var v, w, x, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		i = z & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		A = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = A&3 | i
		B = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = B
		C = *(*int32)(unsafe.Add(a, _consts[9]))
		k = C + 3824
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = D + -1
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = E & 1
	}
	l = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(F+84)))
	q = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
	} else {
		r = -4
		G = *(*int32)(unsafe.Add(a, uint32(l0+r)))
		s = G & r
		*(*int32)(unsafe.Add(a, uint32(s))) = f
		H = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = H
		t = f + 4
		I = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = I&3 | s
		J = *(*int32)(unsafe.Add(a, _consts[9]))
		u = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[9]))
	v = L + 3752
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	}
	Fn2592(m, l0+(p<<17>>31-base.B2i32(p&24 != 0))<<3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
	} else {
		y = x + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = y
		if y != 0 {
		} else {
			Fn2323(m, c)
			a = m.M
		}
	}
	return
}
func Fn7875(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn7905(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, i, d, a, e, j, g, h, c int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	a = Fn920(m, 19719700, d+12, -2147483647, f)
	b = m.M
	if a == f {
		c = f
	} else {
		e = 0
		j = Fn501(m, a)
		b = m.M
		if j <= e {
			g = *(*int32)(unsafe.Add(b, uint32(a)))
			if 1073741823 < g {
				c = e
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(b, uint32(a))) = h
				if h != 0 {
					c = e
				} else {
					Fn2323(m, a)
					b = m.M
					c = e
				}
			}
		} else {
			c = a
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, r, s, b, t, u, v, c, g, w, h, x, i, d, y int32
	var z, A, B, C, D, j, k, l, E, F, G, H, n, o int32
	var I, p, e int64
	if uint32(l2+-1) < 2 {
		goto c
	}
	q = Fn4626(m, 16871537, l2, 1, 2)
	a = m.M
	if q == 0 {
		return 0
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		d = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = m.G0
	b = s - 16
	m.G0 = b
	t = Fn1789(m, r, b+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		c = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, v, 16788227)
	a = m.M
	c = -1
d:
	m.G0 = b + 16
	if c != -1 {
		d = c
		goto a
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if h == g {
		i = g
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = x
e:
	if i == 0 {
		d = -1
		goto a
	}
	return 0
a:
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < y) {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, A, 16902160)
		a = m.M
		return z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto f
	}
	p = 0
g:
	D = Fn4657(m)
	a = m.M
	e = Fn9183(m, B, p, d)
	a = m.M
	Fn4658(m, D)
	a = m.M
	j = l0 + 12
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k&32 == 0 {
		goto h
	}
	if -1 < e {
		goto i
	}
	l = 0
j:
	E = k&207 | l
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
h:
	if -1 < e {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[135]))
	G = Fn4497(m, F)
	a = m.M
	o = G
l:
	return o
b:
	o = n
	goto l
f:
	I = Fn1813(m, f)
	a = m.M
	C = Fn4469(m)
	a = m.M
	if C != 0 {
		n = 0
		goto b
	}
	p = I
	goto g
i:
	l = 16
	goto j
k:
	H = Fn1811(m, e)
	a = m.M
	n = H
	goto b
}
func Fn7944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, C, D, j, E, e, k, s, t, u, v, F, l, G, H, I int32
	var f, g, J, K, c, L, w, h, n, x, y, o, i, p, d int32
	var N, b, z, A, q, B int64
	_, _ = H, L
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < r) {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4467(m, D, 16902160)
		a = m.M
		return C
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, j)
	a = m.M
	E = m.G0
	e = E - 16
	m.G0 = e
	k = Fn9212(m, r, e+8)
	a = m.M
	if k == 0 {
		goto b
	}
	if k == 76 {
		goto c
	}
	s = k
d:
	*(*int32)(unsafe.Add(a, _consts[23])) = s
	b = -1
e:
	m.G0 = e + 16
	if j != 0 {
		goto f
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = *(*int64)(unsafe.Add(a, uint32(e)+8))
	b = N
	goto e
c:
	s = 70
	goto d
g:
	t = l0 + 12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if u&32 == 0 {
		goto h
	}
	if -1 < b {
		goto i
	}
	v = 0
j:
	F = u&207 | v
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(F)
h:
	if -1 < b {
		goto k
	}
	l = 0
	G = *(*int32)(unsafe.Add(a, _consts[135]))
	H = Fn4495(m, G, l, l)
	a = m.M
	return l
f:
	Fn5299(m, j)
	a = m.M
	goto g
i:
	v = 16
	goto j
k:
	if 1029 < uint64(b+5) {
		goto l
	}
	d = base.I32_wrap_i64(b)<<4 + 19674560
a:
	return d
l:
	if 2147483646 < uint64(b+1073741823) {
		goto m
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	if g == I {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = K + -1
	Fn2386(m, g)
	a = m.M
	h = g
o:
	n = base.I32_wrap_i64(b)
	x = n >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = n ^ x - x
	y = 8
	*(*int32)(unsafe.Add(a, uint32(h+y))) = int32(uint32(n)>>30)&2 | y
	d = h
	goto a
m:
	z = b >> 63
	A = b ^ z - z
	if uint64(A) < 1152921504606846976 {
		goto p
	}
	o = 3
q:
	i = Fn1781(m, o)
	a = m.M
	if i != 0 {
		goto r
	}
	d = 0
	goto a
n:
	c = Fn2589(m, 16)
	a = m.M
	if c == 0 {
		L = Fn4493(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	w = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = w + 1
s:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	h = c
	goto o
r:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	p = i + 12
	q = A
t:
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_wrap_i64(q) & 1073741823
	B = int64(uint64(q) >> 30)
	if B != 0 {
		p = p + 4
		q = B
		goto t
	}
	d = i
	goto a
p:
	o = 2
	goto q
}
func Fn7952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, f, n, o, p, c, q, r, b, g, h, s, t, d, u int32
	var i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if l&61440 != 8192 {
		k = 19571624
		goto b
	}
c:
	f = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < n {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, p, 16902160)
	a = m.M
	return o
b:
	return k
d:
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn5281(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = m.G0
	b = r - 32
	m.G0 = b
	g = Fn9199(m, q, b+8)
	a = m.M
	if g != 0 {
		d = g
		goto a
	}
	h = 59
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 2 {
		d = h
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if t&36 != 0 {
		d = h
		goto a
	}
	i = 1
e:
	m.G0 = b + 32
	if c != 0 {
		goto f
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = d
	i = u
	goto e
g:
	if i != 0 {
		goto h
	}
	j = 19571624
i:
	k = j
	goto b
f:
	Fn5299(m, c)
	a = m.M
	goto g
h:
	j = 19571608
	goto i
}
func Fn7960(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, j, g, c, h, i int32
	d = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j != 0 {
	} else {
		g = l0 + 8
		c = *(*int32)(unsafe.Add(a, uint32(g)))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(g))) = 0
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
				} else {
					Fn2323(m, c)
					a = m.M
				}
			}
		}
	}
	return 0
}
func Fn7990(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8005(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, b, f, g, h, c, i, j int32
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = d
	e = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	h = l0 + 112
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(h))) = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, n, g, o, b, p, c, d, h, i, e, j, q, k int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f < l {
		b = 0
		p = m.G0
		c = p - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
		d = Fn920(m, 19712252, c+12, -2147483647, b)
		a = m.M
		if d != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < h {
				e = b
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = i
				if i != 0 {
					e = b
				} else {
					Fn2323(m, d)
					a = m.M
					e = b
				}
			}
		} else {
			e = -1
		}
		m.G0 = c + 16
		if e < 0 {
			k = f
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0+12))) = 4294967296
			j = l0 + 8
			q = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = 0
			k = q
		}
		return k
	}
	n = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o == n {
		Fn4467(m, g, 16798682)
		a = m.M
		return 0
	}
	Fn4467(m, g, 16930740)
	a = m.M
	return 0
}
func Fn8048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 19719520
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 19718636
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 19719548
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 19719636
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 19719668
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		f = 19724252
		b = Fn2349(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn900(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4466(m, c, t, 16900965)
					a = m.M
					d = s
				}
			} else {
				p = Fn907(m, c, b)
				a = m.M
				d = p
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, k, 16798682)
	a = m.M
	return j
}
func Fn8054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
		d = 19712252
		b = Fn2349(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn907(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, h, 16798682)
	a = m.M
	return g
}
func Fn8055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		d = 19719576
		b = Fn2349(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn907(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, h, 16798682)
	a = m.M
	return g
}
func Fn8056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
		d = 19724220
		b = Fn2349(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn907(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2323(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4458(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, h, 16798682)
	a = m.M
	return g
}
func Fn8073(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8173(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, p, h, i, q, r, s, j, t, u, c, k int32
	var l, v, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8221(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, p, h, i, q, r, s, j, t, u, c, k int32
	var l, v, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8239(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, p, h, i, q, r, s, j, t, u, c, k int32
	var l, v, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		h = p & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		q = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
		r = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		s = *(*int32)(unsafe.Add(a, _consts[9]))
		j = s + 3824
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		if o != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, d, G, H, I, t, l, J, K, L, g, N, u, O int32
	var P, n, o, v, p, Q, w, R, x, b, S, h, i, T, U, e int32
	var V, y, j, z, A, c, W, B, C, q, r, D, f, s int32
	_, _ = V, W
	if uint32(l2) < 2 {
		goto e
	}
	k = 0
	E = Fn4626(m, 16786708, l2, k, 1)
	a = m.M
	if E == k {
		s = k
		goto c
	}
e:
	if l2 < 1 {
		d = 0
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = F
f:
	if d != 0 {
		goto g
	}
	o = 0
h:
	if o < 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+o<<3+40)))
	if v != -1 {
		b = v
		goto j
	}
i:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if w == p {
		x = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = R
k:
	if x != 0 {
		s = p
		goto c
	}
	b = -1
j:
	if 1029 < uint32(b+5) {
		goto l
	}
	f = b<<4 + 19674560
a:
	s = f
c:
	return s
g:
	G = Fn575(m, d)
	a = m.M
	if G == 0 {
		goto m
	}
	H = Fn507(m, d, 0)
	a = m.M
	g = H
n:
	if g < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if g < N {
		n = g
		goto d
	}
b:
	u = -1
	O = Fn4469(m)
	a = m.M
	if O != 0 {
		n = u
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, P, 16849013)
	a = m.M
	n = u
d:
	o = n
	goto h
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if t == 0 {
		goto b
	}
	l = Fn1956(m, t, d)
	a = m.M
	if l == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		goto b
	}
	L = Fn1792(m, l)
	a = m.M
	g = L
	goto n
l:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if i == S {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = U + -1
	Fn2386(m, i)
	a = m.M
	j = i
q:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(j+A))) = int32(uint32(b)>>30)&2 | A
	f = j
	goto a
o:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto r
	}
	W = Fn4493(m)
	a = m.M
	f = 0
	goto a
p:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y + 1
s:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
r:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = C + 1
t:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	q = c + 12
	r = b ^ B - B
u:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	D = int32(uint32(r) >> 30)
	if D != 0 {
		q = q + 4
		r = D
		goto u
	}
	f = c
	goto a
}
func Fn8329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, d, G, H, I, t, l, J, K, L, g, N, u, O int32
	var P, n, o, v, p, Q, w, R, x, b, S, h, i, T, U, e int32
	var V, y, j, z, A, c, W, B, C, q, r, D, f, s int32
	_, _ = V, W
	if uint32(l2) < 2 {
		goto e
	}
	k = 0
	E = Fn4626(m, 16921673, l2, k, 1)
	a = m.M
	if E == k {
		s = k
		goto c
	}
e:
	if l2 < 1 {
		d = 0
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = F
f:
	if d != 0 {
		goto g
	}
	o = 0
h:
	if o < 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+o<<3+44)))
	if v != -1 {
		b = v
		goto j
	}
i:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if w == p {
		x = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = R
k:
	if x != 0 {
		s = p
		goto c
	}
	b = -1
j:
	if 1029 < uint32(b+5) {
		goto l
	}
	f = b<<4 + 19674560
a:
	s = f
c:
	return s
g:
	G = Fn575(m, d)
	a = m.M
	if G == 0 {
		goto m
	}
	H = Fn507(m, d, 0)
	a = m.M
	g = H
n:
	if g < 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if g < N {
		n = g
		goto d
	}
b:
	u = -1
	O = Fn4469(m)
	a = m.M
	if O != 0 {
		n = u
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[25]))
	Fn4467(m, P, 16849013)
	a = m.M
	n = u
d:
	o = n
	goto h
m:
	I = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if t == 0 {
		goto b
	}
	l = Fn1956(m, t, d)
	a = m.M
	if l == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		goto b
	}
	L = Fn1792(m, l)
	a = m.M
	g = L
	goto n
l:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if i == S {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[28]))) = U + -1
	Fn2386(m, i)
	a = m.M
	j = i
q:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(j+A))) = int32(uint32(b)>>30)&2 | A
	f = j
	goto a
o:
	c = Fn2589(m, 20)
	a = m.M
	if c != 0 {
		goto r
	}
	W = Fn4493(m)
	a = m.M
	f = 0
	goto a
p:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y + 1
s:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
r:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19610276
	C = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = C + 1
t:
	Fn2386(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	q = c + 12
	r = b ^ B - B
u:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	D = int32(uint32(r) >> 30)
	if D != 0 {
		q = q + 4
		r = D
		goto u
	}
	f = c
	goto a
}
func Fn8362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, j, b, u, e, k, v, w, x, y, z, A, l, h, B, f int32
	var n, d, o, C, D, p, E, F, q, g, r, G, H, s, I, J int32
	var c, K, L, i int32
	_ = J
	t = m.G0
	j = 16
	b = t - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	u = m.G0
	e = u - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	k = 4
	v = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&k != 0 {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, y, 16900702)
	a = m.M
	l = x
f:
	m.G0 = e + 16
	if l != 0 {
		goto g
	}
	i = 0
d:
	m.G0 = b + 16
	return i
g:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = m.G0
	f = B - 16
	m.G0 = f
	if 4294967232 <= uint32(h+-65) {
		goto h
	}
	c = -1
a:
	m.G0 = f + 16
	if c != 0 {
		goto i
	}
	i = 19619644
	goto d
e:
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	A = Fn4600(m, l1, l1+16, z, 16866260, e+12, 0)
	a = m.M
	l = A
	goto f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4467(m, L, 16906531)
	a = m.M
	i = K
	goto d
h:
	n = h << 3
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	if d == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[145]))
	if o == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C != 19610276 {
		goto b
	}
	D = Fn2344(m, d, o, 2)
	a = m.M
	if D == 1 {
		c = 0
		goto a
	}
b:
	if d == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[146]))
	if p == 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if E != 19610276 {
		goto c
	}
	F = Fn2344(m, d, p, 2)
	a = m.M
	if F == 1 {
		c = 0
		goto a
	}
c:
	q = 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))) = q
	*(*int32)(unsafe.Add(a, _consts[142])) = q
	Fn4659(m)
	a = m.M
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[143]))
	if r == -1 {
		c = g
		goto a
	}
	G = Fn5336(m)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(h)
	H = Fn5844(m, r, f+15, 1)
	a = m.M
	if -1 < H {
		c = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[23]))
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	if I != 0 {
		goto j
	}
	if s == 6 {
		c = g
		goto a
	}
j:
	J = Fn4660(m, G, 3499, s, 1)
	a = m.M
	c = g
	goto a
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, n, g, c, o, d, h, p, e, i, q, r, j int32
	var k, s, t int64
	_ = q
	f = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	n = m.G0
	g = 16
	c = n - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	o = Fn4600(m, l1, f, f, 16892342, c+12, 1)
	a = m.M
	m.G0 = c + g
	if o != 0 {
		d = l0 + 8
		k = Fn5697(m)
		a = m.M
		s = *(*int64)(unsafe.Add(a, uint32(l0+16)))
		if k != s {
			e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
			if e != 0 {
				i = e
			} else {
				i = 1
			}
			*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(i)
			if e == 0 {
			} else {
				q = Fn5057(m, d, -1, 1)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0+16))) = k
		} else {
			h = l0 + 24
			p = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
		}
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0+16))) = t
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = r + -1
		j = 19619644
	} else {
		j = 0
	}
	m.G0 = b + 32
	return j
}
func Fn8428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, b, y, d, l, z, A, B, C, D, E, n, F, o, h, G int32
	var e, H, p, q, r, i, I, J, K, L, f, j, N, O, g, P int32
	var s, c, t, k int32
	var u, v, w, Q, R int64
	_ = J
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	l = 4
	z = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&l != 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, C, 16900702)
	a = m.M
	n = B
d:
	m.G0 = d + 16
	if n != 0 {
		goto e
	}
	k = 0
a:
	m.G0 = b + 32
	return k
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = 8
	h = b + o
	G = m.G0
	e = G - 16
	m.G0 = e
	H = *(*int32)(unsafe.Add(a, uint32(F)))
	p = Fn9194(m, H, e+o)
	a = m.M
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = p
	r = -1
g:
	m.G0 = e + 16
	if r == 0 {
		goto h
	}
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[135]))
	J = Fn4495(m, I, i, i)
	a = m.M
	k = i
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = Fn4600(m, l1, l1+16, D, 16818401, d+12, 0)
	a = m.M
	n = E
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	L = 0
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	if j == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = O + -1
	c = j
b:
	Fn2386(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(K), float64(1e-09)), base.F64_convert_i64_s(R))
	t = c
j:
	k = t
	goto a
f:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	u = *(*int64)(unsafe.Add(a, uint32(e)+8))
	v = 1000000000
	w = base.I64_div_u_s(u, v)
	*(*int64)(unsafe.Add(a, uint32(h))) = w
	Q = u - w*v
	*(*uint32)(unsafe.Add(a, uint32(h)+8)) = uint32(Q)
	r = q
	goto g
i:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		P = Fn4493(m)
		a = m.M
		t = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19603868
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = s + 1
	c = g
	goto b
}
func Fn8429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, b, j, c, f, k, l, n, o, p, q, g, d, r, s int32
	var h int32
	_ = s
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G0
	c = j - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	f = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if l&f != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		q = Fn4600(m, l1, l1+16, p, 16923176, c+12, 0)
		a = m.M
		g = q
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4467(m, o, 16900702)
		a = m.M
		g = n
	}
	m.G0 = c + 16
	if g != 0 {
		d = 0
		*(*int32)(unsafe.Add(a, _consts[23])) = 58
		r = *(*int32)(unsafe.Add(a, _consts[135]))
		s = Fn4495(m, r, d, d)
		a = m.M
		h = d
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, q, r, s, k, Q, R, S, T, U, V, W, l int64
	var X, t, b, Y, Z, d, u, aa, ab, ac, ad, v, w, x, y, h int32
	var ae, z, af, ag, A, ah, B, C, ai, D, aj, ak, al, am, E, F int32
	var G, an, ao, f, ap, c, H, I, J, aq, K, ar, L, N, as, at int32
	var au, av, aw, i, n, ax, ay, j, az, O, g, P, o int32
	e = 0
	X = m.G0
	t = 48
	b = X - t
	m.G0 = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Z = m.G0
	d = Z - t
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	u = 4
	aa = *(*int32)(unsafe.Add(a, uint32(l1+u)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&u != 0 {
		goto f
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4467(m, ad, 16927943)
	a = m.M
	f = ac
a:
	m.G0 = d + 48
	if f != 0 {
		goto g
	}
	o = 0
b:
	m.G0 = b + 48
	return o
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	p = 0
	ap = m.G0
	c = ap - 64
	m.G0 = c
	q = Fn9380(m, b)
	a = m.M
	H = c + 48
	I = c + 52
	J = c + 56
	Fn9375(m, q, 1, H, I, c+12, J)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+48))
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ar == L {
		goto h
	}
	r = base.I64_extend_i32_s(aq - K)
i:
	if L < 0 {
		goto j
	}
	s = r
k:
	k = q - (s + base.I64_extend_i32_s(K))
	N = 0
	Fn9375(m, k, N, H, I, c+12, J)
	a = m.M
	Q = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	as = Fn9373(m, k+Q, c+16)
	a = m.M
	if as < N {
		goto l
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	l = k
m:
	m.G0 = c + 64
	if l != -1 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if at != -1 {
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, av, 16906377)
	a = m.M
	o = au
	goto b
f:
	v = 32
	*(*int32)(unsafe.Add(a, uint32(d+v))) = b + v
	w = 28
	*(*int32)(unsafe.Add(a, uint32(d+w))) = b + w
	x = 24
	*(*int32)(unsafe.Add(a, uint32(d+x))) = b + x
	*(*int32)(unsafe.Add(a, uint32(d+20))) = b
	y = 16
	*(*int32)(unsafe.Add(a, uint32(d+y))) = b + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b + y
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 44
	h = 0
	ae = Fn4602(m, l1, 16789200, d)
	a = m.M
	if ae == h {
		f = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if !(-2147481749 < z) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ag, 16906565)
		a = m.M
		f = af
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = z + -1900
	A = b + 16
	ah = *(*int32)(unsafe.Add(a, uint32(A)))
	B = -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ah + B
	C = b + 28
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + B
	D = b + 24
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	ak = base.I32_rem_s(aj+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if al != am {
		goto d
	}
	E = Fn2764(m, l1, 9)
	a = m.M
	if E == 19619644 {
		goto n
	}
	F = Fn3381(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+40))) = F
	if F == 0 {
		f = h
		goto a
	}
n:
	G = Fn2764(m, l1, 10)
	a = m.M
	if G == 19619644 {
		goto d
	}
	an = Fn1790(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	ao = Fn4469(m)
	a = m.M
	if ao != 0 {
		f = h
		goto a
	}
d:
	f = 1
	goto a
c:
	aw = 0
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	if n == aw {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149]))) = ay + -1
	g = n
e:
	Fn2386(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(g+8))) = base.F64_convert_i64_s(l)
	P = g
p:
	o = P
	goto b
h:
	r = p
	goto i
j:
	s = p
	goto k
l:
	*(*int32)(unsafe.Add(a, _consts[23])) = 61
	l = -1
	goto m
o:
	j = Fn2589(m, 16)
	a = m.M
	if j == 0 {
		az = Fn4493(m)
		a = m.M
		P = az
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 19603868
	O = *(*int32)(unsafe.Add(a, _consts[148]))
	if 1073741823 < O {
		g = j
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[148])) = O + 1
	g = j
	goto e
}
func Fn8473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, b, k, B, C, l, D, n, E, o, F, p, g, q, r int32
	var G, d, i, H, I, J, K, s, t, e, L, u, N, v, j, w int32
	var x, O, c, y, z, f int32
	_ = N
	h = 0
	if l0 == h {
		f = h
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A == 0 {
		f = h
		goto a
	}
	b = Fn3633(m, 19649256, l1, 0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if l == k {
		n = k
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = D
g:
	E = Fn4470(m, n, B)
	a = m.M
	if E != 0 {
		goto h
	}
	return -1
a:
	return f
f:
	G = m.G0
	d = G - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19634640 {
		goto c
	}
	if i == 19635216 {
		goto c
	}
	H = Fn2866(m, i, 19634640)
	a = m.M
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = Fn2866(m, I, 19635216)
	a = m.M
	if J != 0 {
		goto c
	}
	Fn4503(m, 16937459, 3069)
	a = m.M
	c = -1
b:
	m.G0 = d + 16
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		f = c
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		f = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	f = c
	goto a
h:
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	p = F + 88
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = o
	if g == o {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	return 0
c:
	K = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if K != 19646544 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if s != -1 {
		x = s
		goto e
	}
i:
	t = Fn2347(m, b)
	a = m.M
	if t != -1 {
		x = t
		goto e
	}
	e = Fn4477(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if L == u {
		goto j
	}
	Fn4456(m, e)
	a = m.M
	c = -1
	goto b
e:
	O = Fn2663(m, l0, b, x, d+12)
	a = m.M
	c = O
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	N = Fn4454(m, u, 17017394, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		c = -1
		goto b
	}
	j = -1
	w = v + j
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		c = j
		goto b
	}
	Fn2323(m, e)
	a = m.M
	c = j
	goto b
}
func Fn8476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, b, j, e, f, g, h, d int32
	var k int64
	c = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	e = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		d = c
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	h = 8
	*(*int64)(unsafe.Add(a, uint32(b+h))) = 0
	k = *(*int64)(unsafe.Add(a, uint32(e+h)))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = k
	d = b
	goto a
}
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, f, l, n, g, h, i, j, k, e int32
	c = 19619644
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == c {
		e = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d < 1 {
		e = c
		goto a
	}
	if 1073741823 < uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
d:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f == 19634640 {
		goto b
	}
	l = Fn2866(m, f, 19634640)
	a = m.M
	if l != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3086)
	a = m.M
	g = -1
e:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	j = 0
	if g < j {
		goto f
	}
	k = 19619644
g:
	e = k
a:
	return e
b:
	n = Fn2689(m, b, l1)
	a = m.M
	g = n
	goto e
f:
	k = j
	goto g
}
func Fn8501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, n, g, h, i, j, k, f, o, b, d, p, q, r, e int32
	var s int64
	l = m.G0
	c = l - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int64)(unsafe.Add(a, uint32(l0+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = 20
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if i != 0 {
		j = i
	} else {
		j = 19619644
	}
	*(*int32)(unsafe.Add(a, uint32(c+h))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	k = 17017987
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn5126(m, k, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn5128(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn5127(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 19619644
		}
	}
	m.G0 = b + 16
	m.G0 = c + 32
	return e
}
func Fn8521(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8616(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8627(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, k, c int32
	var l, n, w, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	k = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2323(m, c)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8645(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 16384 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 8192 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 24576 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 32768 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 4096 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 40960 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, q, d, R, S, f, r, g, s, h, T, t int32
	var u, U, i, v, c, V, W, w, x, b, X, Y, Z, y, e, aa int32
	var ab, j, z, k, A, l, ac, B, C, ad, n, D, E, F, o, ae int32
	var af, ag, p, ah, G, ai, H, I, J, K int32
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+84)))
	if N&16777216 == 0 {
		goto h
	}
	if l1 != 0 {
		goto i
	}
	Fn4503(m, 16937622, 763)
	a = m.M
a:
	i = -1
c:
	v = i
j:
	o = v
k:
	if o != -1 {
		I = o
		goto l
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	ag = *(*int32)(unsafe.Add(a, uint32(af+88)))
	if ag != ae {
	}
m:
	p = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if G == p {
		H = p
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ai
n:
	if H != 0 {
		K = p
		goto o
	}
	I = -1
l:
	if I&61440 == 49152 {
		goto p
	}
	J = 19571624
q:
	K = J
o:
	return K
h:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
d:
	if b == 0 {
		goto m
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	n = -1
e:
	D = n
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto f
	}
	Fn2323(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Q, 16928100)
		a = m.M
		goto a
	}
	q = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if !(uint32(q) < uint32(d&-5)) {
		R = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		v = R * (1 - d&3)
		goto j
	}
	if d&3 == 2 {
		S = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, S, 16788142)
		a = m.M
		goto a
	}
	f = int32(uint32(d) >> 3)
	r = *(*int32)(unsafe.Add(a, uint32(l1+f<<2+8)))
	if uint32(d) < 16 {
		i = r
		goto c
	}
	g = f<<2 + l1 + 4
	s = f + -1
	h = r
u:
	if 3 < uint32(h) {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	t = T | h<<30
	u = s + -1
	if 0 < u {
		g = g + -4
		s = u
		h = t
		goto u
	}
	i = t
	goto c
v:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, U, 16876634)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 19610276 {
		b = c
		goto d
	}
	W = Fn1783(m, c)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, Z, 16928100)
		a = m.M
		goto b
	}
	y = 8
	e = *(*int32)(unsafe.Add(a, uint32(b+y)))
	if !(uint32(y) < uint32(e&-5)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		D = aa * (1 - e&3)
		goto t
	}
	if e&3 == 2 {
		ab = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ab, 16788142)
		a = m.M
		goto b
	}
	j = int32(uint32(e) >> 3)
	z = *(*int32)(unsafe.Add(a, uint32(b+j<<2+8)))
	if uint32(e) < 16 {
		n = z
		goto e
	}
	k = j<<2 + b + 4
	A = j + -1
	l = z
w:
	if 3 < uint32(l) {
		goto x
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	B = ac | l<<30
	C = A + -1
	if 0 < C {
		k = k + -4
		A = C
		l = B
		goto w
	}
	n = B
	goto e
x:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ad, 16876634)
	a = m.M
	goto b
p:
	J = 19571608
	goto q
}
func Fn8655(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, aa, ab, ac, z, e, ad, ae, n, A, o, B, p, af, C int32
	var D, ag, q, E, c, ah, ai, F, G, b, aj, ak, al, H, f, am int32
	var an, r, I, s, J, t, ao, K, L, ap, u, N, O, P, v, aq int32
	var ar, as, w, at, Q, au, R, S, g, av, j, k, aw, ax, h, ay int32
	var T, l, U, d, az, V, x, y, W, i, X int32
	_, _ = ay, az
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&16777216 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	q = -1
d:
	E = q
k:
	v = E
l:
	if v != -1 {
		S = v
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if as != aq {
	}
n:
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if Q == w {
		R = w
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = au
o:
	if R != 0 {
		X = w
		goto p
	}
	S = -1
m:
	g = S & 4095
	if 1024 < uint32(g) {
		goto q
	}
	i = g<<4 + 19674560
a:
	X = i
p:
	return X
i:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
e:
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
c:
	u = -1
f:
	N = u
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	v = N
	goto l
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ac, 16928100)
		a = m.M
		goto b
	}
	z = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if !(uint32(z) < uint32(e&-5)) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		E = ad * (1 - e&3)
		goto k
	}
	if e&3 == 2 {
		ae = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ae, 16788142)
		a = m.M
		goto b
	}
	n = int32(uint32(e) >> 3)
	A = *(*int32)(unsafe.Add(a, uint32(l1+n<<2+8)))
	if uint32(e) < 16 {
		q = A
		goto d
	}
	o = n<<2 + l1 + 4
	B = n + -1
	p = A
u:
	if 3 < uint32(p) {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af | p<<30
	D = B + -1
	if 0 < D {
		o = o + -4
		B = D
		p = C
		goto u
	}
	q = C
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ag, 16876634)
	a = m.M
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ah == 19610276 {
		b = c
		goto e
	}
	ai = Fn1783(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	b = ai
	goto e
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&1 == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, al, 16928100)
		a = m.M
		goto c
	}
	H = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if !(uint32(H) < uint32(f&-5)) {
		am = *(*int32)(unsafe.Add(a, uint32(b+12)))
		N = am * (1 - f&3)
		goto t
	}
	if f&3 == 2 {
		an = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, an, 16788142)
		a = m.M
		goto c
	}
	r = int32(uint32(f) >> 3)
	I = *(*int32)(unsafe.Add(a, uint32(b+r<<2+8)))
	if uint32(f) < 16 {
		u = I
		goto f
	}
	s = r<<2 + b + 4
	J = r + -1
	t = I
w:
	if 3 < uint32(t) {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	K = ao | t<<30
	L = J + -1
	if 0 < L {
		s = s + -4
		J = L
		t = K
		goto w
	}
	u = K
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ap, 16876634)
	a = m.M
	goto c
q:
	if 1073741823 < uint32(g) {
		goto y
	}
	av = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == av {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = ax + -1
	Fn2386(m, k)
	a = m.M
	l = k
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = g
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l+U))) = U
	i = l
	goto a
y:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto B
	}
	az = Fn4493(m)
	a = m.M
	i = 0
	goto a
z:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ay = Fn4493(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = T + 1
C:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = V + 1
D:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	x = g
	y = d + 12
E:
	*(*int32)(unsafe.Add(a, uint32(y))) = x & 1073741823
	W = int32(uint32(x) >> 30)
	if W != 0 {
		x = W
		y = y + 4
		goto E
	}
	i = d
	goto a
}
func Fn8656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, Z, aa, ab, ac, z, e, ad, ae, n, A, o, B, p, af, C int32
	var D, ag, q, E, c, ah, ai, F, G, b, aj, ak, al, H, f, am int32
	var an, r, I, s, J, t, ao, K, L, ap, u, N, O, P, v, aq int32
	var ar, as, w, at, Q, au, R, S, g, av, j, k, aw, ax, h, ay int32
	var T, l, U, d, az, V, x, y, W, i, X int32
	_, _ = ay, az
	Y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+84)))
	if Z&16777216 == 0 {
		goto i
	}
	if l1 != 0 {
		goto j
	}
	Fn4503(m, 16937622, 763)
	a = m.M
b:
	q = -1
d:
	E = q
k:
	v = E
l:
	if v != -1 {
		S = v
		goto m
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[4]))
	as = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if as != aq {
	}
n:
	w = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	Q = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if Q == w {
		R = w
		goto o
	}
	au = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = au
o:
	if R != 0 {
		X = w
		goto p
	}
	S = -1
m:
	g = S & 61440
	if 1024 < uint32(g) {
		goto q
	}
	i = g<<4 + 19674560
a:
	X = i
p:
	return X
i:
	c = Fn509(m, l1)
	a = m.M
	if c != 0 {
		goto r
	}
	b = 0
e:
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto s
	}
	Fn4503(m, 16937622, 763)
	a = m.M
c:
	u = -1
f:
	N = u
t:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		goto g
	}
	Fn2323(m, b)
	a = m.M
g:
	v = N
	goto l
j:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&1 == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, ac, 16928100)
		a = m.M
		goto b
	}
	z = 8
	e = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	if !(uint32(z) < uint32(e&-5)) {
		ad = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		E = ad * (1 - e&3)
		goto k
	}
	if e&3 == 2 {
		ae = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ae, 16788142)
		a = m.M
		goto b
	}
	n = int32(uint32(e) >> 3)
	A = *(*int32)(unsafe.Add(a, uint32(l1+n<<2+8)))
	if uint32(e) < 16 {
		q = A
		goto d
	}
	o = n<<2 + l1 + 4
	B = n + -1
	p = A
u:
	if 3 < uint32(p) {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)))
	C = af | p<<30
	D = B + -1
	if 0 < D {
		o = o + -4
		B = D
		p = C
		goto u
	}
	q = C
	goto d
v:
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ag, 16876634)
	a = m.M
	goto b
r:
	ah = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ah == 19610276 {
		b = c
		goto e
	}
	ai = Fn1783(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto h
	}
	Fn2323(m, c)
	a = m.M
h:
	b = ai
	goto e
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&1 == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4467(m, al, 16928100)
		a = m.M
		goto c
	}
	H = 8
	f = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if !(uint32(H) < uint32(f&-5)) {
		am = *(*int32)(unsafe.Add(a, uint32(b+12)))
		N = am * (1 - f&3)
		goto t
	}
	if f&3 == 2 {
		an = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, an, 16788142)
		a = m.M
		goto c
	}
	r = int32(uint32(f) >> 3)
	I = *(*int32)(unsafe.Add(a, uint32(b+r<<2+8)))
	if uint32(f) < 16 {
		u = I
		goto f
	}
	s = r<<2 + b + 4
	J = r + -1
	t = I
w:
	if 3 < uint32(t) {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	K = ao | t<<30
	L = J + -1
	if 0 < L {
		s = s + -4
		J = L
		t = K
		goto w
	}
	u = K
	goto f
x:
	ap = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ap, 16876634)
	a = m.M
	goto c
q:
	if 1073741823 < uint32(g) {
		goto y
	}
	av = 0
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == av {
		goto z
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = ax + -1
	Fn2386(m, k)
	a = m.M
	l = k
A:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = g
	U = 8
	*(*int32)(unsafe.Add(a, uint32(l+U))) = U
	i = l
	goto a
y:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto B
	}
	az = Fn4493(m)
	a = m.M
	i = 0
	goto a
z:
	h = Fn2589(m, 16)
	a = m.M
	if h == 0 {
		ay = Fn4493(m)
		a = m.M
		i = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 19610276
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = T + 1
C:
	Fn2386(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto A
B:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = V + 1
D:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	x = g
	y = d + 12
E:
	*(*int32)(unsafe.Add(a, uint32(y))) = x & 1073741823
	W = int32(uint32(x) >> 30)
	if W != 0 {
		x = W
		y = y + 4
		goto E
	}
	i = d
	goto a
}
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, d, e, b, i, f, g int32
	if l2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if h == 0 {
		goto b
	}
	c = Fn3305(m, l2, -1)
	a = m.M
	if c != 0 {
		b = c
		goto a
	}
	return 0
a:
	i = Fn2031(m, l0, l1, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	return base.B2i32(i == 0)
b:
	d = 19619644
	e = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < e {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = e + 1
	b = d
	goto a
}
func Fn8672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, u, b, V, j, v, W, X, Y, Z, aa, ab, w, k, p, c int32
	var x, y, z, q, A, r, B, C, ac, D, E, F, G, d, ad, e int32
	var h, l, ae, s, af, ag, H, i, n, ah, I, J, K, L, N, f int32
	var O, P, ai, Q, R, S, aj, T, ak, o, g, t int32
	U = m.G0
	u = 16
	b = U - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	V = m.G0
	j = V - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	v = 4
	W = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&v != 0 {
		goto e
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4467(m, Z, 16900702)
	a = m.M
	w = Y
f:
	m.G0 = j + 16
	if w != 0 {
		goto g
	}
	t = 0
c:
	m.G0 = b + 16
	return t
g:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = 0
	c = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if c < c {
		q = c
		goto d
	}
	if c <= -1 {
		goto h
	}
	q = c
d:
	A = q - p
	if 1 <= A {
		goto i
	}
	d = -1
j:
	if -1 < d {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, _consts[21]))
	t = ad
	goto c
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4600(m, l1, l1+16, aa, 16947242, j+12, 0)
	a = m.M
	w = ab
	goto f
k:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if d < l {
		goto l
	}
	ae = Fn3457(m, e)
	a = m.M
	g = ae
a:
	t = g
	goto c
h:
	x = c + c
	y = 0
	if y < x {
		goto m
	}
	z = y
n:
	q = z
	goto d
m:
	z = x
	goto n
i:
	r = *(*int32)(unsafe.Add(a, uint32(k+16)))
	B = int32(uint32(r)>>2) & 7
	if r&32 == 0 {
		goto o
	}
	if r&64 != 0 {
		goto p
	}
	C = 28
q:
	D = k + C
r:
	E = -1
	F = Fn3378(m, D+B*p, B, A, 47, -1)
	a = m.M
	if F == E {
		goto s
	}
	G = F + p
t:
	d = G
	goto j
o:
	ac = *(*int32)(unsafe.Add(a, uint32(k+28)))
	D = ac
	goto r
p:
	C = 20
	goto q
s:
	G = E
	goto t
l:
	if d < l {
		goto u
	}
	s = l
v:
	if !(-1 < s) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[25]))
		Fn4467(m, ag, 16906276)
		a = m.M
		g = af
		goto a
	}
	H = 19697544
	if d < h {
		o = H
		goto b
	}
	if l <= h {
		o = H
		goto b
	}
	i = s - h
	n = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if n&64 == 0 {
		goto w
	}
	if n&32 == 0 {
		goto x
	}
	I = e + 20
y:
	J = I + h
	if i != 1 {
		goto z
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	L = K & 255
	if K < 0 {
		goto A
	}
	N = L*24 + 19724404
B:
	g = N
	goto a
u:
	s = d
	goto v
b:
	g = o
	goto a
w:
	R = e + 28
	S = int32(uint32(n)>>2) & 7
	if n&32 != 0 {
		T = R
		goto C
	}
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	T = aj
C:
	ak = Fn3316(m, S, T+S*h, i)
	a = m.M
	o = ak
	goto b
x:
	ah = *(*int32)(unsafe.Add(a, uint32(e+28)))
	I = ah
	goto y
z:
	f = Fn3297(m, i, 127)
	a = m.M
	if f != 0 {
		goto D
	}
	g = 0
	goto a
A:
	N = L<<5 + 19723380
	goto B
D:
	O = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if O&32 == 0 {
		goto E
	}
	if O&64 != 0 {
		goto F
	}
	P = 28
G:
	Q = f + P
H:
	if i == 0 {
		o = f
		goto b
	}
	base.MemoryCopy(m, Q, J, i)
	g = f
	goto a
E:
	ai = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Q = ai
	goto H
F:
	P = 20
	goto G
}
func Fn8724(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, e, d, k, l, f, n, o, p, g, h, q, i, b int32
	c = -2
	if l0 == 0 {
		b = c
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		if j == 0 {
			b = c
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			if e == 0 {
				b = c
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				if d == 0 {
					b = c
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(d)))
					if k != l0 {
						b = c
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(d)+4))
						if 31 < uint32(l+-16180) {
							b = c
						} else {
							f = *(*int32)(unsafe.Add(a, uint32(d)+56))
							if f == 0 {
								g = e
								h = d
							} else {
								n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
								m.T0[e].(func(*base.Module, int32, int32))(m, n, f)
								a = m.M
								o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
								p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
								g = p
								h = o
							}
							q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
							m.T0[g].(func(*base.Module, int32, int32))(m, q, h)
							a = m.M
							i = 0
							*(*int32)(unsafe.Add(a, uint32(l0)+28)) = i
							b = i
						}
					}
				}
			}
		}
	}
	return b
}
func Fn8744(m *base.Module) int32 {
	a := m.M
	var e, c, h, f, b, i, d int32
	var g int64
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn9578(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if h&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto d
	}
	g = base.I64_extend_i32_u(int32(4))
	f = base.I32_wrap_i64(g * g)
	b = Fn9578(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if i&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b == 0 {
		goto c
	}
	d = Fn9578(m, 16)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1167088121787636990
	return d
d:
	return 0
c:
	Fn9581(m, c)
	a = m.M
	goto d
e:
	Fn9581(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8754(m *base.Module) int32 {
	a := m.M
	var e, c, g, f, b, h, d int32
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn9578(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if g&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto d
	}
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(5)) * base.I64_extend_i32_u(int32(4)))
	b = Fn9578(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if h&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b == 0 {
		goto c
	}
	d = Fn9578(m, 16)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = -1167088121787636991
	*(*int32)(unsafe.Add(a, uint32(b+16))) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 1167088121787636990
	return d
d:
	return 0
c:
	Fn9581(m, c)
	a = m.M
	goto d
e:
	Fn9581(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8768(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = -4942790177534073029
	return
}
func Fn8773(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(l0+56))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l0+48))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 7105036623409894663
	return
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) {
	a := m.M
	var o, b, p, d, f, j, e, q, g, r, s, t, h, k, i, l int32
	var u, v, n int32
	var c int64
	o = m.G0
	b = o - 64
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	if l5 == 0 {
		goto b
	}
	base.MemoryCopy(m, b, l6+l0-l5, l5)
b:
	Fn8817(m, l1, l2, 1, l3, l4+base.I64_extend_i32_u(l0), b)
	a = m.M
	p = m.G0
	d = p - 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	f = base.I32_wrap_i64(int64(64))
	if f == 0 {
		goto a
	}
	j = f & 3
	if uint32(f) < 4 {
		k = 0
		goto c
	}
	e = 0
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(q+e))) = uint8(g)
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+e+1))) = uint8(g)
	s = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+e+2))) = uint8(g)
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*uint8)(unsafe.Add(a, uint32(t+e+3))) = uint8(g)
	h = e + 4
	if f&-4 != h {
		e = h
		goto d
	}
	if j == 0 {
		goto a
	}
	k = h
c:
	i = k
	l = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(u+i))) = uint8(v)
	n = l + -1
	if n != 0 {
		i = i + 1
		l = n
		goto e
	}
a:
	m.G0 = b + 64
	return
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var f, a, c, g, h, d, i int32
	var e int64
	_ = i
	f = m.G0
	a = f - 48
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l0+560)))
	*(*int32)(unsafe.Add(b, uint32(a+40))) = l5
	*(*int32)(unsafe.Add(b, uint32(a+28))) = l4
	*(*int32)(unsafe.Add(b, uint32(a+24))) = l3
	*(*int32)(unsafe.Add(b, uint32(a+20))) = l2
	c = 16
	*(*int32)(unsafe.Add(b, uint32(a+c))) = l1
	*(*float64)(unsafe.Add(b, uint32(a+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(l3), base.F32_convert_i64_u(e)))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = l0
	g = *(*int32)(unsafe.Add(b, _consts[86]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = Fn9572(m, g, 17037889, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 48
	return
}
func Fn8874(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, e, f, k, g, l, h, d, n, o, p, i, b, q, r, s int32
	var j int64
	_ = r
	if l1 == 0 {
	} else {
		c = l0
		for {
			e = *(*int32)(unsafe.Add(a, uint32(c+516)))
			if e != 0 {
				c = e
				continue
			}
			break
			break
		}
		f = c + 592
		k = *(*int32)(unsafe.Add(a, uint32(f)))
		g = l1 + -8
		l = *(*int32)(unsafe.Add(a, uint32(g)))
		h = l + 8
		d = k - h
		*(*int32)(unsafe.Add(a, uint32(f))) = d
		n = *(*int32)(unsafe.Add(a, uint32(c+600)))
		if uint32(n) < 2 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(c+596)))
			p = m.G0
			i = 48
			b = p - i
			m.G0 = b
			j = *(*int64)(unsafe.Add(a, uint32(c+560)))
			*(*int32)(unsafe.Add(a, uint32(b+40))) = l2
			*(*int32)(unsafe.Add(a, uint32(b+28))) = o
			*(*int32)(unsafe.Add(a, uint32(b+24))) = d
			*(*int32)(unsafe.Add(a, uint32(b+20))) = h
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
			*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(d), base.F32_convert_i64_u(j)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			q = *(*int32)(unsafe.Add(a, _consts[86]))
			r = Fn9489(m, q, 17037889, b)
			a = m.M
			m.G0 = b + i
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		m.T0[s].(func(*base.Module, int32))(m, g)
		a = m.M
	}
	return
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, e, h, i, f, a, b, g int32
	switch l1 + -15 {
	case 0:
		g = 33
		goto b
	default:
	case 2:
		goto c
	case 3, 26:
		a = 22
		b = 4505
		goto a
	}
	d = -1
	e = 4481
	if l1 != 28 {
		a = d
		b = e
		goto a
	}
	h = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if h != 0 {
		a = d
		b = e
		goto a
	}
	return 59
b:
	return g
a:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	g = a
	goto b
c:
	i = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if i != 0 {
		goto d
	}
	f = 4484
e:
	a = 33
	b = f
	goto a
d:
	f = 4486
	goto e
}
func Fn9040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -15 {
	case 0:
		b = 39
		goto a
	default:
	case 6:
		goto b
	case 21:
		goto c
	}
	if l1 != 28 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
		b = 59
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	b = -1
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4526
	return 39
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 46
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, c int32
	switch l1 + -15 {
	case 0:
		c = 17
		goto a
	default:
	case 2:
		goto c
	case 12:
		goto d
	}
	if l1 != 28 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		goto b
	}
	return 59
a:
	return c
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != 0 {
		goto e
	}
	b = 4484
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 20
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 17
	return 19
e:
	b = 4486
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4481
	c = -1
	goto a
}
func Fn9129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, f, k, l, q, n, g, d, b, h, r, o, p, i, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = (l2 - c) & -2
	f = c + j
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j <= l4-k {
		g = f
		d = 0
		goto b
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1))))
	q = base.B2i32(l&252 == 216)
	if l&252 == 216 {
		goto c
	}
	n = 0
d:
	g = f + n
	d = q
b:
	if uint32(g) <= uint32(c) {
		e = d
		goto a
	}
	b = k
	h = c
e:
	if uint32(l4) <= uint32(b) {
		goto f
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(r)
	o = 2
	p = b + o
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
	i = h + o
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	if uint32(i) < uint32(g) {
		b = p
		h = i
		goto e
	}
	e = d
a:
	return e
c:
	n = -2
	goto d
f:
	if b != l4 {
		e = d
		goto a
	}
	e = 2
	goto a
}
func Fn9172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, c int32
	var f, j int64
	g = m.G0
	b = g - 16
	m.G0 = b
	if l4 == 0 {
		e = 0
		i = Fn9171(m, l0, l1, l2, l3, e, e)
		a = m.M
		c = i
	} else {
		f = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		if uint64(f) < 1000000 {
			d = 0
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
			j = *(*int64)(unsafe.Add(a, uint32(l4)))
			*(*int64)(unsafe.Add(a, uint32(b))) = j
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = base.I32_wrap_i64(f) * 1000
			h = Fn9171(m, l0, l1, l2, l3, b, d)
			a = m.M
			c = h
		} else {
			*(*int32)(unsafe.Add(a, _consts[23])) = 28
			c = -1
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn9194(m, j, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn9177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, c, d, e int32
	var f, g, h, k int64
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn9195(m, j, 1, b+8)
	a = m.M
	if c == 0 {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d
		f = *(*int64)(unsafe.Add(a, uint32(b)+8))
		g = 1000000000
		h = base.I64_div_u_s(f, g)
		*(*int64)(unsafe.Add(a, uint32(l1))) = h
		k = f - h*g
		*(*uint32)(unsafe.Add(a, uint32(l1)+8)) = uint32(k)
		e = d
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = c
		e = -1
	}
	m.G0 = b + 16
	return e
}
func Fn9254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, r, s, b, e, t, u, f, v, w, g, x, y, c, h, i int32
	var z, A, j, B, C, d, k, l, D, E, n, o, p int32
	if l0 == -2 {
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q != 47 {
		goto d
	}
c:
	if l2 == -2 {
		goto e
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if r != 47 {
		goto f
	}
e:
	s = m.G0
	b = s - 16
	m.G0 = b
	e = Fn9258(m, l1, b+8, 19949984, 19949988, 1)
	a = m.M
	if e == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[150]))
	u = 19949976
	f = Fn9258(m, l3, b+12, u, 19949980, 1)
	a = m.M
	if f == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[151]))
	w = Fn9244(m, e, t, f, v)
	a = m.M
	g = w
g:
	m.G0 = b + 16
	return g
b:
	o = Fn9221(m, l0, l1, l2, l3)
	a = m.M
	if o != 0 {
		goto h
	}
	p = 0
i:
	return p
d:
	if l2 == -2 {
		goto j
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3))))
	if B != 47 {
		goto b
	}
j:
	C = m.G0
	d = C - 16
	m.G0 = d
	k = Fn9258(m, l3, d+12, 19949976, 19949980, 1)
	a = m.M
	l = -1
	if k != l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	n = l
l:
	m.G0 = d + 16
	return n
f:
	if l0 == -2 {
		goto m
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x != 47 {
		goto b
	}
m:
	y = m.G0
	c = y - 16
	m.G0 = c
	h = Fn9258(m, l1, c+12, 19949976, 19949980, 1)
	a = m.M
	i = -1
	if h != i {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	j = i
o:
	m.G0 = c + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	g = -1
	goto g
n:
	z = *(*int32)(unsafe.Add(a, _consts[151]))
	A = Fn9244(m, h, z, l2, l3)
	a = m.M
	j = A
	goto o
k:
	D = *(*int32)(unsafe.Add(a, _consts[151]))
	E = Fn9244(m, l0, l1, k, D)
	a = m.M
	n = E
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[23])) = o
	p = -1
	goto i
}
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, d, f, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	if uint32(l3) < 4 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		d = Fn9229(m, l0, a+8, 1, l3, a+4, a+2)
		b = m.M
		if d == 0 {
			f = *(*int32)(unsafe.Add(b, uint32(a)+4))
			c = f
		} else {
			*(*int32)(unsafe.Add(b, _consts[23])) = d
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[23])) = 58
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn9301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, a, d, e, g, c int32
	f = m.G0
	a = f - 16
	m.G0 = a
	if l3 == 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		d = 0
		e = Fn9230(m, l0, a+8, 1, d, a+4)
		b = m.M
		if e == d {
			g = *(*int32)(unsafe.Add(b, uint32(a)+4))
			c = g
		} else {
			*(*int32)(unsafe.Add(b, _consts[23])) = e
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[23])) = 58
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, g int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	d = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = Fn9228(m, l0, c, b+12)
	a = m.M
	if e == c {
		if l1 == 0 {
		} else {
			if l2 == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l2)))
				if f == 0 {
				} else {
					base.MemoryFill(m, l1, int32(0), f)
				}
				*(*int32)(unsafe.Add(a, uint32(l2))) = 16
				i = 0
				*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(i)
			}
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = j
	} else {
		*(*int32)(unsafe.Add(a, _consts[23])) = e
		g = d
	}
	m.G0 = b + 16
	return g
}
func Fn9339(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, p, d, q, h, r, s, i, b, e, j, f, g int32
	var k, t int32
	_ = p
	l = *(*int32)(unsafe.Add(a, _consts[124]))
	if l == 19951440 {
		goto b
	}
	c = 19951440
	*(*int32)(unsafe.Add(a, _consts[124])) = c
	n = 0
	*(*int32)(unsafe.Add(a, _consts[152])) = n
	*(*int32)(unsafe.Add(a, _consts[153])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[154])) = 16777216
	o = *(*int32)(unsafe.Add(a, _consts[155]))
	*(*int32)(unsafe.Add(a, _consts[156])) = o
	*(*int32)(unsafe.Add(a, _consts[157])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[158])) = c
	*(*int32)(unsafe.Add(a, _consts[159])) = c
b:
	p = Fn9368(m, 19950880, 0)
	a = m.M
	d = 19951440
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(q+l0<<2))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 19951440 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[160]))) = 0
	r = 19950880
	s = *(*int32)(unsafe.Add(a, _consts[161]))
d:
	i = 0
	b = *(*int32)(unsafe.Add(a, _consts[162]))
	e = b & 2147483647
	if e == 1 {
		goto e
	}
	j = b + -1
f:
	if e == 2147483647 {
		goto g
	}
	f = j
h:
	g = *(*int32)(unsafe.Add(a, _consts[162]))
	if g == b {
		goto i
	}
	k = g
j:
	*(*int32)(unsafe.Add(a, _consts[162])) = k
	t = *(*int32)(unsafe.Add(a, _consts[163]))
	if g != b {
		goto d
	}
	if f != 0 {
		goto a
	}
	if t != 0 {
		goto k
	}
	if -1 < b {
		goto a
	}
k:
	Fn9345(m, r, e, s^128)
	a = m.M
a:
	return 0
e:
	j = i
	goto f
g:
	f = i
	goto h
i:
	k = f
	goto j
}
func Fn9354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, d, o, g, p, q, r, s, e, t, c, f, u, v, w, x int32
	var y, b, h, i, j, k, l, z, A int32
	var B, C int64
	_, _ = q, A
	n = m.G0
	d = n - 16
	m.G0 = d
	o = 1
	g = d + 12
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if p == 19951440 {
		goto b
	}
	q = Fn9334(m, 19951440)
	a = m.M
b:
	if g == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
c:
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(o)
	if l3 == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(s) {
		k = 28
		goto e
	}
d:
	e = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	f = -28
	if e|l0&3 != 0 {
		b = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == l1 {
		goto f
	}
	b = -6
a:
	m.G0 = c + 16
	h = e - b
	if b&-17 != -27 {
		goto g
	}
	i = h
h:
	if b != -73 {
		goto i
	}
	j = h
j:
	k = j
e:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 2 < uint32(l) {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[124]))
	if z == 19951440 {
		goto l
	}
	A = Fn9334(m, 19951440)
	a = m.M
l:
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(l)
k:
	m.G0 = d + 16
	return k
f:
	if l3 == 0 {
		goto m
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(v) {
		b = f
		goto a
	}
	w = Fn9177(m, l2, c)
	a = m.M
	if w != 0 {
		b = f
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	C = *(*int64)(unsafe.Add(a, uint32(c)))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if !(-1 < B-C-base.I64_extend_i32_u(base.B2i32(x < y))) {
		b = -73
		goto a
	}
m:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = e
	goto h
i:
	j = i
	goto j
}
func Fn9389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var h, a, e, i, c, j, f, d, k, g int32
	h = m.G0
	a = h - 16
	m.G0 = a
	if l0 != 0 {
		goto b
	}
	c = 16864076
a:
	*(*int32)(unsafe.Add(b, uint32(a))) = c
	j = m.G0
	f = 16
	d = j - f
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	k = Fn9516(m, l1, l2, 16835002, a)
	b = m.M
	m.G0 = d + f
	g = k + 1
c:
	m.G0 = a + 16
	return g
b:
	e = 17038680
	if l0&-5 == 1 {
		c = e
		goto a
	}
	if 4294967259 < uint32(l0+-1152) {
		c = e
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(b, _consts[23])) = 28
	g = i
	goto c
}
func Fn9392(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if 250 < uint32(l0) {
		goto a
	}
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[165]))))
	if a != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(c, _consts[23])) = 28
	return -1
b:
	if -2 < a {
		goto c
	}
	switch a&255 + -1 {
	case 0:
		b = 200809
		goto d
	case 1:
		goto e
	default:
	case 3:
		goto f
	case 5, 6:
		goto g
	case 9:
		goto h
	case 10:
		goto i
	}
c:
	b = a
d:
	return b
h:
	return 0
g:
	return 1
i:
	return 2147483647
f:
	return 65536
e:
	return 131072
}
func Fn9408(m *base.Module, l0 float64) float64 {
	var k, f int32
	var d, a, g, l, n, o, b, p, q, i, r, j, c, s, h, t float64
	var v, w float64
	var e, u int64
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>52)) & 2047
	if 1023 < uint32(k) {
		goto e
	}
	d = base.F64_add(l0, float64(-1))
	a = base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(d, d), base.F64_add(d, d))))
	e = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < e {
		goto f
	}
	if uint64(e) < 13830554455654793216 {
		goto g
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		s = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
a:
	return h
e:
	if 1048 < uint32(k) {
		goto h
	}
	t = float64(-1)
	v = Fn9440(m, base.F64_add(base.F64_add(l0, l0), base.F64_div(t, base.F64_add(l0, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), t))))))
	return v
b:
	h = s
	goto a
c:
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	r = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	s = base.F64_add(base.F64_mul(p, float64(0.6931471803691238)), base.F64_add(b, base.F64_sub(base.F64_add(base.F64_mul(i, base.F64_add(r, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), q), r)))
	goto b
d:
	g = base.F64_add(a, float64(1))
	u = base.I64_reinterpret_f64(g)
	f = base.I32_wrap_i64(int64(uint64(u)>>32)) + 614242
	if 1129316351 < uint32(f) {
		n = float64(0)
		goto i
	}
	if 1074790399 < uint32(f) {
		goto j
	}
	l = base.F64_sub(a, base.F64_add(g, float64(-1)))
k:
	n = base.F64_div(l, g)
i:
	o = base.F64_convert_i32_s(int32(uint32(f)>>20) + -1023)
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(f&1048575+1072079006)<<32|u&4294967295), float64(-1))
	p = o
	q = base.F64_add(base.F64_mul(o, float64(1.9082149292705877e-10)), n)
	goto c
f:
	if uint64(e) <= 9218868437227405311 {
		goto d
	}
	h = a
	goto a
g:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))) {
		h = a
		goto a
	}
	if 13822319959671308288 <= uint64(e) {
		goto d
	}
	b = a
	p = float64(0)
	q = float64(0)
	goto c
j:
	l = base.F64_add(base.F64_sub(a, g), float64(1))
	goto k
h:
	w = Fn9440(m, l0)
	return base.F64_add(w, float64(0.6931471805599453))
}
func Fn9413(m *base.Module, l0 float64) float64 {
	var b, l, n, a, f, o, p, q, c, r, s, i, t, j, d, u float64
	var g, k, v float64
	var w, e, x int64
	var y, h int32
	b = base.F64_abs(l0)
	w = base.I64_reinterpret_f64(l0)
	y = base.I32_wrap_i64(int64(uint64(w)>>52)) & 2047
	if 1021 < uint32(y) {
		goto e
	}
	if uint32(y) < 991 {
		k = b
		goto f
	}
	l = base.F64_add(b, b)
	a = base.F64_add(l, base.F64_div(base.F64_mul(b, l), base.F64_sub(float64(1), b)))
g:
	e = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < e {
		goto h
	}
	if uint64(e) < 13830554455654793216 {
		goto i
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		u = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	g = base.F64_div(base.F64_sub(a, a), float64(0))
a:
	k = base.F64_mul(g, float64(0.5))
f:
	if w < 0 {
		goto j
	}
	v = k
k:
	return v
e:
	n = base.F64_div(b, base.F64_sub(float64(1), b))
	a = base.F64_add(n, n)
	goto g
b:
	g = u
	goto a
c:
	i = base.F64_div(c, base.F64_add(c, float64(2)))
	t = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	j = base.F64_mul(i, i)
	d = base.F64_mul(j, j)
	u = base.F64_add(base.F64_mul(r, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(i, base.F64_add(t, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), s), t)))
	goto b
d:
	f = base.F64_add(a, float64(1))
	x = base.I64_reinterpret_f64(f)
	h = base.I32_wrap_i64(int64(uint64(x)>>32)) + 614242
	if 1129316351 < uint32(h) {
		p = float64(0)
		goto l
	}
	if 1074790399 < uint32(h) {
		goto m
	}
	o = base.F64_sub(a, base.F64_add(f, float64(-1)))
n:
	p = base.F64_div(o, f)
l:
	q = base.F64_convert_i32_s(int32(uint32(h)>>20) + -1023)
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(h&1048575+1072079006)<<32|x&4294967295), float64(-1))
	r = q
	s = base.F64_add(base.F64_mul(q, float64(1.9082149292705877e-10)), p)
	goto c
h:
	if uint64(e) <= 9218868437227405311 {
		goto d
	}
	g = a
	goto a
i:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(e)>>31)))) {
		g = a
		goto a
	}
	if 13822319959671308288 <= uint64(e) {
		goto d
	}
	c = a
	r = float64(0)
	s = float64(0)
	goto c
m:
	o = base.F64_add(base.F64_sub(a, f), float64(1))
	goto n
j:
	v = base.F64_neg(k)
	goto k
}
func Fn9415(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn9431(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, d, b, e, a, f, g, h float64
	if l2&2147483648 != 0 {
		b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
		e = base.F64_mul(b, l0)
		a = base.F64_add(e, b)
		if base.F64_lt(a, float64(1)) == 0 {
			h = a
		} else {
			f = float64(1)
			g = base.F64_add(a, f)
			h = base.F64_add(base.F64_add(g, base.F64_add(base.F64_add(e, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(f, g)))), float64(-1))
		}
		return base.F64_mul(h, float64(2.2250738585072014e-308))
	}
	c = base.F64_reinterpret_i64(l1 + -4503599627370496)
	d = base.F64_add(base.F64_mul(c, l0), c)
	return base.F64_add(d, d)
}
func Fn9435(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var f, g int64
	var h, c, i, d, l, n int32
	var b, o, j, e, k float64
	f = base.I64_reinterpret_f64(l0)
	h = 2047
	c = base.I32_wrap_i64(int64(uint64(f)>>52)) & h
	if c == h {
		k = l0
		goto a
	}
	if c != 0 {
		goto d
	}
	if base.F64_ne(l0, float64(0)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	return l0
a:
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + -1022
	k = base.F64_reinterpret_i64(f&-9218868437227405313 | 4602678819172646912)
	goto a
e:
	b = base.F64_mul(l0, float64(1.8446744073709552e+19))
	g = base.I64_reinterpret_f64(b)
	i = 2047
	d = base.I32_wrap_i64(int64(uint64(g)>>52)) & i
	if d == i {
		j = b
		goto b
	}
	if d != 0 {
		goto f
	}
	if base.F64_ne(b, float64(0)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	e = b
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + -64
	return e
b:
	e = j
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + -1022
	j = base.F64_reinterpret_i64(g&-9218868437227405313 | 4602678819172646912)
	goto b
g:
	o = Fn9435(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + -64
	e = o
	goto c
}
func Fn9445(m *base.Module, l0 float64, l1 float64) float64 {
	var a, b, c, d, e int64
	var f, g float64
	if base.F64_eq(l0, l0)&base.F64_eq(l1, l1) == 0 {
		return base.F64_add(l0, l1)
	}
	a = base.I64_reinterpret_f64(l0)
	b = base.I64_reinterpret_f64(l1)
	if a == b {
		g = l1
		goto a
	}
	c = 9223372036854775807
	d = b & c
	e = a & c
	if e != 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	f = base.F64_copysign(float64(5e-324), l1)
d:
	return f
a:
	return g
b:
	if uint64(d) < uint64(e) {
		goto e
	}
	if -1 < b^a {
		goto f
	}
e:
	return base.F64_reinterpret_i64(a + -1)
c:
	f = l1
	goto d
f:
	g = base.F64_reinterpret_i64(a + 1)
	goto a
}
func Fn9477(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, g, h, d, i, j, e, b, k, l, f int32
	_ = j
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c + -1 | c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == h {
	} else {
		d = 0
		i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
		a = m.M
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b&4 == e {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		f = k + l
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		return b << 27 >> 31
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b | 32
	return -1
}
func Fn9486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, f, b, g, k, l, h, n, i, j, o, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if e == 0 {
		return l2
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == b {
		h = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
	g = f - b
	k = Fn9486(m, l0, b, g)
	a = m.M
	if uint32(k) < uint32(g) {
		d = 0
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	h = l
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, n, l1, l2)
	a = m.M
	if -1 < i {
		d = i
		goto a
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 32
	d = j
a:
	return d
}
func Fn9516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, c, d, f int32
	e = m.G0
	a = e - 144
	m.G0 = a
	if l1 != 0 {
		c = l0
	} else {
		c = a + 142
	}
	*(*int32)(unsafe.Add(b, uint32(a)+132)) = c
	d = 0
	*(*int32)(unsafe.Add(b, uint32(a)+136)) = l1 - base.B2i32(l1 != d)
	base.MemoryFill(m, a, d, int32(128))
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(d)
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 4611
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn9572(m, a, l2, l3)
	b = m.M
	m.G0 = a + 144
	return f
}
func Fn9542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	e := m.M
	var h, f, a, g, b, i, j, k, l, c, d, n, o, p int32
	if l2 == 0 {
		return 0
	}
	h = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	if h != 0 {
		goto b
	}
	n = l1
	o = 0
c:
	p = int32(*(*uint8)(unsafe.Add(e, uint32(n))))
	return o - p
b:
	f = l0 + 1
	a = l1
	g = l2 + -1
	b = h
d:
	i = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	if b&255 != i {
		c = a
		d = b
		goto a
	}
	if i == 0 {
		c = a
		d = b
		goto a
	}
	if g == 0 {
		c = a
		d = b
		goto a
	}
	j = 1
	k = a + j
	l = int32(*(*uint8)(unsafe.Add(e, uint32(f))))
	if l != 0 {
		f = f + j
		a = k
		g = g + -1
		b = l
		goto d
	}
	c = k
	d = 0
a:
	n = c
	o = d & 255
	goto c
}
func Fn9550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, f, k, v, l, w, x, g, n, h, o, p, q, b, i int32
	var r, s, t, c, d, u int32
	j = 0
	e = l0 + 3
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	k = base.B2i32(f != j)
	if f == j {
		c = e
		d = k
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	l = 16
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	g = 8
	n = v<<(uint(l)%32) | w<<24 | x<<(uint(g)%32) | f
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(uint32((h^base.I32_rotr(h, l))&-16711936)>>(uint(g)%32)) ^ base.I32_rotr(h, g)
	if n == o {
		c = e
		d = k
		goto a
	}
	p = e
	q = n
b:
	b = p + 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	r = 0
	s = base.B2i32(i != r)
	if i == r {
		c = b
		d = s
		goto a
	}
	t = q<<8 | i
	if t != o {
		p = b
		q = t
		goto b
	}
	c = b
	d = s
a:
	if d != 0 {
		goto c
	}
	u = 0
d:
	return u
c:
	u = c + -3
	goto d
}
func Fn9597(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, e int32
	var c, d, g, h, i, j, k float64
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = d
	e = b + 16
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	h = *(*float64)(unsafe.Add(a, uint32(e)+8))
	i = Fn9436(m, g, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b))) = d
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = d
	j = Fn9412(m, c, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = j
	k = Fn9440(m, i)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 48
	return
}
