//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p115"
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
		*(*int32)(unsafe.Add(a, uint32(b+d))) = 17000593
		*(*int32)(unsafe.Add(a, uint32(b))) = 17003026
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17000531
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16964196
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 17001258
		h = m.G0
		c = h - d
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		i = *(*int32)(unsafe.Add(a, uint32(c)+12))
		j = Fn12660(m, 20516880, 73, 16848969, i)
		a = m.M
		k = 0
		*(*uint8)(unsafe.Add(a, _consts[1])) = uint8(k)
		m.G0 = c + 16
	}
	m.G0 = b + 32
	return 20516880
}
func Fn56(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.M
	var a, i, e, b, f, j, g, h, c int32
	a = 0
	i = m.G0
	e = i - 16
	m.G0 = e
	b = Fn755(m, l1, l2, a, e+12, e+8)
	d = m.M
	if b == a {
		c = a
	} else {
		f = *(*int32)(unsafe.Add(d, uint32(e)+8))
		if f != 0 {
			j = Fn440(m, l0, l1, f, l3)
			d = m.M
			if j <= -1 {
				g = *(*int32)(unsafe.Add(d, uint32(b)))
				if 1073741823 < g {
					c = a
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(d, uint32(b))) = h
					if h != 0 {
						c = a
					} else {
						Fn2143(m, b)
						d = m.M
						c = a
					}
				}
			} else {
				c = b
			}
		} else {
			c = b
		}
	}
	m.G0 = e + 16
	return c
}
func Fn552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if d != 20200580 {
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
	Fn2143(m, 20200580)
	a = m.M
a:
	i = Fn537(m, l0, l1, l2, 17000454)
	a = m.M
	g = i
b:
	return g
}
func Fn553(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 20199788)
	a = m.M
	if d != 20200580 {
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
	Fn2143(m, 20200580)
	a = m.M
a:
	i = Fn537(m, l0, l1, 20199788, 17000454)
	a = m.M
	g = i
b:
	return g
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = Fn12684(m, l1)
	a = m.M
	if -1 < h {
		goto e
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, r, 16901505)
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
	c = Fn3051(m, 16921545)
	a = m.M
	if c == o {
		goto a
	}
	Fn4106(m, d, p, c)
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
	Fn2143(m, c)
	a = m.M
a:
	return -1
g:
	t = Fn509(m, l0, b, l2)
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
	Fn2143(m, b)
	a = m.M
c:
	return t
e:
	i = 0
	s = Fn3049(m, l1, h, 1, i, i)
	a = m.M
	b = s
	goto f
}
func Fn581(m *base.Module, l0 int32) int32 {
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
	i = Fn3051(m, 16921545)
	a = m.M
	if i == ag {
		goto c
	}
	Fn4106(m, y, ah, i)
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
	Fn2143(m, i)
	a = m.M
c:
	return 0
f:
	return ae
k:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 20191392 {
		goto m
	}
	if C != 20194384 {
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
	if p == 20194384 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if aj&536870912 != 0 {
		goto d
	}
	ak = Fn2626(m, p, 20194384)
	a = m.M
	if ak != 0 {
		goto d
	}
o:
	Fn4146(m, 16961811, 3817)
	a = m.M
	l = 0
e:
	m.G0 = c + 16
	return l
n:
	N = 20294028
	u = 0
	ap = m.G0
	d = ap - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	b = Fn872(m, N, d+12, -2147483647, u)
	a = m.M
	if b == u {
		g = u
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aq != 20188816 {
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
	E = Fn1557(m, D)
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
	Fn2143(m, h)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = Fn1557(m, I)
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
	am = Fn1784(m, l0, c+12, c+8, k, k)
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
	ao = Fn1784(m, l0, c+12, c+8, L, L)
	a = m.M
	if ao != 0 {
		s = s + 4
		goto t
	}
s:
	l = h
	goto e
p:
	j = Fn570(m, b)
	a = m.M
	if j != 0 {
		goto v
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = Fn4120(m, P, ar)
	a = m.M
	if as == O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	at = *(*int32)(unsafe.Add(a, _consts[6]))
	au = Fn4107(m, P, at, 16977525, d)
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
	Fn2143(m, ad)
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
	Fn2143(m, b)
	a = m.M
i:
	n = 0
	e = Fn1557(m, n)
	a = m.M
	if e == n {
		f = n
		goto b
	}
	o = Fn1574(m, e, j)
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
	Fn2143(m, Y)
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
func Fn583(m *base.Module, l0 int32) int32 {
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
	g = Fn3051(m, 16921545)
	a = m.M
	if g == O {
		goto c
	}
	Fn4106(m, p, P, g)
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
	Fn2143(m, g)
	a = m.M
c:
	return 0
d:
	return L
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20191392 {
		goto j
	}
	if t != 20194384 {
		goto k
	}
j:
	Q = Fn1836(m, l0)
	a = m.M
	return Q
k:
	u = 20293768
	k = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	b = Fn872(m, u, c+12, -2147483647, k)
	a = m.M
	if b == k {
		f = k
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if S != 20188816 {
		goto l
	}
	f = b
a:
	m.G0 = c + 16
	L = f
	goto d
l:
	h = Fn570(m, b)
	a = m.M
	if h != 0 {
		goto m
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	U = Fn4120(m, w, T)
	a = m.M
	if U == v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = Fn4107(m, w, V, 16977525, c)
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
	Fn2143(m, K)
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
	Fn2143(m, b)
	a = m.M
f:
	i = 0
	d = Fn1557(m, i)
	a = m.M
	if d == i {
		e = i
		goto b
	}
	j = Fn1574(m, d, h)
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
	Fn2143(m, F)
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, b, G, g, p, H, I, J, K, L, h, q, N, k, r, O int32
	var P, Q, R, e, S, i, s, t, c, d, T, U, u, V, W, X int32
	var Y, Z, aa, v, w, l, x, y, z, n, o, ab, ac, A, B, f int32
	var C, ad, D, E, j int32
	_ = L
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20151784
	if l2 == 0 {
		goto d
	}
	G = m.G0
	g = G - 16
	m.G0 = g
	p = 1
	if l2 == 0 {
		h = p
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if H == 20191392 {
		goto e
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	h = 0
b:
	m.G0 = g + 16
	if h != 0 {
		goto d
	}
	j = 0
c:
	m.G0 = b + 16
	return j
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	q = 0
	N = m.G0
	k = N - 16
	m.G0 = k
	r = 4
	O = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&r != 0 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, R, 16925457)
	a = m.M
	f = Q
a:
	m.G0 = k + 16
	if f == 0 {
		j = q
		goto c
	}
	C = 0
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = Fn2162(m, ad)
	a = m.M
	if D < C {
		j = C
		goto c
	}
	if D != 0 {
		goto g
	}
	E = 20151784
h:
	j = E
	goto c
e:
	I = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if I == 0 {
		h = p
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16893870
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = Fn4102(m, K, 16806929, g)
	a = m.M
	h = J
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = Fn4244(m, 16893870, e, q, 1)
	a = m.M
	if S == 0 {
		f = 0
		goto a
	}
	i = 1
	if e < i {
		f = i
		goto a
	}
	s = e & 3
	if uint32(e) < 4 {
		x = 0
		y = b
		goto i
	}
	t = 0
	c = l1 + 28
	d = b
j:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	u = 4
	V = *(*int32)(unsafe.Add(a, uint32(d+u)))
	W = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	v = 16
	w = d + v
	l = t + u
	if e&2147483644 != l {
		t = l
		c = c + v
		d = w
		goto j
	}
	if s == 0 {
		f = i
		goto a
	}
	x = l
	y = w
i:
	z = s
	n = x<<2 + l1 + 16
	o = y
k:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		n = n + A
		o = o + A
		goto k
	}
	f = i
	goto a
g:
	E = 20151768
	goto h
}
func Fn608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 20151784
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 20151768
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
		a = 20151768
		goto a
	}
	goto c
e:
	a = 20151784
	goto a
}
func Fn609(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 20151784
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 20151768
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
		a = 20151768
		goto a
	}
	goto c
e:
	a = 20151784
	goto a
}
func Fn610(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 20151784
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 20151768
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
		a = 20151768
		goto a
	}
	goto c
e:
	a = 20151784
	goto a
}
func Fn611(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, d, c, e, i, j, f, a int32
	switch l1 {
	case 0:
		a = 20151784
		goto a
	case 1:
		goto b
	default:
	}
c:
	d = 20151768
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
		a = 20151768
		goto a
	}
	goto c
e:
	a = 20151784
	goto a
}
func Fn612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, o, p, b, g, h, q, i, j, k, c, l, d, n, e int32
	f = 20151784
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
	n = 20151784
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
	n = 20151768
	goto h
}
func Fn613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, o, h, p, b, i, j, q, k, c, d, l, e, n, f int32
	g = 20151784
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
	n = 20151784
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
	n = 20151768
	goto h
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	i = 17303312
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
	i = 17303056
	goto e
}
func Fn633(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var c, a, f, b, g, i, d, j, e int32
	c = l0 + l1
	a = l0
b:
	f = 20151768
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
	e = 20151784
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
func Fn655(m *base.Module, l0 int32) int32 {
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
	return h<<4 + 20253584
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
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, d, e, o, p, f, q, z, r, g, s, h, i, t, u int32
	var v, j, w, A, x, k, l, b, B, y, C, D, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20153280 {
		goto a
	}
	n = 20153280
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
	if g == 20153280 {
		goto d
	}
	s = 20153280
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
	return 20200580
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
	E = Fn748(m, C, D, l1, y)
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
func Fn737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, k, N, b, g, O, P, Q, h int32
	var x, y, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 20293796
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
	J = Fn507(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4110(m, K, n)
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
	w = 16891893
	k = 0
	N = m.G0
	b = N - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn4647(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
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
	x = 17040238
	y = 16
	z = d + y
	l = 0
	R = m.G0
	c = R - y
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = x
	i = Fn4647(m, x, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = Fn642(m, f, d)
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
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, A, 16908772)
	a = m.M
	c = -1
	goto a
i:
	z = Fn4136(m)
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
	j = Fn639(m, 0, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto t
	}
	c = -1
	goto a
p:
	E = Fn778(m, e, d)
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
	k = Fn739(m, 0, d)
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
func Fn763(m *base.Module, l0 int32, l1 int32) int32 {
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
			r = Fn764(m, l0, l1)
			a = m.M
			d = r
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = l0
			o = 0
			p = *(*int32)(unsafe.Add(a, _consts[6]))
			q = Fn4102(m, p, 16978185, c)
			a = m.M
			d = o
		}
	} else {
		g = 0
		h = m.G0
		e = 16
		b = h - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16961866
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1998
		i = *(*int32)(unsafe.Add(a, _consts[4]))
		j = *(*int32)(unsafe.Add(a, _consts[5]))
		k = Fn4107(m, i, j, 16881121, b)
		a = m.M
		m.G0 = b + e
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn782(m *base.Module, l0 int32) int32 {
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return 0
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+16))))
		return i<<4 + 20253584
	}
	return 0
}
func Fn786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	W = Fn1131(m, V)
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
	ac = Fn642(m, l, g)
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
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, Z, 16908772)
	a = m.M
	d = -1
	goto a
l:
	Y = Fn4136(m)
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
	s = Fn639(m, 0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto z
	}
	d = -1
	goto a
s:
	ad = Fn778(m, k, g)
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
	t = Fn739(m, 0, g)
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
func Fn845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 20293796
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
	J = Fn507(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4110(m, K, n)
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
	w = 16891893
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn4647(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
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
	z = 17040238
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4647(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, d, b, l, n, o, e, f, c, g, h int32
	_, _ = j, o
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20156808 {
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
					Fn2143(m, c)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961921
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 69
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn4107(m, l, n, 16881121, b)
	a = m.M
	m.G0 = b + d
	return -1
}
func Fn911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, j, e, f, k, l, g, c, h, b int32
	d = 20200580
	if uint32(l2+-4) < 4294967294 {
		b = d
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if i != 20157464 {
			b = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			if j != 20157464 {
				b = d
			} else {
				e = 0
				f = 8
				k = *(*int32)(unsafe.Add(a, uint32(l0+f)))
				l = *(*int32)(unsafe.Add(a, uint32(l1+f)))
				g = Fn2161(m, k, l, 2)
				a = m.M
				if g < e {
					b = e
				} else {
					if base.B2i32(l2 == 2)^base.B2i32(g == 0) != 0 {
						c = 20151768
					} else {
						c = 20151784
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
func Fn954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, p, e, f, g, h, c, i, q, j, r, k, l, s, n int32
	var o, t int32
	d = 0
	b = Fn2623(m, 20157676, d)
	a = m.M
	if b == d {
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
		if p&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, b, z, A, g, B, e, l, c, n, d, C, D, h, E, F int32
	var o, G, H, p, I, J, q, r, i, s, t, j, u, k, K, L int32
	var v, w, f, N, x int32
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 20199788
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	A = m.G0
	g = A - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	B = Fn4244(m, 16797906, l2, 1, 2)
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
	N = Fn872(m, 20291832, b+20, -2147483645, 0)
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
func Fn1095(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = 17040232
		j = 0
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
		g = Fn4647(m, q, j)
		a = m.M
		if g < j {
			h = j
		} else {
			if g != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
				if g != 1 {
					B = Fn4649(m, c+8, c+4, 0, g)
					a = m.M
					h = B
				} else {
					A = Fn4648(m, c+8, c+4)
					a = m.M
					h = A
				}
			} else {
				h = 20199788
			}
		}
		m.G0 = c + 16
		r = h
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = k
		n = 16891887
		o = 16
		p = d + o
		i = 0
		u = m.G0
		b = u - o
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		e = Fn4647(m, n, i)
		a = m.M
		if e < i {
			f = i
		} else {
			if e != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
				if e != 1 {
					x = Fn4649(m, b+8, b+4, 0, e)
					a = m.M
					f = x
				} else {
					w = Fn4648(m, b+8, b+4)
					a = m.M
					f = w
				}
			} else {
				f = 20199788
			}
		}
		m.G0 = b + 16
		r = f
	}
	m.G0 = d + 32
	return r
}
func Fn1109(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	i = n + 3824
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + -1
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = p & 1
	q = Fn1110(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	s = *(*int32)(unsafe.Add(a, uint32(r+160)))
	m.T0[s].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1119(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1123(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864952
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864984
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, b, d, c, e, f, j, k, l, g, n, s, o, h, i int32
	var t, u, p int32
	_ = u
	q = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16864765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4102(m, t, 16978123, b)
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
	h = base.B2i32(c == 20218840)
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
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if n == 20191392 {
		goto d
	}
	Fn4146(m, 16962332, 2949)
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
	Fn2143(m, d)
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
	r = Fn4102(m, q, 16806929, b)
	a = m.M
	c = p
	goto a
}
func Fn1147(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, q, g, h, e, f, r, s, t, c, i, u, v, j, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(q+12)))
	h = Fn12691(m, g, 46)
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
		Fn2993(m, l)
		a = m.M
		x = Fn3064(m, l, 16981102, k)
		a = m.M
		if -1 < x {
			y = Fn3010(m, d+12)
			a = m.M
			n = y
		} else {
			Fn2997(m, d+12)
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
		Fn2993(m, i)
		a = m.M
		u = Fn3064(m, i, 17038503, b)
		a = m.M
		if -1 < u {
			v = Fn3010(m, c+12)
			a = m.M
			j = v
		} else {
			Fn2997(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		o = j
	}
	m.G0 = b + 32
	return o
}
func Fn1169(m *base.Module, l0 int32) {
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
	y = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	B = Fn1113(m, l0)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1179(m *base.Module, l0 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	F = Fn1113(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1182(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, d, c, g, h, i, j, k, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 20226624 {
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
	k = Fn2151(m, c)
	a = m.M
	e = k
	goto b
d:
	i = *(*int32)(unsafe.Add(a, uint32(c+16)))
	j = Fn2151(m, i)
	a = m.M
	return j
c:
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	return h
}
func Fn1186(m *base.Module, l0 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	F = Fn1113(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+160)))
	m.T0[H].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1202(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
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
				Fn2143(m, f)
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
				Fn2143(m, g)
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
				Fn2143(m, h)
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
				Fn2143(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1205(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn1842(m, d)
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
	V = Fn1869(m, b, 16923720, s)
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
	Fn2143(m, b)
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
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if l == aa {
		goto l
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15]))) = ac + -1
	Fn2196(m, l)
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
	H = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2143(m, c)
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
	c = 20199788
	goto b
i:
	U = Fn1775(m)
	a = m.M
	b = U
	goto j
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		c = b
		goto b
	}
	W = Fn1869(m, b, 16839980, v)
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
	Fn2143(m, b)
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
	A = Fn4221(m, 20217248, z)
	a = m.M
	if A != 0 {
		f = A
		goto m
	}
	goto f
	goto f
}
func Fn1208(m *base.Module, l0 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	D = Fn1113(m, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(C+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1225(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, u, v, w, e, d, j, x, f, b, k, y, z, l, n int32
	var o, p, h, q, A, r, g, s, t, B int32
	i = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if c == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[16]))
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, w, v, u)
		a = m.M
		return 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+8)))
	d = *(*int32)(unsafe.Add(a, uint32(c+12)))
	j = 0
	x = m.G0
	f = x - 16
	m.G0 = f
	b = Fn2624(m, 20180252, j)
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
	l = Fn2571(m, 1, f)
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
	Fn2143(m, b)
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
	Fn2143(m, c)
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
	A = Fn852(m, e)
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
	r = 460
	goto i
f:
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(g+24))) = uint8(B)
	return g
}
func Fn1341(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 3573)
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
	l = 20200580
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
		Fn4115(m, u, 16952475)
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
	z = Fn1694(m, b, d+8)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if !(o < 1025) {
		w = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, w, 16802109)
		a = m.M
		c = float64(-1)
		goto a
	}
	A = Fn12582(m, z, base.I32_wrap_i64(o))
	a = m.M
	c = A
	goto a
}
func Fn1354(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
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
func Fn1460(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1470(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, b, j, f, k, l, c, g, d int32
	h = 0
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16965758
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	f = j - e
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = Fn5017(m, k, 16966357, 16848931, b)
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
			d = 20199788
		}
	}
	m.G0 = b + 16
	return d
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, e, b, j, f, k, l, c, g, d int32
	h = 0
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16965743
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	j = m.G0
	f = j - e
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	l = Fn5017(m, k, 16966357, 16848931, b)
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
			d = 20199788
		}
	}
	m.G0 = b + 16
	return d
}
func Fn1528(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, s, t, g, h, i, c, u, v, j, w, k, x, l, y, n int32
	var d, o, p, q, r, z, A, e, f int32
	b = Fn1529(m, l0)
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
				Fn2143(m, b)
				a = m.M
			}
		}
		if g != 0 {
			f = g
		} else {
			c = 0
			u = *(*int32)(unsafe.Add(a, _consts[17]))
			v = *(*int32)(unsafe.Add(a, _consts[4]))
			j = *(*int32)(unsafe.Add(a, uint32(v+88)))
			if j == c {
				k = c
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(j+4)))
				k = w
			}
			x = Fn4117(m, k, u)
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
							Fn2143(m, d)
							a = m.M
						}
					}
				}
				q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				r = *(*int32)(unsafe.Add(a, _consts[16]))
				if q != 0 {
					A = Fn861(m, r, q)
					a = m.M
					e = A
				} else {
					z = Fn848(m, r)
					a = m.M
					e = z
				}
				if e != 0 {
					Fn4104(m, e)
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
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 20293796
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
	J = Fn507(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4110(m, K, n)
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
	w = 16891893
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn4647(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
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
	z = 17040238
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4647(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn1534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, d, n, E, f, o, p, e, q, F, G, r, H, s, I int32
	var t, J, K, L, u, v, w, x, y, z, k, N, b, g, O, P int32
	var Q, h, A, l, R, c, i, S, T, U, j, B int32
	C = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	n = 20293796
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
	K = Fn507(m, J, n, f+12)
	a = m.M
	if K != 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4110(m, L, n)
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
	x = 17038825
	y = 16
	z = d + y
	k = 0
	N = m.G0
	b = N - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	g = Fn4647(m, x, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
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
	A = 17040238
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	i = Fn4647(m, A, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	B = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn1538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, A, e, g, n, B, C, D, b, E, F, G, H, I, J int32
	var K, h, o, p, c, q, r, i, L, N, s, O, t, P, u, Q int32
	var v, j, w, x, y, z, R, S, k, l int32
	_ = J
	d = Fn1529(m, l0)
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
	b = Fn2165(m, d, 16916522)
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
	Fn2143(m, d)
	a = m.M
c:
	if c != 0 {
		l = c
		goto d
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if s == i {
		t = i
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = O
g:
	P = Fn4117(m, t, L)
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
	Fn2143(m, j)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	if y != 0 {
		goto h
	}
	R = Fn848(m, z)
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
	Fn4114(m, g, D, 16921545)
	a = m.M
	c = C
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = f
	E = Fn2183(m, b)
	a = m.M
	if E != 0 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4107(m, g, I, 16928891, e)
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
	Fn2143(m, b)
	a = m.M
	c = h
	goto a
m:
	K = Fn867(m, g, b, f, f)
	a = m.M
	h = K
	goto n
h:
	S = Fn861(m, z, y)
	a = m.M
	k = S
	goto i
j:
	Fn4104(m, k)
	a = m.M
	goto k
}
func Fn1550(m *base.Module, l0 int32) {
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
	C = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
				Fn2143(m, d)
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
				Fn2143(m, e)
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
func Fn1560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, b, c, k, l, n, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&2 == 0 {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, h, 16788557)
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
	l = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4106(m, n, l, 20276752)
	a = m.M
	d = k
	goto a
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = 16961758
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 569
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn4107(m, E, F, 16881121, c)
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
	p = Fn2363(m, z, f<<2)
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
	A = Fn4136(m)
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
	Fn2143(m, l1)
	a = m.M
	t = -1
	goto h
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l1 == 20199788 {
		h = 1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if t != 20190420 {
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
	if l2 == 20199788 {
		j = 1
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if B != 20190420 {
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
	aa = Fn1568(m, l0, Y, Z)
	a = m.M
	q = aa
e:
	m.G0 = b + 16
	return q
j:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, s, R, 16944509)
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
	x = Fn504(m, l1, 0)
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
	Fn4114(m, A, W, 16944509)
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
	F = Fn504(m, l2, 0)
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
func Fn1593(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3269
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4107(m, p, q, 16881121, b)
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
func Fn1646(m *base.Module, l0 int32) int32 {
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
	return j<<4 + 20253584
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, s, 16871289)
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
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == u {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = v
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = w + -1
	Fn2196(m, g)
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
	e = Fn2371(m, l<<2+12)
	a = m.M
	if e == 0 {
		x = Fn4136(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n + 1
k:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto h
i:
	l = b
	goto j
}
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, c, l, B, C, D, E, n, F, d, e, G, f, g, H, I int32
	var o, p, q, j, r, s, b, J, K, L, N, t, u, v, w, k int32
	var x, O, y, P, h, z, i int32
	A = m.G0
	c = A - 16
	m.G0 = c
	l = 20200580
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
	F = Fn1741(m, l0, l1, c+12, c+8)
	a = m.M
	if F < n {
		i = n
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	if g == G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = I + -1
	Fn2196(m, g)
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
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
	o = Fn4221(m, 20217248, 2)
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
	Fn2143(m, d)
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
	Fn2143(m, e)
	a = m.M
	h = j
	goto a
}
func Fn1744(m *base.Module, l0 int32) int32 {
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
	g = base.I32_wrap_i64(c)<<4 + 20253584
a:
	return g
d:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, L, 16871289)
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if j == G {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = I + -1
	Fn2196(m, j)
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
	l = Fn1645(m, q)
	a = m.M
	if l != 0 {
		goto m
	}
	g = 0
	goto a
i:
	f = Fn2371(m, 16)
	a = m.M
	if f == 0 {
		J = Fn4136(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
n:
	Fn2196(m, f)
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
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20])))
	if o == O {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = Q + -1
	Fn2196(m, o)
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
	h = Fn2371(m, x<<2+12)
	a = m.M
	if h == 0 {
		R = Fn4136(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < y {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = y + 1
t:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	s = h
	goto q
r:
	x = b
	goto s
}
func Fn1750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 20200580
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
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	return l
c:
	K = Fn1751(m, l0, 38, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = I + -1
	Fn2196(m, f)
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
	h = Fn1645(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
k:
	Fn2196(m, c)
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
func Fn1752(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 20200580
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
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	return l
c:
	K = Fn1751(m, l0, 94, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = I + -1
	Fn2196(m, f)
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
	h = Fn1645(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
k:
	Fn2196(m, c)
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
func Fn1753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, A, B, C, D, p, q, r, E, s, t, F, G, e, f, H int32
	var I, c, J, u, g, i, v, w, j, h, k, d, K, l int32
	var b, x, y, n, z int64
	_ = J
	o = 20200580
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
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
b:
	return l
c:
	K = Fn1751(m, l0, 124, l1)
	a = m.M
	l = K
	goto b
d:
	if uint64(b+-1073741824) < 18446744071562067969 {
		goto e
	}
	G = 0
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if f == G {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = I + -1
	Fn2196(m, f)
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
	h = Fn1645(m, j)
	a = m.M
	if h != 0 {
		goto j
	}
	d = 0
	goto a
f:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		J = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
k:
	Fn2196(m, c)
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
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, d, t, j, e, f, k, l, n, g, o, u, p, h, i int32
	var v, w, q, b, x, y, z, A, B, r int32
	_, _, _ = v, z, A
	s = m.G0
	c = s - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20194384 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if t&536870912 != 0 {
		goto a
	}
	j = 20194384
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 2497
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn4107(m, x, y, 16881121, b)
	a = m.M
	m.G0 = b + q
	r = 0
g:
	m.G0 = c + 16
	return r
a:
	A = Fn1780(m, l0, l1, l2, c+12)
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
func Fn1839(m *base.Module, l0 int32, l1 int32) int32 {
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
	if c == 20194384 {
		goto f
	}
	i = 20194384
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
	Fn4115(m, s, 16792923)
	a = m.M
	return -1
e:
	y = Fn1824(m, l0, l1, 1, 0)
	a = m.M
	return y
b:
	t = 0
	u = m.G0
	p = 16
	b = u - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4107(m, v, w, 16881121, b)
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
func Fn1840(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if c == 20194384 {
		goto f
	}
	i = 20194384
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
	Fn4115(m, t, 16792923)
	a = m.M
	return -1
e:
	q = 0
	z = Fn1824(m, l0, l1, base.B2i32(l2 != q), q)
	a = m.M
	return z
b:
	u = 0
	v = m.G0
	p = 16
	b = v - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn4107(m, w, x, 16881121, b)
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
func Fn1841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if c == 20194384 {
		goto f
	}
	i = 20194384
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
	Fn4115(m, s, 16792923)
	a = m.M
	return -1
e:
	y = Fn1824(m, l0, l1, 2, l2)
	a = m.M
	return y
b:
	t = 0
	u = m.G0
	p = 16
	b = u - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4369
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4107(m, v, w, 16881121, b)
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
func Fn1845(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, d, e, O, P, q, r, o, s, t, Q, R, u, v, b, w int32
	var S, p, T, x, f, U, g, y, h, z, A, i, B, C, D, j int32
	var E, k, F, G, l, H, I, J, V, W, n, K, X, c, L int32
	N = 0
	d = *(*int32)(unsafe.Add(a, _consts[11]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if e == N {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = P + -1
	Fn2196(m, e)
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
	q = 20191392
	r = 0
	o = *(*int32)(unsafe.Add(a, _consts[25]))
	s = *(*int32)(unsafe.Add(a, _consts[26]))
	if o&4 == r {
		v = s
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[27]))
	Q = *(*int32)(unsafe.Add(a, uint32(t+16)))
	R = *(*int32)(unsafe.Add(a, uint32(t+12)))
	u = Q + R
	v = s + u<<2 + (u+3)&-4 + 4
k:
	b = Fn4220(m, v, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != r))<<3)
	a = m.M
	if b == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = q
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = w + 1
l:
	Fn2196(m, b)
	a = m.M
	S = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if S&4 == 0 {
		goto h
	}
	Fn1892(m, b, q)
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
	Fn2143(m, h)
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
	Fn2143(m, i)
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
	n = *(*int32)(unsafe.Add(a, _consts[11]))
	K = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	if 79 < uint32(K) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = X
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = l0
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
	Fn2143(m, k)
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
	Fn2143(m, l)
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
	Fn2364(m, l0)
	a = m.M
	goto a
}
func Fn1846(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, d, e, i, j, f, k, u, l, n, b, o, p, q, r int32
	var g, s, v, t, w int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20194384 {
		goto a
	}
	h = 20194384
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto c
	}
	e = c
d:
	if e != h {
		goto e
	}
a:
	n = 0
	b = Fn1843(m, l0, n)
	a = m.M
	if b == n {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[11]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = b + -4
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | v&3
	t = o + 3824
	w = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = g
f:
	return b
b:
	goto a
c:
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if j < 1 {
		goto b
	}
	f = d + 16
	k = j
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == h {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	f = f + 4
	k = l
	goto g
e:
	i = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if i != 0 {
		e = i
		goto d
	}
	goto b
	goto a
}
func Fn1892(m *base.Module, l0 int32, l1 int32) {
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
func Fn1922(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = b<<4 + 20253584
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	if h == E {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = G + -1
	Fn2196(m, h)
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
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	I = Fn4136(m)
	a = m.M
	f = 0
	goto a
h:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		H = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	p = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = p + 1
k:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto i
j:
	s = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	t = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = t + 1
l:
	Fn2196(m, d)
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
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, d int32
	_ = i
	e = m.G0
	b = e - 16
	m.G0 = b
	if uint32(l2+-1) < 2 {
		goto a
	}
	f = Fn4244(m, 16795027, l2, 1, 2)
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
		c = 20199788
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = h
c:
	i = Fn1838(m, l0, g, c, b+12, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = j
	goto b
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	j = *(*int32)(unsafe.Add(a, _consts[32]))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	c = k
a:
	return c
}
func Fn1993(m *base.Module, l0 int32) int32 {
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
		p = *(*int32)(unsafe.Add(a, _consts[11]))
		k = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = q + -1
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = r & j
		Fn514(m, l0+16)
		a = m.M
	}
	return 0
}
func Fn2023(m *base.Module, l0 int32) {
	a := m.M
	var bt, bu, bv, bw, bx, by, n, bz, o, bA, ah, u, bB, ai, bC, v int32
	var w, x, aj, ak, bD, al, am, bE, f, an, ao, ap, aq, ar, g, as int32
	var at, bF, p, au, bG, bH, bI, y, z, av, aw, A, ax, ay, bJ, az int32
	var aA, aB, bK, bL, B, C, D, aC, aD, bM, aE, aF, q, bN, E, j int32
	var aG, aH, aI, F, G, H, aJ, aK, bO, aL, aM, I, J, aN, K, L int32
	var aO, bP, aP, aQ, b, d, N, O, bQ, r, bR, aR, P, bS, aS, bT int32
	var Q, R, S, aT, aU, bU, aV, aW, bV, h, aX, aY, aZ, a0, a1, i int32
	var a2, a3, bW, s, a4, bX, bY, bZ, T, U, a5, a6, V, a7, a8, b0 int32
	var a9, ba, bb, b1, b2, W, X, Y, bc, bd, b3, be, bf, t, b4, Z int32
	var k, bg, bh, bi, aa, ab, ac, bj, bk, b5, bl, bm, ad, ae, bn, af int32
	var ag, bo, b6, bp, bq, c, e, br, l, b7, bs int32
	bt = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	switch bt {
	case 0:
		l = 14
		goto e
	case 1:
		goto h
	default:
	}
	n = 0
	bz = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if bz != 0 {
		b = n
		goto a
	}
	switch int32(2) {
	case 0:
		goto i
	default:
		b = n
	case 2:
		goto j
	case 5:
		goto k
	}
a:
	d = b
c:
	if d != 0 {
		goto l
	}
	N = n
m:
	O = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if bQ != 0 {
		c = O
		goto b
	}
	switch int32(5) {
	case 0:
		goto n
	default:
		c = O
	case 2:
		goto o
	case 5:
		goto p
	}
b:
	e = c
d:
	if e != 0 {
		goto q
	}
	br = N
r:
	l = br
e:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if b7 != 0 {
		goto s
	}
	bs = l
t:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = bs
	return
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if bv == 1 {
		goto u
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if bx != by {
		l = 0
		goto e
	}
u:
	l = 6
	goto e
i:
	q = 1
	bN = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bN == 0 {
		b = q
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E == 0 {
		b = q
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if j+-1 < 0 {
		b = q
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aH = j<<2 + -4
	aI = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	F = aI
	G = aG + aH
	H = E + aH
	aJ = j
v:
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if aK < 2 {
		goto w
	}
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if bO != F {
		goto x
	}
w:
	aL = -4
	aM = aJ + -1
	if 0 < aM {
		F = aK * F
		G = G + aL
		H = H + aL
		aJ = aM
		goto v
	}
	b = q
	goto a
k:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bE != 0 {
		goto y
	}
	d = 1
	goto c
j:
	o = 1
	bA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bA == 0 {
		b = o
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ah == 0 {
		b = o
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if u+-1 < 0 {
		b = o
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	ai = u<<2 + -4
	bC = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = bC
	w = bB + ai
	x = ah + ai
	aj = u
z:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak < 2 {
		goto A
	}
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if bD != v {
		d = 0
		goto c
	}
A:
	al = -4
	am = aj + -1
	if 0 < am {
		v = ak * v
		w = w + al
		x = x + al
		aj = am
		goto z
	}
	b = o
	goto a
y:
	f = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an != 0 {
		goto B
	}
	if f < 2 {
		b = 1
		goto a
	}
	ao = f & 3
	ap = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aq = 0
	if uint32(f) < 4 {
		av = aq
		aw = aq
		goto C
	}
	ar = 0
	g = ap
	as = ar
	at = ar
D:
	bF = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 1
	au = 4
	bG = *(*int32)(unsafe.Add(a, uint32(g+au)))
	bH = *(*int32)(unsafe.Add(a, uint32(g+8)))
	bI = *(*int32)(unsafe.Add(a, uint32(g+12)))
	y = as + base.B2i32(p < bF) + base.B2i32(p < bG) + base.B2i32(p < bH) + base.B2i32(p < bI)
	z = at + au
	if f&2147483644 != z {
		g = g + 16
		as = y
		at = z
		goto D
	}
	if ao == 0 {
		aB = y
		goto E
	}
	av = y
	aw = z
C:
	A = ap + aw<<2
	ax = ao
	ay = av
F:
	bJ = *(*int32)(unsafe.Add(a, uint32(A)))
	az = ay + base.B2i32(1 < bJ)
	aA = ax + -1
	if aA != 0 {
		A = A + 4
		ax = aA
		ay = az
		goto F
	}
	aB = az
E:
	d = base.B2i32(aB < 2)
	goto c
B:
	if !(1 <= f) {
		d = 1
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bL = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	B = bL
	C = bK
	D = an
	aC = f
G:
	aD = *(*int32)(unsafe.Add(a, uint32(C)))
	if aD < 2 {
		goto H
	}
	bM = *(*int32)(unsafe.Add(a, uint32(D)))
	if bM != B {
		b = n
		goto a
	}
H:
	aE = 4
	aF = aC + -1
	if aF != 0 {
		B = aD * B
		C = C + aE
		D = D + aE
		aC = aF
		goto G
	}
	d = 1
	goto c
x:
	I = 1
	if j < I {
		b = I
		goto a
	}
	J = E
	aN = j
	K = aG
	L = aI
I:
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if aO < 2 {
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(J)))
	if bP == L {
		goto f
	}
	d = 0
	goto c
J:
	b = I
	goto a
f:
	aP = 4
	aQ = aN + -1
	if aQ != 0 {
		J = J + aP
		aN = aQ
		K = K + aP
		L = aO * L
		goto I
	}
	goto J
l:
	N = 2
	goto m
n:
	t = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if b4 == 0 {
		c = t
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z == 0 {
		c = t
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if k+-1 < 0 {
		c = t
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	bh = k<<2 + -4
	bi = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	aa = bi
	ab = bg + bh
	ac = Z + bh
	bj = k
K:
	bk = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bk < 2 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b5 != aa {
		goto M
	}
L:
	bl = -4
	bm = bj + -1
	if 0 < bm {
		aa = bk * aa
		ab = ab + bl
		ac = ac + bl
		bj = bm
		goto K
	}
	c = t
	goto b
p:
	bV = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bV != 0 {
		goto N
	}
	e = 1
	goto d
o:
	r = 1
	bR = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if bR == 0 {
		c = r
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aR == 0 {
		c = r
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if P+-1 < 0 {
		c = r
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	aS = P<<2 + -4
	bT = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Q = bT
	R = bS + aS
	S = aR + aS
	aT = P
O:
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if aU < 2 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	if bU != Q {
		e = 0
		goto d
	}
P:
	aV = -4
	aW = aT + -1
	if 0 < aW {
		Q = aU * Q
		R = R + aV
		S = S + aV
		aT = aW
		goto O
	}
	c = r
	goto b
N:
	h = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aX != 0 {
		goto Q
	}
	if h < 2 {
		c = 1
		goto b
	}
	aY = h & 3
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	a0 = 0
	if uint32(h) < 4 {
		a5 = a0
		a6 = a0
		goto R
	}
	a1 = 0
	i = aZ
	a2 = a1
	a3 = a1
S:
	bW = *(*int32)(unsafe.Add(a, uint32(i)))
	s = 1
	a4 = 4
	bX = *(*int32)(unsafe.Add(a, uint32(i+a4)))
	bY = *(*int32)(unsafe.Add(a, uint32(i+8)))
	bZ = *(*int32)(unsafe.Add(a, uint32(i+12)))
	T = a2 + base.B2i32(s < bW) + base.B2i32(s < bX) + base.B2i32(s < bY) + base.B2i32(s < bZ)
	U = a3 + a4
	if h&2147483644 != U {
		i = i + 16
		a2 = T
		a3 = U
		goto S
	}
	if aY == 0 {
		bb = T
		goto T
	}
	a5 = T
	a6 = U
R:
	V = aZ + a6<<2
	a7 = aY
	a8 = a5
U:
	b0 = *(*int32)(unsafe.Add(a, uint32(V)))
	a9 = a8 + base.B2i32(1 < b0)
	ba = a7 + -1
	if ba != 0 {
		V = V + 4
		a7 = ba
		a8 = a9
		goto U
	}
	bb = a9
T:
	e = base.B2i32(bb < 2)
	goto d
Q:
	if !(1 <= h) {
		e = 1
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	W = b2
	X = b1
	Y = aX
	bc = h
V:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if bd < 2 {
		goto W
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b3 != W {
		c = O
		goto b
	}
W:
	be = 4
	bf = bc + -1
	if bf != 0 {
		W = bd * W
		X = X + be
		Y = Y + be
		bc = bf
		goto V
	}
	e = 1
	goto d
M:
	ad = 1
	if k < ad {
		c = ad
		goto b
	}
	ae = Z
	bn = k
	af = bg
	ag = bi
X:
	bo = *(*int32)(unsafe.Add(a, uint32(af)))
	if bo < 2 {
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if b6 == ag {
		goto g
	}
	e = 0
	goto d
Y:
	c = ad
	goto b
g:
	bp = 4
	bq = bn + -1
	if bq != 0 {
		ae = ae + bp
		bn = bq
		af = af + bp
		ag = bo * ag
		goto X
	}
	goto Y
q:
	br = N | 4
	goto r
s:
	bs = l&9 | 16
	goto t
}
func Fn2049(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, g, 16798968)
	a = m.M
	return f
b:
	if c&32 != 0 {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, i, 16786173)
		a = m.M
		return h
	}
	b = Fn1995(m, d, l0+28)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+44))) = 1
	return b
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, g, n, o, h, p, b, q, d, f, i, j, k, l, c int32
	e = -1
	g = Fn12684(m, l1)
	a = m.M
	if e < g {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, o, 16901505)
	a = m.M
	b = n
d:
	if b == 0 {
		c = e
		goto a
	}
	q = Fn2170(m, l0, 20279184, b)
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
	p = Fn3049(m, l1, g, 1, h, h)
	a = m.M
	b = p
	goto d
b:
	Fn2143(m, b)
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
func Fn2112(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, f, j, d, e, g, h, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		f = Fn2157(m, l0, 20284132, b+12)
		a = m.M
		if f < 1 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = Fn2162(m, j)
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
					Fn2143(m, e)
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
func Fn2113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, f, j, d, e, g, h, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	if l0 != 0 {
		f = Fn2157(m, l0, 20284840, b+12)
		a = m.M
		if f < 1 {
			c = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = Fn576(m, j, l1)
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
					Fn2143(m, e)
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
func Fn2138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, c, l, E, F, n, G, d, H, e, f, I, J, o, b, p int32
	var h, q, r, s, g, K, L, i, t, u, v, w, x, y, j, z int32
	var N, A, O, k, B, C int32
	D = m.G0
	c = D - 16
	m.G0 = c
	l = 20310604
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
	e = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	if f == H {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = J + -1
	Fn2196(m, f)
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
	v = *(*int32)(unsafe.Add(a, _consts[11]))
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
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, _consts[33])) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, l)
	a = m.M
b:
	m.G0 = c + 16
	return k
c:
	k = 0
	goto a
d:
	o = Fn4221(m, 20217248, n)
	a = m.M
	if o != 0 {
		b = o
		goto e
	}
	goto c
	goto c
}
func Fn2147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, b, g, h, c, d, i, j int32
	_ = j
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn2371(m, (e+f*l1+3)&-4)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		d = *(*int32)(unsafe.Add(a, _consts[34]))
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[35]))
			j = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, 0, i)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		return b
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = Fn1131(m, g)
	a = m.M
	return h
}
func Fn2185(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4216(m, l0)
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
			n = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2189(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4216(m, l0)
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
			n = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2199(m *base.Module, l0 int32) {
	a := m.M
	var i, d, b, e, c, j, f, g, k, l, n, h, o, p, q int32
	i = Fn4216(m, l0)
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
			n = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, d, E, ah, i, ai, g, j, e, aj, F, G, ak, H, b, I int32
	var al, t, J, K, k, L, u, N, am, O, P, v, an, l, n, Q int32
	var w, R, S, ao, x, ap, aq, ar, T, as, o, at, h, p, f, au int32
	var U, V, av, W, c, X, aw, y, Y, Z, q, aa, z, ab, ax, ac int32
	var ad, A, ay, r, s, ae, B, af, ag, az, C int32
	var aA, aB, aC, aD int64
	_, _ = ao, az
	if uint32(l2) < 2097153 {
		if 4096 < uint32(l1) {
			if 32768 < uint32(l1) {
				if 2097152 < uint32(l1) {
					T = 12
					as = *(*int32)(unsafe.Add(a, uint32(l0+T)))
					o = 0
					at = m.G0
					h = at - 16
					m.G0 = h
					*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
					p = Fn2313(m, l1, l2, as, l3, h+T)
					a = m.M
					if p == o {
						C = o
					} else {
						f = *(*int32)(unsafe.Add(a, uint32(h)+12))
						if f == 0 {
							C = o
						} else {
							au = *(*int32)(unsafe.Add(a, uint32(f)))
							U = 15
							V = au << (uint(U) % 32)
							av = base.I32_div_s(f-p+-124, int32(60))
							W = p + av<<(uint(U)%32)
							c = *(*int32)(unsafe.Add(a, uint32(f+32)))
							if 32767 < uint32(c+-1) {
								q = 0
							} else {
								X = 0
								aw = base.I32_rem_u_s(W, c)
								y = c - aw
								if uint32(V) < uint32(y+c) {
									Y = X
								} else {
									Y = y
								}
								if uint32(c) <= uint32(y) {
									Z = X
								} else {
									Z = Y
								}
								q = Z
							}
							if uint32(c) < 4 {
								z = q
							} else {
								if 64 < uint32(c) {
									if uint32(c) < 513 {
										aa = c
									} else {
										aa = 0
									}
									z = q + aa
								} else {
									z = q + c*3
								}
							}
							ab = (z + 15) & -16
							*(*int32)(unsafe.Add(a, uint32(f+32))) = V - ab
							if l2 == 0 {
							} else {
								ax = int32(*(*uint8)(unsafe.Add(a, uint32(p+20))))
								if ax != 1 {
								} else {
									ac = l2 + -1
									ad = W + ab
									A = ac + ad
									if l2&ac != 0 {
										ay = base.I32_rem_u_s(A, l2)
										r = A - ay
									} else {
										r = A & (0 - l2)
									}
									s = ad + 4
									if uint32(r) <= uint32(s) {
									} else {
										if s == 0 {
										} else {
											if r == s {
											} else {
												ae = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
												if ae != 0 {
													B = -65536
												} else {
													B = -4096
												}
												if ae != 0 {
													af = 65536
												} else {
													af = 4096
												}
												ag = r&B - (s+af+-1)&B
												if ag < 1 {
												} else {
													az = 0
													aC = *(*int64)(unsafe.Add(a, _consts[37]))
													*(*int64)(unsafe.Add(a, _consts[37])) = aC + base.I64_extend_i32_u(ag)
													aD = *(*int64)(unsafe.Add(a, _consts[38]))
													*(*int64)(unsafe.Add(a, _consts[38])) = aD + 1
												}
											}
										}
									}
								}
							}
							C = f
						}
					}
					m.G0 = h + 16
					return C
				}
				ar = Fn2312(m, l0, l1, l1, l3)
				a = m.M
				return ar
			}
			aq = Fn2312(m, l0, 262144, l1, l3)
			a = m.M
			return aq
		}
		ap = Fn2312(m, l0, l1, l1, l3)
		a = m.M
		return ap
	}
	D = 4194304
	if uint32(D) < uint32(l2) {
		d = l2
	} else {
		d = D
	}
	E = 12
	ah = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	i = 0
	ai = m.G0
	g = ai - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	j = Fn2313(m, l1, d, ah, l3, g+E)
	a = m.M
	if j == i {
		x = i
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(g)+12))
		if e == 0 {
			x = i
		} else {
			aj = *(*int32)(unsafe.Add(a, uint32(e)))
			F = 15
			G = aj << (uint(F) % 32)
			ak = base.I32_div_s(e-j+-124, int32(60))
			H = j + ak<<(uint(F)%32)
			b = *(*int32)(unsafe.Add(a, uint32(e+32)))
			if 32767 < uint32(b+-1) {
				k = 0
			} else {
				I = 0
				al = base.I32_rem_u_s(H, b)
				t = b - al
				if uint32(G) < uint32(t+b) {
					J = I
				} else {
					J = t
				}
				if uint32(b) <= uint32(t) {
					K = I
				} else {
					K = J
				}
				k = K
			}
			if uint32(b) < 4 {
				u = k
			} else {
				if 64 < uint32(b) {
					if uint32(b) < 513 {
						L = b
					} else {
						L = 0
					}
					u = k + L
				} else {
					u = k + b*3
				}
			}
			N = (u + 15) & -16
			*(*int32)(unsafe.Add(a, uint32(e+32))) = G - N
			if d == 0 {
			} else {
				am = int32(*(*uint8)(unsafe.Add(a, uint32(j+20))))
				if am != 1 {
				} else {
					O = d + -1
					P = H + N
					v = O + P
					if d&O != 0 {
						an = base.I32_rem_u_s(v, d)
						l = v - an
					} else {
						l = v & (0 - d)
					}
					n = P + 4
					if uint32(l) <= uint32(n) {
					} else {
						if n == 0 {
						} else {
							if l == n {
							} else {
								Q = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
								if Q != 0 {
									w = -65536
								} else {
									w = -4096
								}
								if Q != 0 {
									R = 65536
								} else {
									R = 4096
								}
								S = l&w - (n+R+-1)&w
								if S < 1 {
								} else {
									ao = 0
									aA = *(*int64)(unsafe.Add(a, _consts[37]))
									*(*int64)(unsafe.Add(a, _consts[37])) = aA + base.I64_extend_i32_u(S)
									aB = *(*int64)(unsafe.Add(a, _consts[38]))
									*(*int64)(unsafe.Add(a, _consts[38])) = aB + 1
								}
							}
						}
					}
				}
			}
			x = e
		}
	}
	m.G0 = g + 16
	return x
}
func Fn2346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, j, b, p, c, d, e, k, l, n, o, f int32
	g = 0
	h = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < g {
		f = g
		goto a
	}
	j = i
	b = 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = p + b<<3
	d = b
d:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto e
	}
	if e != 20215524 {
		goto f
	}
e:
	k = d + 1
	if k <= j {
		c = c + 8
		d = k
		goto d
	}
b:
	f = 0
a:
	return f
f:
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if l != 0 {
		f = l
		goto a
	}
	n = d + 1
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if n <= o {
		j = o
		b = n
		goto c
	}
	goto b
	goto b
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, c, d, o, p, q, e, r, D, s, f, g, t, u, h int32
	var i, v, w, x, j, y, E, z, k, l, A, F, B, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 20214736 {
		goto a
	}
	if b == 20215312 {
		goto a
	}
	n = 20214736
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
	u = 20215312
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
		return 20200580
	}
a:
	A = 0
	F = Fn2489(m, l0, l1)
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
func Fn2554(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2560(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2600(m *base.Module, l0 int32, l1 int32) int32 {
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
	if N != 20217248 {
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
	K = 17038946
	s = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	j = Fn4647(m, K, s)
	a = m.M
	if j < s {
		k = s
		goto a
	}
	if j != 0 {
		goto i
	}
	k = 20199788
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
	q = 20310604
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
	Fn4146(m, 16962061, 40)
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
	D = *(*int32)(unsafe.Add(a, _consts[11]))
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
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	f = P + c<<3
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == O {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = R + -1
	Fn2196(m, g)
	a = m.M
	n = g
	goto g
s:
	w = Fn4136(m)
	a = m.M
	if w != 0 {
		d = w
		goto f
	}
	goto e
h:
	v = Fn4221(m, 20217248, c)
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
		Y = Fn4648(m, b+8, b+4)
		a = m.M
		k = Y
		goto a
	}
	Z = Fn4649(m, b+8, b+4, 0, j)
	a = m.M
	k = Z
	goto a
}
func Fn2602(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = b<<4 + 20253584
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
	r = Fn2161(m, C, l1, 2)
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
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == E {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = G + -1
	Fn2196(m, g)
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
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	I = Fn4136(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		H = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
m:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = y + 1
n:
	Fn2196(m, c)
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
func Fn2604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 20293796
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
	J = Fn507(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4110(m, K, n)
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
	w = 16891893
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn4647(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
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
	z = 17040238
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4647(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn2613(m *base.Module, l0 int32) {
	b := m.M
	var d, a, f, c, g int32
	var e int64
	d = -49152
	for {
		a = l0 + d
		f = 0
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[39]))) = f
		c = 20199788
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[40]))) = c
		e = 0
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[41]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[42]))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[43]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[44]))) = c
		*(*int64)(unsafe.Add(b, uint32(a)+uint32(_consts[45]))) = e
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[46]))) = c
		*(*int32)(unsafe.Add(b, uint32(a)+uint32(_consts[47]))) = f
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
func Fn2624(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn2371(m, f+n)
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
			Fn4217(m, b)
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
			Fn2196(m, b)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		} else {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2196(m, b)
			a = m.M
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if F&4 == 0 {
		} else {
			Fn1892(m, b, l0)
			a = m.M
		}
		c = b
	} else {
		C = Fn4136(m)
		a = m.M
		c = C
	}
	if c == 0 {
	} else {
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if G&64 == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, _consts[11]))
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
func Fn2661(m *base.Module, l0 int32) int32 {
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
	d = 16918435
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[6]))
	k = Fn4102(m, j, d, b)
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
	d = 16924610
	goto b
}
func Fn2682(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = 0
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn2820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4115(m, X, 16925457)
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
	e = Fn506(m, G)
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
	av = Fn1998(m, l0, i, l2)
	a = m.M
	r = av
d:
	m.G0 = b + 16
	return r
f:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Y = Fn4244(m, 16966644, f, u, u)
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
	I = Fn1655(m, e)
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
	ao = Fn4117(m, K, an)
	a = m.M
	if ao == am {
		goto b
	}
	Fn4108(m, q)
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
	Fn2143(m, e)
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
	as = Fn4107(m, q, H, 16872193, k)
	a = m.M
	goto b
n:
	L = -2147483648
	goto o
}
func Fn2874(m *base.Module, l0 int32, l1 int32) int32 {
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
	b = l1<<4 + 20253584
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
	l = Fn2719(m, 20279700, d+8, 2)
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
	Fn2143(m, b)
	a = m.M
	i = l
	goto b
c:
	if 2147483646 < uint32(l1+1073741823) {
		goto e
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = y + -1
	Fn2196(m, g)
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
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto h
	}
	A = Fn4136(m)
	a = m.M
	b = 0
	goto a
f:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		z = Fn4136(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = n + 1
i:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto g
h:
	q = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = r + 1
j:
	Fn2196(m, c)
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
func Fn2996(m *base.Module, l0 int32) {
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
	Fn2143(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if f != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = l0
	return
b:
	return
c:
	Fn2364(m, l0)
	a = m.M
	goto b
}
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, c, k, l, n, o, p, e, ao, ap, q, aq, ar, as, r, s int32
	var t, u, v, w, x, y, z, A, at, B, C, au, av, D, E, F int32
	var aw, G, ax, ay, H, I, az, J, aA, K, f, g, aB, b, d, L int32
	var N, O, P, Q, h, aC, aD, R, aE, aF, aG, S, T, U, V, W int32
	var X, Y, Z, aa, ab, aH, ac, ad, aI, aJ, ae, af, ag, aK, ah, aL int32
	var aM, ai, aj, aN, ak, aO, al, i, am, an int32
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j != 20226624 {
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
	if j != 20190420 {
		goto l
	}
	g = 0
	aB = Fn1681(m, l1, g, l0, g, g)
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
	Fn3043(m, az, H, l1, I, c)
	a = m.M
	J = l0 + 20
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + c
	K = I
	goto d
c:
	G = -1
	ax = Fn2995(m, l0, c, e)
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
	b = Fn2151(m, l1)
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
	Fn2143(m, b)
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
	Fn3043(m, aN, ai, b, aj, d)
	a = m.M
	ak = l0 + 20
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + d
	al = aj
	goto i
h:
	ah = -1
	aL = Fn2995(m, l0, d, h)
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
func Fn3004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, K, d, L, b, c, g, h, i, j, k, e, N, O, l, P int32
	var Q, R, n, o, p, q, r, s, t, u, v, w, S, x, y, T int32
	var U, z, A, B, V, C, W, X, D, E, Y, F, Z, G, f, H int32
	var I int32
	if l1 == 0 {
		J = Fn3005(m, l0, 17000145, 6)
		a = m.M
		return J
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == 20190420 {
		d = 0
		L = Fn1681(m, l1, d, l0, d, d)
		a = m.M
		return L
	}
	b = Fn2152(m, l1)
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
	Fn2143(m, b)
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
	Fn3043(m, Y, D, b, E, c)
	a = m.M
	F = l0 + 20
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + c
	G = E
	goto e
d:
	C = -1
	W = Fn2995(m, l0, c, e)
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
func Fn3026(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[52]))))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<8|l0&127<<1)+uint32(_consts[53]))))
		b = f
	}
	c = b << 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if g&64 == 0 {
		return d + l0
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&65535<<2)+uint32(_consts[56])))
	return h
}
func Fn3027(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, c, d, g, h int32
	if 1114111 < uint32(l0) {
		b = 0
	} else {
		e = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(l0)>>6)&67108862)+uint32(_consts[52]))))
		f = int32(*(*uint16)(unsafe.Add(a, uint32(e<<8|l0&127<<1)+uint32(_consts[53]))))
		b = f
	}
	c = b << 4
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if g&64 == 0 {
		return d + l0
	}
	h = *(*int32)(unsafe.Add(a, uint32(d&65535<<2)+uint32(_consts[56])))
	return h
}
func Fn3106(m *base.Module, l0 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	if Q == P {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	T = Fn3049(m, l0, f, R, S, 0)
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
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	if D != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
		V = Fn3078(m, l0, f, D, U)
		a = m.M
		return V
	}
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	E = 1
	if c == 0 {
		s = E
		goto e
	}
	W = Fn12697(m, c, 17244904)
	a = m.M
	if W == 0 {
		s = E
		goto e
	}
	X = Fn12697(m, c, 17244932)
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
	af = Fn12684(m, l0)
	a = m.M
	if f == af {
		goto m
	}
l:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, ah, 16913726)
	a = m.M
	d = ag
a:
	m.G0 = b + 48
	return d
e:
	h = s
	goto d
k:
	Y = Fn12697(m, c, 17244996)
	a = m.M
	if Y == 0 {
		h = 3
		goto d
	}
	Z = Fn12697(m, c, 17245028)
	a = m.M
	if Z == 0 {
		h = 4
		goto d
	}
	aa = Fn12697(m, c, 17245056)
	a = m.M
	if aa == 0 {
		h = 5
		goto d
	}
	ab = Fn12697(m, c, 17245124)
	a = m.M
	if ab == 0 {
		h = 6
		goto d
	}
	ac = Fn12697(m, c, 17245180)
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
	ai = Fn5223(m, l0, b+44, b+40, b+36, 0, h)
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
	ao = Fn4136(m)
	a = m.M
	d = 0
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ar = Fn3046(m, ap, aq)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2360(m, as)
	a = m.M
	d = ar
	goto a
p:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, an, 16869622)
	a = m.M
	d = am
	goto a
q:
	G = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = G + 1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = 16929783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	j = 0
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	k = Fn866(m, ak, 16836846, b)
	a = m.M
	if k == j {
		d = j
		goto a
	}
	al = Fn3805(m, k)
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
	Fn2143(m, k)
	a = m.M
	d = j
	goto a
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4114(m, k, E, 16921545)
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
	O = Fn3162(m, l0, z, N)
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
	Fn2143(m, b)
	a = m.M
d:
	return O
a:
	b = e
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20188816 {
		goto j
	}
	if n != 20217248 {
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
	f = Fn570(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4120(m, q, F)
	a = m.M
	if G == p {
		e = p
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, q, I, 16928623)
	a = m.M
	b = H
	goto c
l:
	g = 0
	c = Fn1557(m, g)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	h = Fn1574(m, c, f)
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
	Fn2143(m, f)
	a = m.M
	e = d
	goto a
e:
	Fn2143(m, w)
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
func Fn3215(m *base.Module, l0 int32) int32 {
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return 0
		}
		i = int32(*(*uint8)(unsafe.Add(a, uint32(b+c+20))))
		*(*int32)(unsafe.Add(a, uint32(e))) = c + 1
		return i*24 + 20303428
	}
	return 0
}
func Fn3221(m *base.Module, l0 int32) int32 {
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
		l = Fn4102(m, k, 16978213, b)
		a = m.M
		c = j
	}
	m.G0 = b + 16
	return c
}
func Fn3249(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4114(m, k, E, 16921545)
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
	O = Fn3162(m, l0, z, N)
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
	Fn2143(m, b)
	a = m.M
d:
	return O
a:
	b = e
	goto c
f:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20188816 {
		goto j
	}
	if n != 20217248 {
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
	f = Fn570(m, l1)
	a = m.M
	if f != 0 {
		goto l
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = Fn4120(m, q, F)
	a = m.M
	if G == p {
		e = p
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, q, I, 16928623)
	a = m.M
	b = H
	goto c
l:
	g = 0
	c = Fn1557(m, g)
	a = m.M
	if c == g {
		d = g
		goto b
	}
	h = Fn1574(m, c, f)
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
	Fn2143(m, f)
	a = m.M
	e = d
	goto a
e:
	Fn2143(m, w)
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
func Fn3336(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, i, c, f, j, b, k, g, h int32
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		f = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1217(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if c != 0 {
		f = c
		goto a
	}
	return 0
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn1219(m, l0, j, f, l1)
	a = m.M
	if b == 0 {
		return 0
	}
	k = Fn3328(m, b)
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
	Fn2143(m, b)
	a = m.M
b:
	return k
}
func Fn3342(m *base.Module, l0 int32) int32 {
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
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	u = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	g = u + -1
	c = t + g*28
	h = c + 91548
	if 10 < uint32(g) {
		goto c
	}
	i = c + 97240
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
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
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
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
	f = Fn2170(m, b, l1, l2)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, g, 16804332)
	a = m.M
	return -1
}
func Fn3359(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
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
	f = Fn570(m, b)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
a:
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, h, 16804332)
	a = m.M
	return g
}
func Fn3363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, h, o, p, q, r, f, i, c, s, j, d, g, e, k int32
	var l int32
	_ = r
	if l3 == 0 {
		goto c
	}
	n = m.G0
	b = n - 16
	m.G0 = b
	h = 1
	if l3 == 0 {
		f = h
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if o == 0 {
		f = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16907222
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn4102(m, q, 16806973, b)
	a = m.M
	f = p
a:
	m.G0 = b + 16
	if f == 0 {
		return 0
	}
c:
	i = l2 & 2147483647
	if i == 0 {
		goto d
	}
	c = 0
	s = Fn4244(m, 16907222, i, c, c)
	a = m.M
	if s == c {
		l = c
		goto e
	}
d:
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 20199788 {
		e = j
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if g < 1 {
		e = j
		goto b
	}
	if 1073741823 < uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
f:
	e = d
b:
	if e != 0 {
		goto g
	}
	k = 20199788
h:
	l = k
e:
	return l
g:
	k = e
	goto h
}
func Fn3378(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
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
	f = Fn2162(m, b)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, g, 16804332)
	a = m.M
	return -1
}
func Fn3404(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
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
	f = Fn500(m, b)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, g, 16804332)
	a = m.M
	return -1
}
func Fn3405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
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
	f = Fn576(m, b, l1)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
a:
	g = *(*int32)(unsafe.Add(a, _consts[64]))
	Fn4115(m, g, 16804332)
	a = m.M
	return -1
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, p, g, q, b, e, r, h, i, c, j, k, d, l, n int32
	f = Fn12684(m, l1)
	a = m.M
	if -1 < f {
		g = 0
		q = Fn3049(m, l1, f, 1, g, g)
		a = m.M
		b = q
	} else {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, p, 16901505)
		a = m.M
		b = o
	}
	if b != 0 {
		e = 0
		r = *(*int32)(unsafe.Add(a, _consts[65]))
		if l0 != 0 {
			h = l0
		} else {
			h = r
		}
		i = 0
		c = Fn3415(m, b, h, l2, i, i)
		a = m.M
		if c != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
				d = e
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = k
				if k != 0 {
					d = e
				} else {
					Fn2143(m, c)
					a = m.M
					d = e
				}
			}
		} else {
			d = -1
		}
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		return d
	}
	return -1
}
func Fn3485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, t, 16861281)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, v, 16861322)
		a = m.M
		return u
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var t, u, v, w, g, d, h, i, j, x, y, c, k, e, f, l int32
	var n, o, p, q, z, A, r, b, s int32
	if l0 == 0 {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, u, 16876057)
		a = m.M
		return t
	}
	if l1 == 0 {
		v = 0
		w = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, w, 16876092)
		a = m.M
		return v
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < uint32(j) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = y
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	z = Fn4136(m)
	a = m.M
	b = z
e:
	if b == 0 {
		return 0
	}
	s = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+s))) = l0
	return b
c:
	A = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, t, 16964060)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, v, 16964024)
		a = m.M
		return u
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, t, 16952185)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, v, 16952149)
		a = m.M
		return u
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 25
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, t, 16923758)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, v, 16923725)
		a = m.M
		return u
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l6+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 26
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l6+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l6+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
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
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, g, d, h, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, t, 16809579)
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
	w = Fn4136(m)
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
	c = Fn2361(m, 8208)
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
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, c, i, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20226624 {
		goto b
	}
	if b != 20155376 {
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, h, 16860870)
		a = m.M
		return -1
	}
b:
	if l0 == 20199788 {
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = c
		return c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	d = Fn1566(m, i, l0)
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
	Fn2143(m, l0)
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
func Fn3552(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	w = Fn2658(m, b, 74)
	a = m.M
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn3572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[9]))
	n = Fn4102(m, l, 16984819, b)
	a = m.M
	e = -1
a:
	m.G0 = b + 16
	return e
b:
	o = m.G0
	c = o - 16
	m.G0 = c
	p = Fn1652(m, l0, c+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		d = p
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, r, 16791302)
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
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, d, e, f int32
	g = base.B2i32(l0 == 20199788)
	if l0 == 20199788 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 20226624 {
		i = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, i, 16860835)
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
	c = Fn1566(m, j, l0)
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
	Fn2143(m, l0)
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
func Fn3600(m *base.Module, l0 int32) {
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
	Fn2143(m, d)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if l == 0 {
		goto i
	}
	Fn2364(m, l)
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
	Fn2143(m, e)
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
	Fn2143(m, f)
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
	Fn2143(m, g)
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
	Fn2143(m, h)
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
	Fn2143(m, i)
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
	Fn2364(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if y == 0 {
		goto k
	}
	Fn2364(m, y)
	a = m.M
k:
	z = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if z == 0 {
		goto l
	}
	Fn2364(m, z)
	a = m.M
l:
	Fn2364(m, b)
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
	Fn2143(m, c)
	a = m.M
h:
	return
}
func Fn3616(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, y, n, b, d, o, z, p, A, q, B, e, f, g, r, C int32
	var s, D, t, E, h, i, j, u, F, v, G, w, H, k, l, I int32
	var J, K, x int32
	_ = K
	c = 0
	y = m.G0
	n = 16
	b = y - n
	m.G0 = b
	d = 16921210
	o = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	if o&64 == c {
		e = c
		goto b
	}
	z = Fn12684(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z != p {
		e = c
		goto b
	}
	if o&32 == 0 {
		goto e
	}
	q = l0 + 20
f:
	B = Fn12674(m, q, d, p)
	a = m.M
	e = base.B2i32(B == 0)
b:
	if e != 0 {
		l = d
		goto a
	}
	f = 16910450
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&64 == g {
		h = g
		goto c
	}
	C = Fn12684(m, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C != s {
		h = g
		goto c
	}
	if r&32 == 0 {
		goto g
	}
	t = l0 + 20
h:
	E = Fn12674(m, t, f, s)
	a = m.M
	h = base.B2i32(E == 0)
c:
	if h != 0 {
		l = f
		goto a
	}
	i = 16916646
	j = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == j {
		k = j
		goto d
	}
	F = Fn12684(m, i)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if F != v {
		k = j
		goto d
	}
	if u&32 == 0 {
		goto i
	}
	w = l0 + 20
j:
	H = Fn12674(m, w, i, v)
	a = m.M
	k = base.B2i32(H == 0)
d:
	if k != 0 {
		l = i
		goto a
	}
	x = 1
k:
	m.G0 = b + 16
	return x
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = Fn4102(m, J, 16794648, b)
	a = m.M
	x = I
	goto k
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	q = A
	goto f
g:
	D = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	t = D
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	w = G
	goto j
}
func Fn3630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, i, e, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch f + -1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
a:
	return 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 0 {
		goto a
	}
	j = Fn3629(m, e, l1, l2)
	a = m.M
	if j != 0 {
		goto a
	}
	return 0
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
		goto a
	}
	i = Fn3629(m, d, l1, l2)
	a = m.M
	if i != 0 {
		goto a
	}
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		goto e
	}
	g = Fn3629(m, b, l1, l2)
	a = m.M
	if g == 0 {
		return 0
	}
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto a
	}
	h = Fn3629(m, c, l1, l2)
	a = m.M
	if h != 0 {
		goto a
	}
	return 0
}
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, e, t, f, u, g, v, h, b, i, j, w, k, l int32
	var n, o, p, q, c int32
	if l1 != 0 {
		goto d
	}
	d = 0
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if e == d {
		f = d
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = t
e:
	u = Fn4117(m, f, r)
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
	Fn2143(m, b)
	a = m.M
a:
	c = 1
b:
	return c
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	k = Fn1566(m, w, l1)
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
	Fn2143(m, l1)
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
	Fn2143(m, l1)
	a = m.M
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 22
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	goto a
}
func Fn3651(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
func Fn3656(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
func Fn3661(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
				Fn2143(m, c)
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
func Fn3691(m *base.Module, l0 int32, l1 int32) int32 {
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
	e = Fn3779(m, s)
	a = m.M
	if e != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if t != 0 {
		goto m
	}
	return 20199788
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
	u = 20199788
o:
	return u
n:
	u = 0
	goto o
}
func Fn3695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, b, k, g, f, l, n, h, i, d int32
	e = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	b = Fn1648(m, l1)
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
		n = Fn5017(m, l, 16947691, 16986242, c)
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
					Fn2143(m, b)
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
func Fn3773(m *base.Module) int32 {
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
	c = Fn4124(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1400(m, x&-2)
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
	Fn2143(m, c)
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
	Fn2143(m, f)
	a = m.M
c:
	e = 0
	goto a
b:
	goto h
g:
	Fn4104(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto b
}
func Fn3892(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn3852(m, l0, b+16, 20276856, 1)
	a = m.M
	if h == c {
		f = c
	} else {
		l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = n
		d = -1
		i = Fn3852(m, l0, b, 20282984, 2)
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
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn2993(m, h)
	a = m.M
	A = Fn3064(m, h, l2, l3)
	a = m.M
	if -1 < A {
		goto f
	}
	Fn2997(m, e+12)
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
	l = Fn4158(m, i, j, 0)
	a = m.M
	if l != 0 {
		c = l
		goto c
	}
	n = 20199788
	o = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < o {
		c = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = o + 1
	c = n
c:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = E + k
	*(*int32)(unsafe.Add(a, uint32(b+20))) = D
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	f = Fn4646(m, 17031376, b)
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
	Fn2143(m, d)
	a = m.M
b:
	m.G0 = g + 16
	return -1
f:
	B = Fn3010(m, e+12)
	a = m.M
	d = B
	goto g
d:
	Fn2143(m, v)
	a = m.M
	goto a
h:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4106(m, H, I, f)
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
	Fn2143(m, c)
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
func Fn3930(m *base.Module, l0 int32) int32 {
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
	Fn4114(m, p, G, 16921545)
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
	Fn4146(m, 16961758, 3235)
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
	c = Fn1557(m, e)
	a = m.M
	if c == e {
		f = e
		goto a
	}
	g = Fn1574(m, c, n)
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
	Fn2143(m, c)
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
	Fn2143(m, g)
	a = m.M
f:
	f = c
	goto a
e:
	Fn2143(m, b)
	a = m.M
	d = C
	goto b
l:
	k = Fn569(m, b)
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
	h = Fn1585(m, b, v, v)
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
	Fn2143(m, h)
	a = m.M
g:
	i = 0
	goto d
}
func Fn3974(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn4244(m, 16797906, l2, j, 1)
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
	if C == 20234568 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, D, 16951150)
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
	H = *(*int32)(unsafe.Add(a, _consts[69]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4106(m, I, H, l0)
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
	s = Fn4292(m, F, l0, b+q)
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
func Fn4072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, i, z, A, j, B, d, k, C, l, f, n, o, D, b, p int32
	var q, e, g, E, F, r, G, H, s, I, J, t, K, c, L, u int32
	var v, N, w, x, y int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if h == 0 {
		goto c
	}
	i = Fn12684(m, h)
	a = m.M
	if -1 < i {
		goto f
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, A, 16901505)
	a = m.M
	d = z
g:
	if d != 0 {
		goto h
	}
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	l = C + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if f == k {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	D = m.G0
	b = D - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q != 0 {
		goto j
	}
	e = p
k:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = Fn12678(m, g, 16836978)
	a = m.M
	if E == 0 {
		goto d
	}
	F = Fn12678(m, g, 16966911)
	a = m.M
	if F == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	G = Fn3069(m, 16860425, b+32)
	a = m.M
	c = G
a:
	m.G0 = b + 48
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4106(m, L, l1, c)
	a = m.M
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		y = c
		goto e
	}
b:
	return
e:
	Fn2143(m, y)
	a = m.M
	goto b
h:
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4106(m, N, l1, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto b
	}
	y = d
	goto e
f:
	j = 0
	B = Fn3049(m, h, i, 1, j, j)
	a = m.M
	d = B
	goto g
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t != 0 {
		goto m
	}
	c = 20199788
	goto a
j:
	e = q
	goto k
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if s == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	I = Fn3069(m, 16860428, b)
	a = m.M
	c = I
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	H = Fn3069(m, 16858313, b+16)
	a = m.M
	c = H
	goto a
n:
	J = Fn3051(m, e)
	a = m.M
	c = J
	goto a
m:
	K = Fn3051(m, t)
	a = m.M
	c = K
	goto a
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
			k = *(*int32)(unsafe.Add(a, _consts[70]))
			Fn4115(m, k, 16955982)
			a = m.M
			f = -1
		}
		g = f
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1773
	*(*int64)(unsafe.Add(a, uint32(i))) = g
	c = Fn2358(m, 1, 8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	if c != 0 {
		*(*int32)(unsafe.Add(a, uint32(l2+20))) = 1501
		l = Fn1340(m, l1)
		a = m.M
		*(*float64)(unsafe.Add(a, uint32(c))) = l
		return 0
	}
	return -1
}
func Fn4091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, g, A, e, B, h, C, D, E, i, F, c, G, t, H, j int32
	var I, n, b, J, K, L, f, u, N, o, p, v, O, q, k, P int32
	var w, r, Q, R, x, S, s, T, d, U, y, V, l, W int32
	_ = P
	z = *(*int32)(unsafe.Add(a, uint32(l0+3672)))
	if z == 0 {
		Fn4761(m, l0)
		a = m.M
		return
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16797950, 17038996)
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
	Fn4724(m, b, u)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+3724))) = b
	N = *(*int32)(unsafe.Add(a, uint32(b+108)))
	*(*int32)(unsafe.Add(a, uint32(f+3728))) = N
	o = Fn4792(m, b)
	a = m.M
	if o == u {
		goto i
	}
	p = o
j:
	Fn4799(m, p)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if v != 0 {
		p = v
		goto j
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(f+3720)))
	Fn4801(m, O)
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
	Fn4610(m, q)
	a = m.M
m:
	Fn4793(m, o, 0)
	a = m.M
	r = b + 8
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn4415(m, Q)
	a = m.M
	Fn4726(m, b)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn4412(m, R)
	a = m.M
	Fn4727(m, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	Fn4814(m, x)
	a = m.M
	Fn4761(m, x)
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
	Fn4008(m, d)
	a = m.M
p:
	y = d + 16
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = V & -17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l
	*(*int32)(unsafe.Add(a, _consts[11])) = l
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	W = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4268(m, W, d, l)
	a = m.M
o:
	if s == 0 {
		goto q
	}
	Fn4780(m, s)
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
	Fn4008(m, c)
	a = m.M
s:
	t = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H & -17
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = j
	*(*int32)(unsafe.Add(a, _consts[11])) = j
	*(*int32)(unsafe.Add(a, _consts[4])) = j
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4268(m, I, c, j)
	a = m.M
r:
	if i == 0 {
		goto t
	}
	Fn4780(m, i)
	a = m.M
t:
	n = c
	b = i
	goto a
f:
	e = Fn4779(m, l0, 2)
	a = m.M
	if e == 0 {
		goto c
	}
	B = Fn5114(m)
	a = m.M
	h = e + 16
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = C | 2
	*(*int32)(unsafe.Add(a, uint32(e+108))) = B
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	if D != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = e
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
	Fn4733(m, 16867455, 16922710)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn4733(m, 16867455, 16791515)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = 0
	goto l
}
func Fn4097(m *base.Module, l0 int32) {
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
				r = Fn4034(m, l, n)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(s+b)))
				Fn2360(m, t)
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
	Fn2364(m, q)
	a = m.M
	Fn2360(m, l0)
	a = m.M
	return
}
func Fn4195(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if base.B2i32(l1 == 1778)&c != 0 {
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
func Fn4214(m *base.Module, l0 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 16962569
	b = *(*int32)(unsafe.Add(a, _consts[72]))
	q = Fn12633(m, b, 17054130, c+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 16898090
	r = Fn12633(m, b, 17053966, c+48)
	a = m.M
	s = Fn12619(m, b)
	a = m.M
	t = Fn12645(m, 16953913, 16, 1, b)
	a = m.M
	u = Fn12619(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 16861974
	v = Fn12633(m, b, 16860552, c+16)
	a = m.M
	w = Fn12636(m, 10, b)
	a = m.M
	x = Fn12619(m, b)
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
	y = Fn12633(m, b, 17057563, c)
	a = m.M
d:
	B = Fn12619(m, b)
	a = m.M
	g = 16954709
	Fn4733(m, g, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[11]))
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
	z = Fn12624(m, b)
	a = m.M
	Fn5173(m, z, l0+(f<<17>>31-base.B2i32(f&24 != 0))<<3)
	a = m.M
	Fn2142(m, l0)
	a = m.M
	A = Fn12636(m, 10, b)
	a = m.M
	goto d
}
func Fn4217(m *base.Module, l0 int32) {
	a := m.M
	var c, b, e, i, f, g, j, k, h, l, d, n, o int32
	*(*int64)(unsafe.Add(a, uint32(l0+-8))) = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	b = *(*int32)(unsafe.Add(a, uint32(c+8)))
	e = b + 3752
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	f = i + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	g = *(*int32)(unsafe.Add(a, uint32(b+3748)))
	if f <= g {
		goto a
	}
	if g == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+3732)))
	if j == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+3808)))
	if k != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if h == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if l != 0 {
		goto a
	}
b:
	d = c + 12
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n&16 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = o | 16
a:
	return
}
func Fn4222(m *base.Module, l0 int32, l1 int32) int32 {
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
		g = Fn2373(m, l0-b, b+e)
		a = m.M
		if g != 0 {
			h = g + b
			*(*int32)(unsafe.Add(a, uint32(h+8))) = l1
			return h
		}
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1131(m, n)
		a = m.M
		return o
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn1131(m, k)
	a = m.M
	return l
}
func Fn4307(m *base.Module, l0 int32) {
	a := m.M
	var n, e, c, f, d, o, g, h, p, q, r, i, s, t, u, j int32
	var b, k, l, v, w int32
	n = *(*int32)(unsafe.Add(a, _consts[11]))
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
			r = *(*int32)(unsafe.Add(a, _consts[11]))
			i = r + 3824
			s = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = s + -1
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = t & 1
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if u == 0 {
		} else {
			Fn3366(m, l0)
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
					Fn2143(m, b)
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
func Fn4317(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, q, i, j, r, s, t, k, u, v, f, l int32
	var b, n, o, p, w, x int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		i = q & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = r&3 | i
		s = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = s
		t = *(*int32)(unsafe.Add(a, _consts[11]))
		k = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	if c < 1 {
	} else {
		f = c<<2 + l0 + 12
		l = c + 1
		for {
			b = *(*int32)(unsafe.Add(a, uint32(f)))
			if b == 0 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < n {
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = o
					if o != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			}
			p = l + -1
			if 1 < uint32(p) {
				f = f + -4
				l = p
				continue
			}
			break
			break
		}
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+160)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn4350(m *base.Module, l0 int32) {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn4383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, V, c, W, X, g, k, Y, Z, aa, ab, ac, r, s, f int32
	var ad, t, u, ae, v, af, w, x, ag, y, z, A, ah, l, B, d int32
	var ai, n, C, h, D, E, F, G, aj, H, I, ak, al, am, J, K int32
	var L, i, N, O, o, P, e, an, p, Q, j, R, S, T, U, ao int32
	var ap int32
	_, _ = ag, ah
	q = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, uint32(V+3848)))
	if c == 0 {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if W != 20191392 {
		goto j
	}
	X = m.G0
	g = X - 16
	m.G0 = g
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if Y&32 != 0 {
		goto k
	}
	if k == 20194384 {
		goto l
	}
	Z = Fn2626(m, k, 20194384)
	a = m.M
	if Z == 0 {
		goto m
	}
l:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aa, 16880755)
	a = m.M
d:
	m.G0 = g + 16
	if b == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	B = l + 88
	d = *(*int32)(unsafe.Add(a, uint32(B)))
	if d != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b
f:
	return
i:
	ao = *(*int32)(unsafe.Add(a, _consts[72]))
	ap = Fn12624(m, ao)
	a = m.M
	Fn4722(m, ap, 1, 16798323, 16782772, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	aj = Fn511(m, c, l1)
	a = m.M
	if -1 < aj {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[73]))
	I = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if I != 0 {
		goto o
	}
	ak = Fn4117(m, 0, H)
	a = m.M
	J = ak
p:
	if J == 0 {
		goto c
	}
	K = 0
	L = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if i == K {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto c
	}
	Fn2143(m, i)
	a = m.M
c:
	if b == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	P = o + 88
	e = *(*int32)(unsafe.Add(a, uint32(P)))
	if e != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b
g:
	return
k:
	ab = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ab != 0 {
		goto r
	}
	goto d
m:
	Fn4146(m, 16961811, 3288)
	a = m.M
	goto d
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ac != 20226624 {
		goto s
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r != -1 {
		A = r
		goto h
	}
s:
	s = Fn2164(m, l1)
	a = m.M
	if s != -1 {
		A = s
		goto h
	}
	f = Fn4124(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f+4)))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad == t {
		goto t
	}
	Fn4104(m, f)
	a = m.M
e:
	goto d
h:
	ah = Fn1820(m, c, l1, A, 0)
	a = m.M
	goto d
t:
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if u != 20194384 {
		goto u
	}
	w = 17038132
	x = t
v:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f
	ag = Fn4102(m, x, w, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto e
	}
	Fn2143(m, f)
	a = m.M
	goto e
u:
	ae = Fn2626(m, u, 20194384)
	a = m.M
	if ae != 0 {
		goto w
	}
	v = 17038173
x:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	w = v
	x = af
	goto v
w:
	v = 17038132
	goto x
a:
	goto f
n:
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ai == 0 {
		goto y
	}
	n = l + 88
	C = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	Fn1103(m, d, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	if h == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
	goto f
y:
	*(*int32)(unsafe.Add(a, uint32(l+88))) = b
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
	goto a
o:
	al = *(*int32)(unsafe.Add(a, uint32(I+4)))
	am = Fn4117(m, al, H)
	a = m.M
	J = am
	goto p
b:
	goto g
q:
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if an == 0 {
		goto z
	}
	p = o + 88
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = Q
	Fn1103(m, e, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = e
	if j == Q {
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
	Fn2143(m, j)
	a = m.M
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(o+88))) = b
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < T {
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
	goto b
}
func Fn4389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, e, j, s, f, g, k, t, u, v, c, w, x, y int32
	var z, A, B, C, h, l, n, b, o, p, i int32
	_ = B
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l0+3856)))
	e = Fn2165(m, r, 16895759)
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
	c = Fn2165(m, e, 16873087)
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
	Fn2143(m, e)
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
	Fn4114(m, g, v, 16921545)
	a = m.M
	b = u
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	w = Fn2183(m, c)
	a = m.M
	if w != 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn4107(m, g, A, 16928891, f)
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
	Fn2143(m, c)
	a = m.M
	b = h
	goto a
g:
	C = Fn867(m, g, c, 16986242, d)
	a = m.M
	h = C
	goto h
}
func Fn4432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, t, b, u, v, w, i, x, d, j, k, c, e, f, l int32
	var y, n, z, o, A, g, p, B, q, h, C int32
	_ = x
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&16 != 0 {
		goto c
	}
	t = m.G0
	b = t - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 20199788 {
		goto d
	}
	i = 16921210
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16889587
	x = Fn4102(m, u, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
c:
	d = 0
	j = *(*int32)(unsafe.Add(a, _consts[74]))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == d {
		h = d
		goto a
	}
	c = j + 4
	e = k
f:
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l&64 == f {
		g = f
		goto b
	}
	y = Fn12684(m, e)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if y != n {
		g = f
		goto b
	}
	if l&32 == 0 {
		goto g
	}
	o = l1 + 20
h:
	A = Fn12674(m, o, e, n)
	a = m.M
	g = base.B2i32(A == 0)
b:
	if g != 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p == 0 {
		h = d
		goto a
	}
	c = c + 8
	e = p
	goto f
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	i = w
	goto e
a:
	C = Fn1647(m, h)
	a = m.M
	return C
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B != 0 {
		goto j
	}
	q = -1
k:
	h = q
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = z
	goto h
j:
	q = 1
	goto k
}
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = Fn4244(m, 16804979, l2, j, j)
	a = m.M
	if x == 0 {
		return 0
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = m.G0
	f = z - 16
	m.G0 = f
	A = Fn1652(m, y, f+12)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if B == 0 {
		d = A
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, C, 16791302)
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
	H = Fn1652(m, F, g+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if I == 0 {
		i = H
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, J, 16791302)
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
	if O == 20158664 {
		goto j
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = Fn4102(m, P, 16801168, s)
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
		S = *(*int32)(unsafe.Add(a, _consts[9]))
		T = Fn4102(m, S, 17039502, c)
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
		U = *(*int32)(unsafe.Add(a, _consts[9]))
		V = Fn4102(m, U, 16783243, u)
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
		X = *(*int32)(unsafe.Add(a, _consts[9]))
		Y = Fn4102(m, X, 16785787, c+16)
		a = m.M
		e = W
		goto a
	}
	Z = 0
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4802(m, v)
	a = m.M
	aa = Fn4511(m, o, d, h)
	a = m.M
	Fn4803(m, v)
	a = m.M
	if aa != 0 {
		goto n
	}
	w = 20199788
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
func Fn4550(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4598(m *base.Module, l0 int32) {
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
	n = Fn12503(m, i)
	a = m.M
	j = c + 76
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
	p = Fn12494(m, c+28)
	a = m.M
	q = Fn12507(m, i)
	a = m.M
g:
	return
a:
	s = *(*int32)(unsafe.Add(a, _consts[72]))
	t = Fn12624(m, s)
	a = m.M
	Fn4722(m, t, 1, 16786022, 16955051, -1)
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
func Fn4635(m *base.Module, l0 int32) float64 {
	b := m.M
	var a int32
	var c float64
	a = Fn4617(m, 8, l0)
	b = m.M
	if a != 0 {
		c = *(*float64)(unsafe.Add(b, uint32(a)))
		return c
	}
	return float64(-1)
}
func Fn4636(m *base.Module, l0 int32) int32 {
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
	f = Fn4617(m, 1, l0)
	a = m.M
	if f == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = p
	goto c
a:
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	Fn4115(m, o, 16951041)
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
	n = Fn12622(m, c)
	a = m.M
	e = n
	goto g
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
					Fn2143(m, b)
					a = m.M
				}
			}
		}
	}
	return l0
}
func Fn4650(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 20199788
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
	Fn4115(m, S, 16802932)
	a = m.M
	c = -1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if c == 1 {
		U = Fn4648(m, b+8, b+4)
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
	e = Fn2566(m, c)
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
	A = Fn4648(m, i, q)
	a = m.M
	if A != 0 {
		goto t
	}
	Fn4652(m, i, q, l, 0-s)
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
	Fn2143(m, e)
	a = m.M
	goto a
r:
	Fn4652(m, i, q, l, c)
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
	Fn4115(m, V, 16802958)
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
func Fn4683(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn4462(m, b, d, n, p)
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
func Fn4685(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn12407(m)
	a = m.M
	n = Fn12677(m, l2, 61)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = r
	s = d + 12
	C = m.G0
	b = C - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	Fn12664(m, b, 0)
	a = m.M
	K = Fn12666(m, b, 10, 1, 2147483648)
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
	H = *(*int32)(unsafe.Add(a, _consts[76]))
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
	h = *(*int32)(unsafe.Add(a, _consts[77]))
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
	z = Fn12686(m, l2, i, g)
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
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, h, o, p, i, q, d, b, e, r, s, t, u, v, w, c int32
	var j, k, x, y, f, l, n int32
	_ = x
	if l1 != 0 {
		b = l1
		goto c
	}
	g = 16996610
	h = Fn12684(m, g)
	a = m.M
	if -1 < h {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, p, 16901505)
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
	r = Fn12624(m, l0)
	a = m.M
	s = Fn12412(m, r)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = Fn4822(m)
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
	k = Fn4832(m, l0, b, l3)
	a = m.M
	if l2 == 0 {
		f = k
		goto d
	}
	x = Fn12616(m, l0)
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
	Fn2143(m, b)
	a = m.M
b:
	return f
e:
	i = 0
	q = Fn3049(m, g, h, 1, i, i)
	a = m.M
	d = q
	goto f
i:
	y = Fn4833(m, l0, b, l2, l3)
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
	v = Fn3168(m, b, 16999356)
	a = m.M
	if v == 0 {
		c = e
		goto a
	}
	w = Fn3168(m, b, 16996610)
	a = m.M
	c = base.B2i32(w == 0)
	goto a
}
func Fn4989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4115(m, z, q)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = 1
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn4156(m, A, B, C+r, D, E+r)
	a = m.M
	b = y
	goto a
f:
	l = 16967475
	f = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n&64 == f {
		g = f
		goto c
	}
	v = Fn12684(m, l)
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
	x = Fn12674(m, p, l, o)
	a = m.M
	g = base.B2i32(x == 0)
c:
	if g == 0 {
		b = c
		goto a
	}
	q = 16967461
	goto b
e:
	h = 16967475
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if i&64 == d {
		e = d
		goto d
	}
	s = Fn12684(m, h)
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
	u = Fn12674(m, k, h, j)
	a = m.M
	e = base.B2i32(u == 0)
d:
	if e == 0 {
		b = c
		goto a
	}
	q = 16967434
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
func Fn4990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, b, n, i, j, F, c, k, G, H, I, o, p, d, J int32
	var q, r, K, s, L, t, u, N, v, w, x, O, e, y, z, A int32
	var g, h, l, P, B, C, Q, D int32
	_ = N
	E = m.G0
	f = E - 16
	m.G0 = f
	b = Fn1648(m, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	D = 0
h:
	m.G0 = f + 16
	return D
g:
	n = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	j = f + n
	F = m.G0
	c = F - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if k == 20194384 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if G&536870912 != 0 {
		goto a
	}
	H = Fn2626(m, k, 20194384)
	a = m.M
	if H != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[73]))
	Fn4115(m, P, 16782304)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	D = Q
	goto h
a:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I != 20226624 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o != -1 {
		x = o
		goto f
	}
j:
	p = Fn2164(m, b)
	a = m.M
	if p != -1 {
		x = p
		goto f
	}
	d = Fn4124(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	if J == q {
		goto k
	}
	Fn4104(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto d
f:
	O = Fn1780(m, i, b, x, c+12)
	a = m.M
	if O != -3 {
		goto l
	}
	g = 0
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	l = h
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if r != 20194384 {
		goto m
	}
	t = 17038132
	u = q
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	N = Fn4102(m, u, t, c)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
	goto b
m:
	K = Fn2626(m, r, 20194384)
	a = m.M
	if K != 0 {
		goto o
	}
	s = 17038173
p:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	t = s
	u = L
	goto n
o:
	s = 17038132
	goto p
l:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		y = 0
		g = y
		h = y
		goto c
	}
	z = 1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		g = e
		h = z
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	g = e
	h = z
	goto c
}
func Fn4995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, A, d, c, b, n, o, p, q, r, s, i, t, B, e, u int32
	var C, f, D, E, g, F, G, H, I, j, v, k, w, l, x, y int32
	var z int32
	h = 0
	A = m.G0
	d = A - 32
	m.G0 = d
	c = Fn2361(m, 12)
	a = m.M
	if c == h {
		goto d
	}
	b = Fn2361(m, 8208)
	a = m.M
	if b != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
a:
	Fn2364(m, c)
	a = m.M
d:
	B = Fn4136(m)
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
	D = Fn5018(m, 16926522, 16985766, f)
	a = m.M
	if D < u {
		g = u
		goto h
	}
	E = Fn84(m, l0, l2, l1, l3, e, l4)
	a = m.M
	g = E
h:
	m.G0 = f + 16
	if g == 0 {
		j = h
		goto b
	}
	F = Fn4190(m, g, l1, d+12)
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
	Fn2364(m, k)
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
	Fn2143(m, l)
	a = m.M
c:
	Fn2364(m, e)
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
	r = Fn1557(m, p)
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
	Fn2364(m, i)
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
	I = Fn4960(m, g, l1, d+12)
	a = m.M
	j = I
	goto b
}
func Fn5007(m *base.Module, l0 int32) int32 {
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
		c = Fn3051(m, l0)
		a = m.M
		if c != 0 {
			p = Fn1798(m, d, c, e)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = g
				if g != 0 {
				} else {
					Fn2143(m, c)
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
			q = *(*int32)(unsafe.Add(a, _consts[70]))
			r = Fn4102(m, q, 16858220, b)
			a = m.M
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = s
	} else {
		o = *(*int32)(unsafe.Add(a, _consts[70]))
		Fn4115(m, o, 16924017)
		a = m.M
		i = j
	}
	m.G0 = b + 16
	return i
}
func Fn5066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, d, j, e, k, l, n, o, f int32
	var p, g, c float64
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h != 20184012 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = p
d:
	if base.F64_le(c, float64(0)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	l = *(*int32)(unsafe.Add(a, uint32(k+8)))
	*(*int32)(unsafe.Add(a, uint32(l))) = base.I32_trunc_sat_f64_u(base.F64_mul(c, float64(1e+06)))
	return 20199788
b:
	return f
a:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, o, 16909198)
	a = m.M
	f = n
	goto b
c:
	g = Fn1340(m, l1)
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
func Fn5083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, k, u, l, h, v, c, w, n, x, y, z, A, B, i, e int32
	var C, o, D, E, F, G, H, j, p, d, q, b, f, g, r, s int32
	_, _ = B, H
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(t+128)))
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(u+132)))
	h = 20539396
	v = m.G0
	c = v - 32
	m.G0 = c
	w = Fn2607(m, h)
	a = m.M
	n = Fn1800(m, w, 20295972)
	a = m.M
	if n != 0 {
		i = 0
		e = Fn1655(m, n)
		a = m.M
		if e < i {
			b = i
		} else {
			C = Fn2607(m, h)
			a = m.M
			o = Fn1800(m, C, 20296004)
			a = m.M
			if o != 0 {
				j = 0
				p = Fn1655(m, o)
				a = m.M
				if p < j {
					b = j
				} else {
					d = Fn4221(m, h, e)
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
				D = Fn4116(m)
				a = m.M
				if D != 0 {
					b = i
				} else {
					E = *(*int32)(unsafe.Add(a, _consts[78]))
					*(*int32)(unsafe.Add(a, uint32(c)+16)) = 20296004
					*(*int32)(unsafe.Add(a, uint32(c)+20)) = E
					F = 0
					G = *(*int32)(unsafe.Add(a, _consts[6]))
					H = Fn4102(m, G, 16860175, c+16)
					a = m.M
					b = F
				}
			}
		}
	} else {
		x = Fn4116(m)
		a = m.M
		if x != 0 {
			b = 0
		} else {
			y = *(*int32)(unsafe.Add(a, _consts[78]))
			*(*int32)(unsafe.Add(a, uint32(c))) = 20295972
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[6]))
			B = Fn4102(m, A, 16860175, c)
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
			f = 20199788
		}
		if k != 0 {
			g = k
		} else {
			g = 20199788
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
func Fn5113(m *base.Module) int64 {
	a := m.M
	var g, b, h, i, j, e, k, f, c, l, d, n, o int32
	var p int64
	_, _ = k, o
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[79]))
	if h != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[79])) = 1
		i = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
		if i != 0 {
		} else {
			j = 1
			*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(j)
		}
		e = 20245360
		*(*int32)(unsafe.Add(a, _consts[81])) = 0
		k = Fn12477(m, e, 20131428)
		a = m.M
		f = 28
		c = *(*int32)(unsafe.Add(a, _consts[82]))
		if c < 0 {
			d = f
		} else {
			if c&2147483646 == 2 {
				d = f
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[81]))
				*(*int32)(unsafe.Add(a, _consts[81])) = l&-2147483648 | c
				d = 0
			}
		}
		if d != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[83])) = e
		}
	}
	n = *(*int32)(unsafe.Add(a, _consts[84]))
	if n == 20542480 {
	} else {
		o = Fn12479(m, 20542480)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20542480
	p = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	m.G0 = b + 16
	return p
}
func Fn5114(m *base.Module) int32 {
	a := m.M
	var h, b, i, j, k, e, l, f, c, n, d, o, p, g int32
	_, _ = l, p
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[79]))
	if i != 0 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[79])) = 1
		j = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
		if j != 0 {
		} else {
			k = 1
			*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(k)
		}
		e = 20245360
		*(*int32)(unsafe.Add(a, _consts[81])) = 0
		l = Fn12477(m, e, 20131428)
		a = m.M
		f = 28
		c = *(*int32)(unsafe.Add(a, _consts[82]))
		if c < 0 {
			d = f
		} else {
			if c&2147483646 == 2 {
				d = f
			} else {
				n = *(*int32)(unsafe.Add(a, _consts[81]))
				*(*int32)(unsafe.Add(a, _consts[81])) = n&-2147483648 | c
				d = 0
			}
		}
		if d != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[83])) = e
		}
	}
	o = *(*int32)(unsafe.Add(a, _consts[84]))
	if o == 20542480 {
	} else {
		p = Fn12479(m, 20542480)
		a = m.M
	}
	g = 20542480
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	m.G0 = b + 16
	return g
}
func Fn5131(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5142(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	p = *(*int32)(unsafe.Add(a, _consts[85]))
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
	*(*int32)(unsafe.Add(a, _consts[76])) = r
	s = Fn12335(m, l0, e, n)
	a = m.M
	if -1 < s {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, _consts[76]))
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
func Fn5159(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, b, c, g, h, d int32
	var i int64
	e = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	c = Fn4338(m, 1776, 1777, e, 2017, b+8)
	a = m.M
	if c == e {
		d = -1
		goto a
	}
	g = Fn4337(m, l2, 2028, c)
	a = m.M
	if g != 0 {
		goto b
	}
	h = Fn4335(m, l3, l1, c)
	a = m.M
	if -1 < h {
		d = 0
		goto a
	}
b:
	Fn4342(m, c)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
}
func Fn5189(m *base.Module) {
	a := m.M
	var k, e, f, l, n, o, p, d, q, g, h, i, c, b, r, j int32
	_, _, _, _, _ = k, l, p, q, r
	k = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(f)
	if e == 0 {
		goto e
	}
	l = Fn4594(m, 20249936, -1, 0)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[89]))
	*(*int32)(unsafe.Add(a, _consts[90])) = o
f:
	p = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	q = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	g = d
h:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(g)
	if d == 1 {
		goto a
	}
	h = 20249936
	i = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if i&1 == 0 {
		goto b
	}
	c = i
i:
	if c&2 == 0 {
		goto j
	}
	Fn4673(m, h, 1904, h)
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
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	r = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	j = b
m:
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(j)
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
func Fn5248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	o = Fn4243(m, l1, l2, d, l3, 20434156, n, n, d, d, i+12)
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
	E = Fn4102(m, D, 16857036, b)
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
	T = Fn1647(m, S)
	a = m.M
	l = T
	goto c
h:
	h = Fn1670(m, j)
	a = m.M
	if h != -1 {
		goto j
	}
	F = Fn4116(m)
	a = m.M
	if F == 0 {
		goto d
	}
	c = 0
	goto a
k:
	J = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if k != 0 {
		goto l
	}
	t = 1
m:
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(t)
	if k == 0 {
		goto n
	}
	K = Fn4594(m, 20245112, -1, 0)
	a = m.M
n:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[92]))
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
	g = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	N = base.B2i32(g == 1)
	if g == 1 {
		goto q
	}
	x = g
r:
	*(*uint8)(unsafe.Add(a, _consts[91])) = uint8(x)
	if g == 1 {
		goto s
	}
	Fn4610(m, 20245112)
	a = m.M
s:
	if f != 0 {
		c = f
		goto a
	}
	O = Fn4116(m)
	a = m.M
	if O == 0 {
		goto t
	}
	c = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[9]))
	I = Fn4102(m, H, 16982087, b+16)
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
	Q = *(*int32)(unsafe.Add(a, _consts[93]))
	R = Fn4102(m, Q, 16946547, b+32)
	a = m.M
	c = P
	goto a
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, c, l3, 20434808, i, i, c, c, f+12)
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
	Fn4015(m, b+16, b+24, A)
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
	h = 20151768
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
	Fn2143(m, e)
	a = m.M
b:
	h = 20151784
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
	Fn4027(m, g, 0, b, 16963471, b)
	a = m.M
i:
	d = -1
	goto a
}
func Fn5393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn4229(m, l2, f, f, 16872135, c+12, 1)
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, n, 16930464)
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
func Fn5402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, b, g, j, c, k, h, l, n, o, e int32
	f = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 14
	g = -1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn4229(m, l2, f, f, 16872106, c+12, 1)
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, n, 16930464)
	a = m.M
	e = g
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(b)+14)))
	*(*uint16)(unsafe.Add(a, uint32(h+l1<<1))) = uint16(o)
	goto b
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, b, g, h, k, c, l, i, n, o, p, e int32
	f = 0
	j = m.G0
	d = 16
	b = j - d
	m.G0 = b
	g = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	h = -1
	k = m.G0
	c = k - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn4229(m, l2, f, f, 16872077, c+g, 1)
	a = m.M
	m.G0 = c + d
	if l == 0 {
		e = h
		goto a
	}
	if l1 < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, o, 16930464)
	a = m.M
	e = h
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i+l1<<2))) = p
	goto b
}
func Fn5414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, b, g, h, k, c, l, i, n, o, p, e int32
	f = 0
	j = m.G0
	d = 16
	b = j - d
	m.G0 = b
	g = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	h = -1
	k = m.G0
	c = k - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn4229(m, l2, f, f, 16872048, c+g, 1)
	a = m.M
	m.G0 = c + d
	if l == 0 {
		e = h
		goto a
	}
	if l1 < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, o, 16930464)
	a = m.M
	e = h
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(i+l1<<2))) = p
	goto b
}
func Fn5420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, b, g, j, c, k, h, l, n, e int32
	var o int64
	f = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	g = -1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn4229(m, l2, f, f, 16872164, c+12, 1)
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, n, 16930464)
	a = m.M
	e = g
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h+l1<<3))) = o
	goto b
}
func Fn5428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, d, b, g, h, k, c, l, i, n, o, e int32
	var p float32
	f = 0
	j = m.G0
	d = 16
	b = j - d
	m.G0 = b
	g = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	h = -1
	k = m.G0
	c = k - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn4229(m, l2, f, f, 16802292, c+g, 1)
	a = m.M
	m.G0 = c + d
	if l == 0 {
		e = h
		goto a
	}
	if l1 < 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, o, 16930464)
	a = m.M
	e = h
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	p = *(*float32)(unsafe.Add(a, uint32(b)+12))
	*(*float32)(unsafe.Add(a, uint32(i+l1<<2))) = p
	goto b
}
func Fn5430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, d, b, g, j, c, k, h, l, n, e int32
	var o float64
	f = 0
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 8
	g = -1
	j = m.G0
	c = j - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn4229(m, l2, f, f, 16802319, c+12, 1)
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
	n = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, n, 16930464)
	a = m.M
	e = g
a:
	m.G0 = b + 16
	return e
b:
	e = 0
	goto a
d:
	o = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(h+l1<<3))) = o
	goto b
}
func Fn5450(m *base.Module, l0 int32, l1 int32) int32 {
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
	d = Fn2161(m, b, l1, 2)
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
	Fn2143(m, b)
	a = m.M
b:
	if d == 0 {
		c = c + 1
		goto c
	}
	goto a
	goto a
}
func Fn5461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, e, f, g, h, i, j int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c < 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto c
	}
b:
	b = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < f {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
	return 20199788
c:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4115(m, j, 16811542)
	a = m.M
	return i
a:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2364(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	return 20199788
}
func Fn5465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	l = Fn4243(m, l2, l3, c, l4, 20437020, k, k, c, c, h+12)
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
	p = 16918435
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4102(m, H, p, d)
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
	K = Fn2626(m, s, r)
	a = m.M
	if K != 0 {
		goto d
	}
	L = Fn5437(m, l0, b)
	a = m.M
	g = L
a:
	if g == -1 {
		goto j
	}
	A = 20199788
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
	p = 16924610
	goto h
d:
	t = 20
	u = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	N = *(*int32)(unsafe.Add(a, uint32(b+t)))
	if u != N {
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, O, 16945919)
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
	R = Fn4136(m)
	a = m.M
	g = -1
	goto a
m:
	x = -1
	S = Fn5439(m, l0, w)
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
func Fn5484(m *base.Module, l0 int32) int32 {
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
					Fn2143(m, b)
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
func Fn5595(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, n, o, p, g, h, b, f, q, r, s, t, j, c, u, v int32
	var w, x, k, d, y, z, A, B, l, e int32
	_ = o
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20199196 {
		goto b
	}
	n = Fn2626(m, i, 20199196)
	a = m.M
	if n != 0 {
		goto b
	}
	o = Fn4135(m)
	a = m.M
	g = 0
f:
	h = 0
	b = Fn2641(m, h, 20440244, h, l0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	f = -1
	if b == 0 {
		e = f
		goto a
	}
	q = Fn2607(m, b)
	a = m.M
	if q != 0 {
		goto c
	}
	r = Fn2677(m, b)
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
	c = Fn2548(m, 20440264, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	if c == 0 {
		e = f
		goto a
	}
	u = Fn2607(m, c)
	a = m.M
	if u != 0 {
		goto d
	}
	v = Fn2677(m, c)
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
	d = Fn2548(m, 20440280, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = d
	if d == 0 {
		e = f
		goto a
	}
	y = Fn2607(m, d)
	a = m.M
	if y != 0 {
		goto e
	}
	z = Fn2677(m, d)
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
	s = Fn2618(m, b)
	a = m.M
	t = Fn4653(m, l0, s, b)
	a = m.M
	j = t
	goto g
d:
	w = Fn2618(m, c)
	a = m.M
	x = Fn4653(m, l0, w, c)
	a = m.M
	k = x
	goto h
e:
	A = Fn2618(m, d)
	a = m.M
	B = Fn4653(m, l0, A, d)
	a = m.M
	l = B
	goto i
}
func Fn5609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, y, z, b, A, c, e, h, i, B, j, k, l, C, n, o int32
	var D, E, F, d, p, G, q, r, s, H, t, u, I, J, v, w int32
	var K int32
	var L, N, f, O, P, x, Q, R, S, T int64
	if l2 == 3 {
		goto c
	}
	g = 3
	y = Fn4244(m, 16898298, l2, g, g)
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
	c = Fn5616(m, l0+8, A)
	a = m.M
	if c == 0 {
		goto d
	}
	L = Fn5613(m, l0)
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
	d = Fn5616(m, F+44, c)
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
	return 20199788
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
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, g, h, i, j, b, k, d, e int32
	if l2 == 4 {
		goto b
	}
	c = 4
	f = Fn4244(m, 16898335, l2, c, c)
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
	b = Fn5590(m, h, i, j)
	a = m.M
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	Fn5607(m, l0, k, b)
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
	Fn2143(m, b)
	a = m.M
a:
	return 20199788
}
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	E = Fn5665(m, l0, c+7, o, l2, e, l1)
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
	H = Fn5676(m, q, l1, f)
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
	N = Fn4136(m)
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
	Y = Fn4662(m, C|1, 29, 17056728, b)
	a = m.M
	Z = Fn12684(m, C)
	a = m.M
	k = Z
d:
	ac = Fn5648(m, l0, b+16, k)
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
	P = Fn779(m, l0+32, v)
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
func Fn5691(m *base.Module, l0 int32, l1 int32) {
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
						Fn2143(m, b)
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
func Fn5699(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5705(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn1775(m)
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
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if k == as {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96]))) = au + -1
	Fn2196(m, k)
	a = m.M
	g = k
l:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	base.MemoryFill(m, g+16, int32(0), int32(4))
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2143(m, b)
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
	c = Fn1666(m, t)
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	i = Fn4646(m, 16985779, h)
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
	Fn2143(m, c)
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
	Fn2143(m, f)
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
	aq = Fn1806(m, f, c, i)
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
	Fn2143(m, c)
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
	Fn2143(m, i)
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
	Y = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < Y {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = Y + 1
q:
	Z = 20191392
	ax = 0
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if n == ax {
		goto r
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23]))) = az + -1
	Fn2196(m, n)
	a = m.M
	e = n
s:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = d
	*(*int32)(unsafe.Add(a, uint32(e+16))) = Z
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aA = *(*int32)(unsafe.Add(a, _consts[97]))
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
	af = *(*int32)(unsafe.Add(a, _consts[11]))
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
	P = Fn4221(m, 20217248, 1)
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
	aa = Fn4221(m, 20217248, 2)
	a = m.M
	if aa != 0 {
		e = aa
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < ab {
		goto i
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = ac
	if ac != 0 {
		goto i
	}
	Fn2143(m, Z)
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
	Fn2143(m, d)
	a = m.M
	o = x
	goto d
}
func Fn5706(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn5712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, w, x, ad, y, p, q, r, ae, z, g, af, A, B, ag int32
	var s, C, ah, D, E, b, ai, h, i, aj, ak, F, f, G, H, I int32
	var J, t, K, al, L, am, c, N, O, P, Q, an, j, k, ao, ap int32
	var R, S, T, u, U, V, d, aq, ar, as, at, W, X, Y, Z, v int32
	var aa, au, ab, av, l, ac, n int32
	o = 0
	e = Fn1775(m)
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
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	if i == ai {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = ak + -1
	Fn2196(m, i)
	a = m.M
	f = i
j:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	base.MemoryFill(m, f+16, int32(0), int32(4))
	G = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2143(m, b)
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
	g = Fn1669(m, r)
	a = m.M
	if g == 0 {
		goto d
	}
	af = Fn1806(m, e, g, z)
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
	Fn2143(m, g)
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
	Fn2143(m, e)
	a = m.M
f:
	b = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b
	P = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = P + 1
o:
	Q = 20191392
	an = 0
	j = *(*int32)(unsafe.Add(a, _consts[11]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if k == an {
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23]))) = ap + -1
	Fn2196(m, k)
	a = m.M
	d = k
q:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = c
	*(*int32)(unsafe.Add(a, uint32(d+16))) = Q
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	aq = *(*int32)(unsafe.Add(a, _consts[97]))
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
	W = *(*int32)(unsafe.Add(a, _consts[11]))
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
	F = Fn4221(m, 20217248, 1)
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
	R = Fn4221(m, 20217248, 2)
	a = m.M
	if R != 0 {
		d = R
		goto q
	}
	S = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, _consts[28])) = T
	if T != 0 {
		goto g
	}
	Fn2143(m, Q)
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
	Fn2143(m, c)
	a = m.M
	l = u
	goto b
}
func Fn5720(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = Fn5020(m, q)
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
	e = b<<4 + 20253584
a:
	y = e
g:
	return y
h:
	if 1073741823 < uint32(b) {
		goto i
	}
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = F + -1
	Fn2196(m, g)
	a = m.M
	h = g
k:
	*(*int32)(unsafe.Add(a, uint32(h+12))) = b
	v = 8
	*(*int32)(unsafe.Add(a, uint32(h+v))) = v
	e = h
	goto a
i:
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto l
	}
	H = Fn4136(m)
	a = m.M
	e = 0
	goto a
j:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		G = Fn4136(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	u = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < u {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = u + 1
m:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = w + 1
n:
	Fn2196(m, c)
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
func Fn5737(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5738(m *base.Module, l0 int32) {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn5756(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5757(m *base.Module, l0 int32) {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn5764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, q, r, s, l, t, D, u, E, b, h, f, F, i, j int32
	var G, H, g, I, v, k, w, d, J, x, n, o, y, e, z, K int32
	var A, B, C int32
	_, _ = I, J
	c = Fn4221(m, 20217248, 625)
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
	e = f<<4 + 20253584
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
	A = Fn1647(m, K)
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
	p = *(*int32)(unsafe.Add(a, _consts[11]))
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
	Fn2143(m, b)
	a = m.M
	goto a
g:
	if 1073741823 < uint32(f) {
		goto i
	}
	F = 0
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if j == F {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[21]))) = H + -1
	Fn2196(m, j)
	a = m.M
	k = j
k:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = f
	w = 8
	*(*int32)(unsafe.Add(a, uint32(k+w))) = w
	e = k
	goto b
i:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto l
	}
	J = Fn4136(m)
	a = m.M
	e = 0
	goto b
j:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		I = Fn4136(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	v = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = v + 1
m:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	k = g
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = x + 1
n:
	Fn2196(m, d)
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
func Fn5826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if n == 20159388 {
		goto h
	}
	B = Fn2626(m, n, 20159388)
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
	Fn4115(m, F, 16802984)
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
	Fn4115(m, J, 16802984)
	a = m.M
	w = -1
n:
	j = w
c:
	m.G0 = b + 16
	return j
i:
	c = Fn973(m, l2)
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
	Fn2143(m, c)
	a = m.M
e:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(b))) = S
	goto a
o:
	C = Fn4116(m)
	a = m.M
	if C != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	T = Fn1340(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, O, 16785209)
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
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, e, g, h, r, i, s, j, t, k, u, l int32
	var v, w, c, x, y, z, A, B, C, D, d, E, F, G, H, I int64
	var J, K int64
	var L, N, O, n, P, o, Q float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 20159388 {
		goto c
	}
	q = Fn2626(m, f, 20159388)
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
	e = Fn973(m, l2)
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
	Fn2143(m, e)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(b))) = N
	goto a
i:
	r = Fn4116(m)
	a = m.M
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	O = Fn1340(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = O
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, u, 16785209)
	a = m.M
	l = -1
	goto h
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if n == 20159388 {
		goto h
	}
	C = Fn2626(m, n, 20159388)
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
	Fn4115(m, G, 16802984)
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
	Fn4115(m, K, 16802984)
	a = m.M
	w = -1
n:
	j = w
c:
	m.G0 = b + 16
	return j
i:
	c = Fn973(m, l2)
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
	Fn2143(m, c)
	a = m.M
e:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(b))) = T
	goto a
o:
	D = Fn4116(m)
	a = m.M
	if D != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	U = Fn1340(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = U
	goto a
l:
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, P, 16785209)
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
func Fn5847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, f, q, e, g, h, r, i, s, j, t, k, u, l int32
	var v, w, c, x, y, z, A, B, C, D, d, E, F, G, H, I int64
	var J, K int64
	var L, N, O, n, P, o, Q float64
	p = m.G0
	b = p - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if f == 20159388 {
		goto c
	}
	q = Fn2626(m, f, 20159388)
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
	e = Fn973(m, l2)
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
	Fn2143(m, e)
	a = m.M
b:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*float64)(unsafe.Add(a, uint32(b))) = N
	goto a
i:
	r = Fn4116(m)
	a = m.M
	if r != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = -4616189618054758400
		goto a
	}
	O = Fn1340(m, l2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(b))) = O
	goto a
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, u, 16785209)
	a = m.M
	l = -1
	goto h
}
func Fn5882(m *base.Module, l0 int32) {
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
		B = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	Fn514(m, l0+12)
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
		I = *(*int32)(unsafe.Add(a, _consts[11]))
		t = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	u = K + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = x
		if x != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn5900(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn5902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, c, b, f, g, h, j, k, l, d, n, e int32
	i = m.G0
	c = i - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	if l4 == 0 {
		h = l2
		goto c
	}
a:
	b = 0
	f = 1
	g = Fn4243(m, l2, l3, b, l4, 20446144, f, f, b, b, c+12)
	a = m.M
	if g == b {
		e = b
		goto b
	}
	h = g
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	k = *(*int32)(unsafe.Add(a, uint32(j+12)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	d = Fn5903(m, k, l0, l)
	a = m.M
	if d != 0 {
		goto d
	}
	e = 0
b:
	m.G0 = c + 16
	return e
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(d+101))) = uint8(n)
	e = d
	goto b
}
func Fn5961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, j, d, k, e, f, g int32
	var l, h, c float64
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	c = l
a:
	if uint64(base.I64_reinterpret_f64(c)&9223372036854775807+-4503599627370496) < 9214364837600034816 {
		goto c
	}
	f = 20151784
d:
	g = f
e:
	return g
b:
	h = Fn1340(m, l1)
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
	f = 20151768
	goto d
}
func Fn5969(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, b, c float64
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l0)<<1) {
		if base.F64_le(l0, float64(0)) == 0 {
			c = l0
		} else {
			*(*int32)(unsafe.Add(a, _consts[76])) = 18
			c = math.Float64frombits(uint64(0x7ff8000000000000))
		}
		return c
	}
	if base.F64_gt(l0, float64(0)) == 0 {
		*(*int32)(unsafe.Add(a, _consts[76])) = 18
		if base.F64_eq(l0, float64(0)) != 0 {
			b = math.Float64frombits(uint64(0xfff0000000000000))
		} else {
			b = math.Float64frombits(uint64(0x7ff8000000000000))
		}
		return b
	}
	d = Fn12585(m, l0)
	a = m.M
	return d
}
func Fn5974(m *base.Module, l0 float64) float64 {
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
	*(*int32)(unsafe.Add(z, _consts[76])) = 18
	y = math.Float64frombits(uint64(0x7ff8000000000000))
h:
	return y
e:
	*(*int32)(unsafe.Add(z, _consts[76])) = 18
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
func Fn5976(m *base.Module, l0 float64) float64 {
	a := m.M
	var d, b, c float64
	if uint64(base.I64_reinterpret_f64(l0)<<1) < 18437736874454810624 {
		goto b
	}
	if base.F64_le(l0, float64(0)) == 0 {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 18
	return math.Float64frombits(uint64(0x7ff8000000000000))
a:
	return c
b:
	if base.F64_gt(l0, float64(0)) != 0 {
		d = Fn12588(m, l0)
		a = m.M
		return d
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 18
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
func Fn6066(m *base.Module, l0 int32, l1 int32) int32 {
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
		K = Fn4594(m, c, -1, 1)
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
	Fn8113(m, b, w, int32(uint32(g)>>6))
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
	Fn8113(m, b, b+16, int32(uint32(i+e+9)>>6))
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
	Fn4673(m, c, 1904, c)
	a = m.M
b:
	D = 16
	if d != 0 {
	}
	f = Fn2371(m, 33)
	a = m.M
	if f == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	E = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < E {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = E + 1
u:
	Fn2196(m, f)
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
	Fn4733(m, 16897054, 16955051)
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
	F = Fn4136(m)
	a = m.M
	if F != 0 {
		l = F
		goto v
	}
	G = 0
	goto d
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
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
		T = Fn4594(m, c, -1, 1)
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
	Fn8113(m, b, y, int32(uint32(e)>>6))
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
	Fn8113(m, b, b+16, int32(uint32(i+d+9)>>6))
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
	Fn4673(m, c, 1904, c)
	a = m.M
b:
	k = Fn3041(m, 32, 127)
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
	Fn4733(m, 16897054, 16955051)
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
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	I = h + q
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	r = 4
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(J)>>(uint(r)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(ac)
	K = 1
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
	L = 15
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+J&L))))
	*(*uint8)(unsafe.Add(a, uint32(g+K))) = uint8(ae)
	N = 2
	af = *(*int32)(unsafe.Add(a, _consts[85]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(I+K))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(O)>>(uint(r)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(g+N))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn6080(m *base.Module, l0 int32, l1 int32) int32 {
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
		O = Fn4594(m, e, -1, 1)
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
	Fn8124(m, b, x-base.I64_extend_i32_u(g), Q+g-C, g)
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
	Fn4673(m, e, 1904, e)
	a = m.M
a:
	G = 20
	if d != 0 {
	}
	f = Fn2371(m, 37)
	a = m.M
	if f == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20155376
	H = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = H + 1
s:
	Fn2196(m, f)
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
	Fn4733(m, 16897054, 16955051)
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
	I = Fn4136(m)
	a = m.M
	if I != 0 {
		n = I
		goto t
	}
	J = 0
	goto c
}
func Fn6081(m *base.Module, l0 int32, l1 int32) int32 {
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
		W = Fn4594(m, d, -1, 1)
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
	Fn8124(m, b, z-base.I64_extend_i32_u(f), Y+f-E, f)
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
	Fn4673(m, d, 1904, d)
	a = m.M
a:
	l = Fn3041(m, 40, 127)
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
	Fn4733(m, 16897054, 16955051)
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
	ae = *(*int32)(unsafe.Add(a, _consts[85]))
	L = e + x
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	y = 4
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(N)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(af)
	O = 1
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	P = 15
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+N&P))))
	*(*uint8)(unsafe.Add(a, uint32(i+O))) = uint8(ah)
	Q = 2
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(L+O))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+int32(uint32(R)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(i+Q))) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn6097(m *base.Module, l0 int32, l1 int32) int32 {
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
		u = Fn4594(m, b, -1, 1)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8153(m, v, d)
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
	Fn4673(m, b, 1904, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < c {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, z, 16908936)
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
	Fn4733(m, 16897054, 16955051)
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
		g = A*24 + 20270004
		goto a
	}
o:
	if c == 0 {
		g = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, C, 16930143)
		a = m.M
		g = B
		goto a
	}
	e = Fn2371(m, c+17)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = r + 1
q:
	Fn2196(m, e)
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
	s = Fn4136(m)
	a = m.M
	if s != 0 {
		i = s
		goto r
	}
	l = 0
	goto b
}
func Fn6098(m *base.Module, l0 int32, l1 int32) int32 {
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
		H = Fn4594(m, b, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8153(m, I, f)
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
	Fn4673(m, b, 1904, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < 1073741823 {
		goto k
	}
	L = Fn4136(m)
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
	Fn4733(m, 16897054, 16955051)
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
	h = Fn3041(m, d<<1, 127)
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
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(F)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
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
	P = *(*int32)(unsafe.Add(a, _consts[85]))
	x = f + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(y)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	z = 1
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	A = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+y&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(S)
	B = 2
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(C)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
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
		u = Fn4594(m, b, -1, 1)
		a = m.M
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8162(m, v, d)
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
	Fn4673(m, b, 1904, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < c {
		goto k
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, z, 16908936)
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
	Fn4733(m, 16897054, 16955051)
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
		g = A*24 + 20270004
		goto a
	}
o:
	if c == 0 {
		g = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, C, 16930143)
		a = m.M
		g = B
		goto a
	}
	e = Fn2371(m, c+17)
	a = m.M
	if e == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	r = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = r + 1
q:
	Fn2196(m, e)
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
	s = Fn4136(m)
	a = m.M
	if s != 0 {
		i = s
		goto r
	}
	l = 0
	goto b
}
func Fn6106(m *base.Module, l0 int32, l1 int32) int32 {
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
		H = Fn4594(m, b, -1, 1)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn8162(m, I, f)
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
	Fn4673(m, b, 1904, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d < 1073741823 {
		goto k
	}
	L = Fn4136(m)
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
	Fn4733(m, 16897054, 16955051)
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
	h = Fn3041(m, d<<1, 127)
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
	Y = *(*int32)(unsafe.Add(a, _consts[85]))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+E))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(F)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(Z)
	aa = *(*int32)(unsafe.Add(a, _consts[85]))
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
	P = *(*int32)(unsafe.Add(a, _consts[85]))
	x = f + l
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	n = 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(y)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Q)
	z = 1
	R = *(*int32)(unsafe.Add(a, _consts[85]))
	A = 15
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+y&A))))
	*(*uint8)(unsafe.Add(a, uint32(e+z))) = uint8(S)
	B = 2
	T = *(*int32)(unsafe.Add(a, _consts[85]))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(x+z))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(C)>>(uint(n)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+B))) = uint8(U)
	V = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn6120(m *base.Module, l0 int32, l1 int32) int32 {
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
		z = Fn4594(m, b, -1, 1)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[99]))))
	Fn8176(m, n, r, d, B)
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
	Fn4673(m, b, 1904, b)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < c {
		goto m
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, H, 16908936)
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
	*(*int32)(unsafe.Add(a, uint32(h))) = 16962629
	C = *(*int32)(unsafe.Add(a, _consts[72]))
	D = Fn12633(m, C, 17056924, h)
	a = m.M
	Fn12461(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = 0
	goto j
d:
	Fn4733(m, 16897054, 16955051)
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
		g = I*24 + 20270004
		goto a
	}
q:
	if c == 0 {
		g = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, K, 16930143)
		a = m.M
		g = J
		goto a
	}
	e = Fn2371(m, c+17)
	a = m.M
	if e == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	w = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = w + 1
s:
	Fn2196(m, e)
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
	x = Fn4136(m)
	a = m.M
	if x != 0 {
		j = x
		goto t
	}
	o = 0
	goto b
}
func Fn6121(m *base.Module, l0 int32, l1 int32) int32 {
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
		N = Fn4594(m, b, -1, 1)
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
	P = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[99]))))
	Fn8176(m, l, v, f, P)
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
	Fn4673(m, b, 1904, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d < 1073741823 {
		goto m
	}
	U = Fn4136(m)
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
	*(*int32)(unsafe.Add(a, uint32(g))) = 16962629
	Q = *(*int32)(unsafe.Add(a, _consts[72]))
	R = Fn12633(m, Q, 17056924, g)
	a = m.M
	Fn12461(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	x = 0
	goto j
b:
	Fn4733(m, 16897054, 16955051)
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
	i = Fn3041(m, d<<1, 127)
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
	ag = *(*int32)(unsafe.Add(a, _consts[85]))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+J))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(K)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, _consts[85]))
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
	X = *(*int32)(unsafe.Add(a, _consts[85]))
	C = f + o
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	p = 4
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(D)>>(uint(p)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(Y)
	E = 1
	Z = *(*int32)(unsafe.Add(a, _consts[85]))
	F = 15
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+D&F))))
	*(*uint8)(unsafe.Add(a, uint32(e+E))) = uint8(aa)
	G = 2
	ab = *(*int32)(unsafe.Add(a, _consts[85]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(C+E))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(H)>>(uint(p)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(e+G))) = uint8(ac)
	ad = *(*int32)(unsafe.Add(a, _consts[85]))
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
func Fn6135(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6136(m *base.Module, l0 int32) {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn6175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4115(m, v, 16905600)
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
	Fn8219(m, b, J, K, L, N)
	a = m.M
	Fn514(m, b+72)
	a = m.M
	Fn514(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2371(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20155376
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = n + 1
i:
	Fn2196(m, c)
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
	w = Fn513(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, x, 16952691)
		a = m.M
		goto b
	}
	i = -1
	y = Fn515(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[94]))
		Fn4115(m, A, 16888752)
		a = m.M
		Fn514(m, e)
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
	Fn4115(m, D, 16905600)
	a = m.M
a:
	Fn514(m, e)
	a = m.M
	goto b
l:
	E = Fn513(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, F, 16952691)
		a = m.M
		goto a
	}
	j = 0
	G = Fn515(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4115(m, I, 16888752)
	a = m.M
	Fn514(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4136(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4115(m, v, 16905600)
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
	Fn8223(m, b, J, K, L, N)
	a = m.M
	Fn514(m, b+72)
	a = m.M
	Fn514(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2371(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20155376
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = n + 1
i:
	Fn2196(m, c)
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
	w = Fn513(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, x, 16952691)
		a = m.M
		goto b
	}
	i = -1
	y = Fn515(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[94]))
		Fn4115(m, A, 16888752)
		a = m.M
		Fn514(m, e)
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
	Fn4115(m, D, 16905600)
	a = m.M
a:
	Fn514(m, e)
	a = m.M
	goto b
l:
	E = Fn513(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, F, 16952691)
		a = m.M
		goto a
	}
	j = 0
	G = Fn515(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4115(m, I, 16888752)
	a = m.M
	Fn514(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4136(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4115(m, v, 16905600)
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
	Fn8225(m, b, J, K, L, N)
	a = m.M
	Fn514(m, b+72)
	a = m.M
	Fn514(m, b+116)
	a = m.M
	l = 64
	if b != 0 {
	}
	c = Fn2371(m, 81)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20155376
	n = *(*int32)(unsafe.Add(a, _consts[98]))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[98])) = n + 1
i:
	Fn2196(m, c)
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
	w = Fn513(m, l1)
	a = m.M
	if w == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, x, 16952691)
		a = m.M
		goto b
	}
	i = -1
	y = Fn515(m, l1, e, 0)
	a = m.M
	if y == i {
		f = i
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(z < 2) {
		A = *(*int32)(unsafe.Add(a, _consts[94]))
		Fn4115(m, A, 16888752)
		a = m.M
		Fn514(m, e)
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
	Fn4115(m, D, 16905600)
	a = m.M
a:
	Fn514(m, e)
	a = m.M
	goto b
l:
	E = Fn513(m, l2)
	a = m.M
	if E == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, F, 16952691)
		a = m.M
		goto a
	}
	j = 0
	G = Fn515(m, l2, h, j)
	a = m.M
	if G == -1 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if H < 2 {
		f = j
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[94]))
	Fn4115(m, I, 16888752)
	a = m.M
	Fn514(m, h)
	a = m.M
	goto a
d:
	q = p
	goto k
h:
	o = Fn4136(m)
	a = m.M
	if o != 0 {
		d = o
		goto j
	}
	p = 0
	goto d
}
func Fn6267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	E = Fn8308(m, q)
	a = m.M
	F = Fn8310(m, q)
	a = m.M
	J = m.G0
	c = J - 32
	m.G0 = c
	K = Fn8314(m, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c+16))) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	d = Fn3069(m, 16786889, c)
	a = m.M
	if d == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = Fn861(m, L, d)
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
	Fn2143(m, d)
	a = m.M
d:
	if b == 0 {
		goto b
	}
	e = Fn1647(m, i)
	a = m.M
	if e == 0 {
		goto a
	}
	N = Fn2170(m, b, 20288076, e)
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
	Fn2143(m, e)
	a = m.M
e:
	if N == -1 {
		goto a
	}
	f = Fn1649(m, E)
	a = m.M
	if f == 0 {
		goto a
	}
	O = Fn2169(m, b, 16877185, f)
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
	Fn2143(m, f)
	a = m.M
f:
	if O == -1 {
		goto a
	}
	g = Fn1649(m, F)
	a = m.M
	if g == 0 {
		goto a
	}
	P = Fn2169(m, b, 16796873, g)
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
	Fn2143(m, g)
	a = m.M
g:
	if P == -1 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn4110(m, Q, b)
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
	Fn2143(m, b)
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
	R = Fn6205(m, l1, B, D)
	a = m.M
	if R < j {
		k = j
		goto c
	}
h:
	S = Fn1647(m, l2)
	a = m.M
	k = S
	goto c
k:
	I = *(*int32)(unsafe.Add(a, uint32(p+304)))
	i = I
	goto l
}
func Fn6446(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6447(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6514(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn6560(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6561(m *base.Module, l0 int32) {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn6591(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
			Fn2143(m, e)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn6595(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
			Fn2143(m, e)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn6610(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
	} else {
		Fn2364(m, d)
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	Fn2374(m, l0)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = h
		if h != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn6619(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = Fn5017(m, y, 16922748, e, e)
	a = m.M
	m.G0 = g + p
	if z < 0 {
		o = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, h)
	a = m.M
	A = m.G0
	f = A - 400
	m.G0 = f
	B = Fn12462(m, f+10)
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
	Fn4733(m, 16957195, 17038996)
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
	C = *(*int32)(unsafe.Add(a, _consts[100]))
	D = Fn4138(m, C, k, k)
	a = m.M
	o = k
	goto a
e:
	Fn4780(m, h)
	a = m.M
	goto h
i:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1023)) = uint8(u)
	l = Fn12684(m, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[11]))
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	if E == u {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	H = Fn3049(m, b, l, F, G, 0)
	a = m.M
	n = H
c:
	o = n
	goto a
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	if v != 0 {
		I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
		J = Fn3078(m, b, l, v, I)
		a = m.M
		n = J
		goto c
	}
	K = Fn4788(m, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(K+76)))
	N = Fn3093(m, L)
	a = m.M
	O = Fn3104(m, b, l, N, 0)
	a = m.M
	n = O
	goto c
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
		Fn4115(m, r, 16806863)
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
		Fn4115(m, u, 16806354)
		a = m.M
		return t
	}
e:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = 20465120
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
	D = Fn4102(m, C, 16924376, c)
	a = m.M
	g = B
b:
	m.G0 = c + 16
	o = 12
	E = *(*int32)(unsafe.Add(a, uint32(g+o)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	H = Fn6689(m, E, F, G)
	a = m.M
	return H
}
func Fn6691(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6704(m *base.Module, l0 int32) int32 {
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
		A = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4113(m, A)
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
			o = Fn6706(m, b)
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
				y = *(*int32)(unsafe.Add(a, _consts[70]))
				Fn4115(m, y, 16917078)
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
				Fn2143(m, b)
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
		s = *(*int32)(unsafe.Add(a, _consts[16]))
		if e != 0 {
			C = Fn861(m, s, e)
			a = m.M
			i = C
		} else {
			B = Fn848(m, s)
			a = m.M
			i = B
		}
		if i != 0 {
			Fn4104(m, i)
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
				Fn2143(m, e)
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
func Fn6707(m *base.Module, l0 int32, l1 int32) int32 {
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
		A = *(*int32)(unsafe.Add(a, _consts[16]))
		Fn4113(m, A)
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
			o = Fn6706(m, b)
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
				y = *(*int32)(unsafe.Add(a, _consts[70]))
				Fn4115(m, y, 16917078)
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
				Fn2143(m, b)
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
		s = *(*int32)(unsafe.Add(a, _consts[16]))
		if e != 0 {
			C = Fn861(m, s, e)
			a = m.M
			i = C
		} else {
			B = Fn848(m, s)
			a = m.M
			i = B
		}
		if i != 0 {
			Fn4104(m, i)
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
				Fn2143(m, e)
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
func Fn6758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, e, c, f, b, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i == 20226624 {
		goto c
	}
	d = Fn2151(m, l1)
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
	Fn2143(m, b)
	a = m.M
b:
	return 20199788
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
func Fn6762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, d, e, f, l, n, c int32
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		d = 0
		e = Fn2162(m, l1)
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
		k = Fn4102(m, j, 16950618, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = Fn4243(m, l1, l2, b, l3, 20471752, f, f, b, b, d+12)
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
	p = Fn1652(m, n, c+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		e = p
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, r, 16791302)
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
	Fn12371(m, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12371(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4243(m, l1, l2, b, l3, 20471980, i, i, b, b, d+12)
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
	s = Fn1652(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		e = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, u, 16791302)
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
	x = Fn4271(m)
	a = m.M
	y = Fn12412(m, o)
	a = m.M
	Fn4272(m, x)
	a = m.M
	if y != 0 {
		goto h
	}
	g = 20199788
c:
	h = g
b:
	m.G0 = d + 16
	return h
h:
	z = *(*int32)(unsafe.Add(a, _consts[101]))
	if z != 0 {
		g = 20276892
		goto c
	}
	A = Fn5218(m)
	a = m.M
	g = A
	goto c
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, u, v, w, b, x, y, z, c, n, A, o, B, p, C, D int32
	var d, E, F, G, h, q, H, r, I, s, i, J, e, f, g, j int32
	var K, L, N, k, t int32
	_ = N
	if l2 == 2 {
		goto c
	}
	l = 2
	u = Fn4244(m, 16928304, l2, l, l)
	a = m.M
	if u == 0 {
		return 0
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.G0
	b = w - 16
	m.G0 = b
	x = Fn1652(m, v, b+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if y == 0 {
		c = x
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, z, 16791302)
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
	E = Fn1652(m, C, d+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		h = E
		goto g
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, G, 16791302)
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
	g = Fn12310(m, c, 1, f)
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
	K = Fn12310(m, c, 2, e)
	a = m.M
	if -1 < K {
		k = f
		goto b
	}
j:
	L = *(*int32)(unsafe.Add(a, _consts[100]))
	N = Fn4140(m, L)
	a = m.M
	k = -1
b:
	m.G0 = e + 32
	if k < 0 {
		goto m
	}
	t = 20199788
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
func Fn6895(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4673(m, b, 1904, b)
	a = m.M
b:
	if k == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, g)
	a = m.M
	s = Fn12308(m, k)
	a = m.M
	t = Fn12337(m, s)
	a = m.M
	if g != 0 {
		goto j
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = f
	goto e
a:
	return 20199788
f:
	n = l
	goto g
c:
	Fn4733(m, 16897054, 16955051)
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
	Fn4780(m, g)
	a = m.M
	goto a
}
func Fn6896(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4673(m, b, 1904, b)
	a = m.M
b:
	if k == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, g)
	a = m.M
	s = Fn12308(m, k)
	a = m.M
	t = Fn12337(m, s)
	a = m.M
	if g != 0 {
		goto j
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	i = f
	goto e
a:
	return 20199788
f:
	n = l
	goto g
c:
	Fn4733(m, 16897054, 16955051)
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
	Fn4780(m, g)
	a = m.M
	goto a
}
func Fn6902(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	Fn4115(m, z, 16805944)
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
	v = 20151784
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
	b = Fn6905(m, l0, l1, f)
	a = m.M
	if b != 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, _consts[102]))
	B = Fn4121(m, A)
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
	Fn2143(m, b)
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
	Fn2143(m, c)
	a = m.M
	goto b
n:
	if e != 7 {
		goto s
	}
	d = 0
	goto a
o:
	C = Fn2660(m, l1)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	E = *(*int32)(unsafe.Add(a, uint32(D+36)))
	c = Fn2166(m, b, E)
	a = m.M
	if c == 0 {
		goto b
	}
	i = Fn1653(m, c)
	a = m.M
	if i != -1 {
		goto t
	}
	F = Fn4116(m)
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
	Fn2143(m, c)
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
	Fn2143(m, b)
	a = m.M
g:
	d = base.B2i32(i&61440 == 40960)
	goto a
p:
	Fn4126(m)
	a = m.M
	d = 0
	goto a
s:
	d = base.B2i32(e == 4)
	goto a
j:
	v = 20151768
	goto k
}
func Fn6995(m *base.Module, l0 int32) int32 {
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
	Fn2993(m, f)
	a = m.M
	q = Fn3064(m, f, 17037402, b)
	a = m.M
	if -1 < q {
		r = Fn3010(m, c+12)
		a = m.M
		g = r
	} else {
		Fn2997(m, c+12)
		a = m.M
		g = 0
	}
	m.G0 = c + 48
	m.G0 = b + 16
	return g
}
func Fn7067(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, c, f, g, l, n, h, o, b, e, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	f = 17054551
	g = Fn12684(m, f)
	a = m.M
	if -1 < g {
		h = 0
		o = Fn3049(m, f, g, 1, h, h)
		a = m.M
		b = o
	} else {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, n, 16901505)
		a = m.M
		b = l
	}
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		e = Fn872(m, 20293644, c+8, -2147483646, 0)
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
				Fn2143(m, b)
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
func Fn7087(m *base.Module, l0 int32, l1 int32) int32 {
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
		b = 20199788
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	l = Fn6956(m, h, g, f, d<<8|e<<16|c, b, k, 20477852)
	a = m.M
	return l
}
func Fn7117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, c, e, k, f, g, l, n, o, h, p, s, q, i, j int32
	var t, u, v, w, x, d int32
	_ = x
	r = m.G0
	b = r - 16
	m.G0 = b
	c = 20199788
	if l1 == c {
		d = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if e == 20479068 {
		d = c
		goto a
	}
	k = 20479068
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16788791
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn4102(m, w, 16851848, b)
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
func Fn7118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, h, c, d, i, j, k, e, l, o, n, f, g, p, q, r int32
	var s, t, u, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 20479068 {
		goto c
	}
	h = 20479068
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
		Fn4115(m, q, 16922050)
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
	u = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, u, 16907097)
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
	w = Fn6964(m, l1, v, 1)
	a = m.M
	return w
}
func Fn7126(m *base.Module, l0 int32) int32 {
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
			u = *(*int32)(unsafe.Add(a, _consts[18]))
			Fn4115(m, u, 16930677)
			a = m.M
			e = t
		}
	} else {
		Fn4146(m, 16962061, 107)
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
				A = *(*int32)(unsafe.Add(a, _consts[18]))
				Fn4115(m, A, 16930677)
				a = m.M
				f = z
			}
		} else {
			Fn4146(m, 16962061, 107)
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
					G = *(*int32)(unsafe.Add(a, _consts[18]))
					Fn4115(m, G, 16930677)
					a = m.M
					g = F
				}
			} else {
				Fn4146(m, 16962061, 107)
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
				Fn2993(m, n)
				a = m.M
				L = Fn3064(m, n, 17038088, b)
				a = m.M
				if -1 < L {
					N = Fn3010(m, c+12)
					a = m.M
					o = N
				} else {
					Fn2997(m, c+12)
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
func Fn7230(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	w = *(*int32)(unsafe.Add(a, _consts[103]))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		if p != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn7239(m *base.Module, l0 int32) {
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
		C = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, b)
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
		J = *(*int32)(unsafe.Add(a, _consts[11]))
		u = J + 3824
		K = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = K + -1
	}
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	v = L + 3752
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	}
	Fn2374(m, l0+(p<<17>>31-base.B2i32(p&24 != 0))<<3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
	} else {
		y = x + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = y
		if y != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn7248(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7278(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, i, d, a, e, j, g, h, c int32
	f = 0
	i = m.G0
	d = i - 16
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = l0
	a = Fn872(m, 20298724, d+12, -2147483647, f)
	b = m.M
	if a == f {
		c = f
	} else {
		e = 0
		j = Fn500(m, a)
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
					Fn2143(m, a)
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
func Fn7316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, f, r, s, b, t, u, v, c, g, w, h, x, i, d, y int32
	var z, A, B, C, D, j, k, l, E, F, G, H, n, o int32
	var I, p, e int64
	if uint32(l2+-1) < 2 {
		goto c
	}
	q = Fn4244(m, 16897044, l2, 1, 2)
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
	t = Fn1652(m, r, b+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		c = t
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, v, 16791302)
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
		A = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, A, 16926888)
		a = m.M
		return z
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto f
	}
	p = 0
g:
	D = Fn4271(m)
	a = m.M
	e = Fn12329(m, B, p, d)
	a = m.M
	Fn4272(m, D)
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
	F = *(*int32)(unsafe.Add(a, _consts[100]))
	G = Fn4140(m, F)
	a = m.M
	o = G
l:
	return o
b:
	o = n
	goto l
f:
	I = Fn1670(m, f)
	a = m.M
	C = Fn4116(m)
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
	H = Fn1668(m, e)
	a = m.M
	n = H
	goto b
}
func Fn7317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, C, D, j, E, e, k, s, t, u, v, F, l, G, H, I int32
	var f, g, J, K, c, L, w, h, n, x, y, o, i, p, d int32
	var N, b, z, A, q, B int64
	_, _ = H, L
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < r) {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, D, 16926888)
		a = m.M
		return C
	}
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, j)
	a = m.M
	E = m.G0
	e = E - 16
	m.G0 = e
	k = Fn12358(m, r, e+8)
	a = m.M
	if k == 0 {
		goto b
	}
	if k == 76 {
		goto c
	}
	s = k
d:
	*(*int32)(unsafe.Add(a, _consts[76])) = s
	b = -1
e:
	m.G0 = e + 16
	if j != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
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
	G = *(*int32)(unsafe.Add(a, _consts[100]))
	H = Fn4138(m, G, l, l)
	a = m.M
	return l
f:
	Fn4780(m, j)
	a = m.M
	goto g
i:
	v = 16
	goto j
k:
	if 1029 < uint64(b+5) {
		goto l
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
a:
	return d
l:
	if 2147483646 < uint64(b+1073741823) {
		goto m
	}
	I = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	if g == I {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = K + -1
	Fn2196(m, g)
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
	i = Fn1645(m, o)
	a = m.M
	if i != 0 {
		goto r
	}
	d = 0
	goto a
n:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		L = Fn4136(m)
		a = m.M
		d = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	w = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = w + 1
s:
	Fn2196(m, c)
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
func Fn7325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, l, f, n, o, p, c, q, r, b, g, h, s, t, d, u int32
	var i, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if l&61440 != 8192 {
		k = 20151784
		goto b
	}
c:
	f = l0 + 8
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < n {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, p, 16926888)
	a = m.M
	return o
b:
	return k
d:
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = m.G0
	b = r - 32
	m.G0 = b
	g = Fn12345(m, q, b+8)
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
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 0
	*(*int32)(unsafe.Add(a, _consts[76])) = d
	i = u
	goto e
g:
	if i != 0 {
		goto h
	}
	j = 20151784
i:
	k = j
	goto b
f:
	Fn4780(m, c)
	a = m.M
	goto g
h:
	j = 20151768
	goto i
}
func Fn7329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, y, z, g, A, h, i, d, j, B, C, k, D, l int32
	var n, o, E, F, p, G, q, r, s, H, I, t, J, u, e, v int32
	var K, L, w, N, x int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if b&1 == 0 {
		i = b & 2
		if b&8 == 0 {
			if i != 0 {
				if b&4 != 0 {
					if b&64 != 0 {
						e = 17023745
					} else {
						e = 17023749
					}
					v = Fn12684(m, e)
					a = m.M
					if -1 < v {
						w = 0
						N = Fn3049(m, e, v, 1, w, w)
						a = m.M
						x = N
					} else {
						K = 0
						L = *(*int32)(unsafe.Add(a, _consts[3]))
						Fn4115(m, L, 16901505)
						a = m.M
						x = K
					}
					return x
				}
				r = 16962774
				s = Fn12684(m, r)
				a = m.M
				if -1 < s {
					t = 0
					J = Fn3049(m, r, s, 1, t, t)
					a = m.M
					u = J
				} else {
					H = 0
					I = *(*int32)(unsafe.Add(a, _consts[3]))
					Fn4115(m, I, 16901505)
					a = m.M
					u = H
				}
				return u
			}
			n = 16962729
			o = Fn12684(m, n)
			a = m.M
			if -1 < o {
				p = 0
				G = Fn3049(m, n, o, 1, p, p)
				a = m.M
				q = G
			} else {
				E = 0
				F = *(*int32)(unsafe.Add(a, _consts[3]))
				Fn4115(m, F, 16901505)
				a = m.M
				q = E
			}
			return q
		}
		if i != 0 {
			d = 17023753
		} else {
			d = 16963066
		}
		j = Fn12684(m, d)
		a = m.M
		if -1 < j {
			k = 0
			D = Fn3049(m, d, j, 1, k, k)
			a = m.M
			l = D
		} else {
			B = 0
			C = *(*int32)(unsafe.Add(a, _consts[3]))
			Fn4115(m, C, 16901505)
			a = m.M
			l = B
		}
		return l
	}
	if b&2 != 0 {
		c = 17023741
	} else {
		c = 16962726
	}
	f = Fn12684(m, c)
	a = m.M
	if -1 < f {
		g = 0
		A = Fn3049(m, c, f, 1, g, g)
		a = m.M
		h = A
	} else {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, z, 16901505)
		a = m.M
		h = y
	}
	return h
}
func Fn7333(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
					Fn2143(m, c)
					a = m.M
				}
			}
		}
	}
	return 0
}
func Fn7363(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7378(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7390(m *base.Module, l0 int32, l1 int32) int32 {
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
		d = Fn872(m, 20291276, c+12, -2147483647, b)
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
					Fn2143(m, d)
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
	g = *(*int32)(unsafe.Add(a, _consts[9]))
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o == n {
		Fn4115(m, g, 16801249)
		a = m.M
		return 0
	}
	Fn4115(m, g, 16955244)
	a = m.M
	return 0
}
func Fn7421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 20298544
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7422(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 20297660
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 20298572
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 20298660
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 0 {
		f = 20298692
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, k, f, b, l, n, o, c, p, g, q, r, s, t, u int32
	var d, h, i int32
	_ = l
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		f = 20303276
		b = Fn2166(m, e, f)
		a = m.M
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, _consts[4]))
			if l1 != 0 {
				g = 4
				q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
				if r&g != 0 {
					u = Fn859(m, c, b, l1, 0)
					a = m.M
					d = u
				} else {
					s = 0
					t = *(*int32)(unsafe.Add(a, _consts[6]))
					Fn4114(m, c, t, 16925769)
					a = m.M
					d = s
				}
			} else {
				p = Fn864(m, c, b)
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
					Fn2143(m, b)
					a = m.M
				}
			}
			return d
		}
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, o, n, f)
		a = m.M
		return 0
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, k, 16801249)
	a = m.M
	return j
}
func Fn7427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
		d = 20291276
		b = Fn2166(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn864(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, h, 16801249)
	a = m.M
	return g
}
func Fn7428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		d = 20298600
		b = Fn2166(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn864(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, h, 16801249)
	a = m.M
	return g
}
func Fn7429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, d, b, i, j, k, l, n, e, f int32
	_ = i
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != 0 {
		d = 20303244
		b = Fn2166(m, c, d)
		a = m.M
		if b != 0 {
			l = *(*int32)(unsafe.Add(a, _consts[4]))
			n = Fn864(m, l, b)
			a = m.M
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
			return n
		}
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[8]))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4106(m, k, j, d)
		a = m.M
		return 0
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, h, 16801249)
	a = m.M
	return g
}
func Fn7446(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7546(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7594(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7612(m *base.Module, l0 int32) {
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
		s = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, c, n, o, d, e, f, g, h, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	b = l + l1
	if b <= k {
		j = 0
	} else {
		c = l0 + 104
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		o = base.I32_div_s(b, int32(4))
		d = b + o + 1024
		e = Fn2363(m, n, d)
		a = m.M
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(c))) = e
			h = d
			i = 0
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(c)))
			if f == 0 {
			} else {
				Fn2364(m, f)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(l0+104))) = 0
			}
			g = 0
			*(*int32)(unsafe.Add(a, uint32(l0+112))) = g
			h = g
			i = -9
		}
		*(*int32)(unsafe.Add(a, uint32(l0+108))) = h
		j = i
	}
	return j
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, d, G, H, I, t, l, J, K, L, g, N, u, O int32
	var P, n, o, v, p, Q, w, R, x, b, S, h, i, T, U, e int32
	var V, y, j, z, A, c, W, B, C, q, r, D, f, s int32
	_, _ = V, W
	if uint32(l2) < 2 {
		goto e
	}
	k = 0
	E = Fn4244(m, 16789872, l2, k, 1)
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
	f = b<<4 + 20253584
a:
	s = f
c:
	return s
g:
	G = Fn558(m, d)
	a = m.M
	if G == 0 {
		goto m
	}
	H = Fn504(m, d, 0)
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
	O = Fn4116(m)
	a = m.M
	if O != 0 {
		n = u
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, P, 16874696)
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
	l = Fn1800(m, t, d)
	a = m.M
	if l == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		goto b
	}
	L = Fn1655(m, l)
	a = m.M
	g = L
	goto n
l:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if i == S {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = U + -1
	Fn2196(m, i)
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
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto r
	}
	W = Fn4136(m)
	a = m.M
	f = 0
	goto a
p:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = y + 1
s:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
r:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = C + 1
t:
	Fn2196(m, c)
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
func Fn7702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, E, F, d, G, H, I, t, l, J, K, L, g, N, u, O int32
	var P, n, o, v, p, Q, w, R, x, b, S, h, i, T, U, e int32
	var V, y, j, z, A, c, W, B, C, q, r, D, f, s int32
	_, _ = V, W
	if uint32(l2) < 2 {
		goto e
	}
	k = 0
	E = Fn4244(m, 16946106, l2, k, 1)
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
	f = b<<4 + 20253584
a:
	s = f
c:
	return s
g:
	G = Fn558(m, d)
	a = m.M
	if G == 0 {
		goto m
	}
	H = Fn504(m, d, 0)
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
	O = Fn4116(m)
	a = m.M
	if O != 0 {
		n = u
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4115(m, P, 16874696)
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
	l = Fn1800(m, t, d)
	a = m.M
	if l == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		goto b
	}
	L = Fn1655(m, l)
	a = m.M
	g = L
	goto n
l:
	if 2147483646 < uint32(b+1073741823) {
		goto o
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[11]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	if i == S {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))) = U + -1
	Fn2196(m, i)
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
	c = Fn2371(m, 20)
	a = m.M
	if c != 0 {
		goto r
	}
	W = Fn4136(m)
	a = m.M
	f = 0
	goto a
p:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = y + 1
s:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
r:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	C = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < C {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = C + 1
t:
	Fn2196(m, c)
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
func Fn7779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, k, d, c, w, x, l, y, n, o, p, g, z, q, r, f int32
	var e, A, s, t, j, B, b, h, C, D, E, i, u int32
	var F, G, H, I, J int64
	_, _ = z, A
	v = m.G0
	k = 16
	d = v - k
	m.G0 = d
	c = l0 + 8
	F = Fn5113(m)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(l0+k)))
	if F == G {
		goto d
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, x, 16897729)
	a = m.M
	u = w
e:
	m.G0 = d + 16
	return u
d:
	l = l0 + 24
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = l0 + 16
	H = *(*int64)(unsafe.Add(a, uint32(n)))
	I = Fn5113(m)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(n)))
	if I != J {
		goto f
	}
	o = l0 + 24
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
a:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(d))) = y + 1
	t = 16988277
	j = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	h = Fn4647(m, t, j)
	a = m.M
	if h < j {
		i = j
		goto b
	}
	if h != 0 {
		goto h
	}
	i = 20199788
b:
	m.G0 = b + 16
	u = i
	goto e
f:
	Fn4733(m, 16897069, 16956981)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	z = base.B2i32(g == 1)
	if g == 1 {
		goto i
	}
	q = g
j:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(q)
	if g == 1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if r&1 == 0 {
		goto c
	}
	f = r
k:
	if f&2 == 0 {
		goto l
	}
	Fn4673(m, c, 1904, c)
	a = m.M
	goto a
i:
	q = 0
	goto j
c:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
l:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	A = base.B2i32(e == f&255)
	if e == f&255 {
		goto n
	}
	s = e
o:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	if e == f&255 {
		goto a
	}
	if e&1 != 0 {
		f = e
		goto k
	}
	goto m
n:
	s = 0
	goto o
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	if h == 1 {
		D = Fn4648(m, b+8, b+4)
		a = m.M
		i = D
		goto b
	}
	E = Fn4649(m, b+8, b+4, 0, h)
	a = m.M
	i = E
	goto b
}
func Fn7801(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4115(m, C, 16925506)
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
	p = Fn12340(m, H, e+o)
	a = m.M
	if p == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = p
	r = -1
g:
	m.G0 = e + 16
	if r == 0 {
		goto h
	}
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	J = Fn4138(m, I, i, i)
	a = m.M
	k = i
	goto a
c:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	E = Fn4229(m, l1, l1+16, D, 16844113, d+12, 0)
	a = m.M
	n = E
	goto d
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+16))
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	L = 0
	f = *(*int32)(unsafe.Add(a, _consts[11]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
	if j == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = O + -1
	c = j
b:
	Fn2196(m, c)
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
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		P = Fn4136(m)
		a = m.M
		t = P
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20184012
	s = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < s {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = s + 1
	c = g
	goto b
}
func Fn7802(m *base.Module, l0 int32, l1 int32) int32 {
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
		q = Fn4229(m, l1, l1+16, p, 16947601, c+12, 0)
		a = m.M
		g = q
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, o, 16925506)
		a = m.M
		g = n
	}
	m.G0 = c + 16
	if g != 0 {
		d = 0
		*(*int32)(unsafe.Add(a, _consts[76])) = 58
		r = *(*int32)(unsafe.Add(a, _consts[100]))
		s = Fn4138(m, r, d, d)
		a = m.M
		h = d
	} else {
		h = 0
	}
	m.G0 = b + 16
	return h
}
func Fn7811(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4115(m, ad, 16952318)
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
	q = Fn12525(m, b)
	a = m.M
	H = c + 48
	I = c + 52
	J = c + 56
	Fn12520(m, q, 1, H, I, c+12, J)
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
	Fn12520(m, k, N, H, I, c+12, J)
	a = m.M
	Q = int64(*(*int32)(unsafe.Add(a, uint32(c)+52)))
	as = Fn12518(m, k+Q, c+16)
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
	Fn4115(m, av, 16930727)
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
	ae = Fn4230(m, l1, 16792278, d)
	a = m.M
	if ae == h {
		f = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if !(-2147481749 < z) {
		af = 0
		ag = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, ag, 16930915)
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
	E = Fn2540(m, l1, 9)
	a = m.M
	if E == 20199788 {
		goto n
	}
	F = Fn3114(m, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+40))) = F
	if F == 0 {
		f = h
		goto a
	}
n:
	G = Fn2540(m, l1, 10)
	a = m.M
	if G == 20199788 {
		goto d
	}
	an = Fn1653(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+36))) = an
	ao = Fn4116(m)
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
	i = *(*int32)(unsafe.Add(a, _consts[11]))
	n = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if n == aw {
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104]))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106]))) = ay + -1
	g = n
e:
	Fn2196(m, g)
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
	*(*int32)(unsafe.Add(a, _consts[76])) = 61
	l = -1
	goto m
o:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		az = Fn4136(m)
		a = m.M
		P = az
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20184012
	O = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < O {
		g = j
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = O + 1
	g = j
	goto e
}
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn2143(m, b)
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
func Fn7850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, f, l, n, g, h, i, j, k, e int32
	c = 20199788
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
	if f == 20214736 {
		goto b
	}
	l = Fn2626(m, f, 20214736)
	a = m.M
	if l != 0 {
		goto b
	}
	Fn4146(m, 16961785, 3086)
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
	Fn2143(m, b)
	a = m.M
c:
	j = 0
	if g < j {
		goto f
	}
	k = 20199788
g:
	e = k
a:
	return e
b:
	n = Fn2467(m, b, l1)
	a = m.M
	g = n
	goto e
f:
	k = j
	goto g
}
func Fn7874(m *base.Module, l0 int32, l1 int32) int32 {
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
		j = 20199788
	}
	*(*int32)(unsafe.Add(a, uint32(c+h))) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	k = 17038801
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	d = Fn4647(m, k, f)
	a = m.M
	if d < f {
		e = f
	} else {
		if d != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
			if d != 1 {
				r = Fn4649(m, b+8, b+4, 0, d)
				a = m.M
				e = r
			} else {
				q = Fn4648(m, b+8, b+4)
				a = m.M
				e = q
			}
		} else {
			e = 20199788
		}
	}
	m.G0 = b + 16
	m.G0 = c + 32
	return e
}
func Fn7894(m *base.Module, l0 int32) int32 {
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
				Fn2143(m, b)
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7988(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, f, o, p, q, r, k, i, c, s, t, u, v, l int32
	var j, d, w, x, y, z, n, e int32
	g = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2641(m, g, 20503652, g, l0, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+4))) = b
	f = -1
	if b == 0 {
		e = f
		goto a
	}
	o = Fn2607(m, b)
	a = m.M
	if o != 0 {
		goto b
	}
	p = Fn2677(m, b)
	a = m.M
	if 0 <= p {
		goto b
	}
	k = -1
e:
	if k < 0 {
		e = f
		goto a
	}
	i = 0
	c = Fn2641(m, i, 20503672, i, l0, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	if c == 0 {
		e = f
		goto a
	}
	s = Fn2607(m, c)
	a = m.M
	if s != 0 {
		goto c
	}
	t = Fn2677(m, c)
	a = m.M
	if 0 <= t {
		goto c
	}
	l = -1
f:
	if l < 0 {
		e = f
		goto a
	}
	j = 0
	d = Fn2641(m, j, 20503692, j, l0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = d
	if d == 0 {
		e = f
		goto a
	}
	w = Fn2607(m, d)
	a = m.M
	if w != 0 {
		goto d
	}
	x = Fn2677(m, d)
	a = m.M
	if 0 <= x {
		goto d
	}
	n = -1
g:
	e = n >> 31
a:
	return e
b:
	q = Fn2618(m, b)
	a = m.M
	r = Fn4653(m, l0, q, b)
	a = m.M
	k = r
	goto e
c:
	u = Fn2618(m, c)
	a = m.M
	v = Fn4653(m, l0, u, c)
	a = m.M
	l = v
	goto f
d:
	y = Fn2618(m, d)
	a = m.M
	z = Fn4653(m, l0, y, d)
	a = m.M
	n = z
	goto g
}
func Fn7989(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn8000(m *base.Module, l0 int32) {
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
		t = *(*int32)(unsafe.Add(a, _consts[11]))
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
				Fn2143(m, c)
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
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn8018(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8019(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8020(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8021(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8022(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8023(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8024(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4146(m, 16961948, 763)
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
	J = 20151784
q:
	K = J
o:
	return K
h:
	c = Fn506(m, l1)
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
	Fn4146(m, 16961948, 763)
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
	Fn2143(m, b)
	a = m.M
f:
	o = D
	goto k
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&1 == 0 {
		Q = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Q, 16952475)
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
		Fn4115(m, S, 16791257)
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
	Fn4115(m, U, 16901973)
	a = m.M
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if V == 20190420 {
		b = c
		goto d
	}
	W = Fn1646(m, c)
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
	Fn2143(m, c)
	a = m.M
g:
	b = W
	goto d
s:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, Z, 16952475)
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
		Fn4115(m, ab, 16791257)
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
	Fn4115(m, ad, 16901973)
	a = m.M
	goto b
p:
	J = 20151768
	goto q
}
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, i, j, k, b, u, c, l, v, f, w, x, y, g, n, o int32
	var z, d, h, p, q, e, r, s int32
	if l2 == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == 0 {
		goto c
	}
	i = Fn3046(m, l2, -1)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
	return 0
a:
	u = m.G0
	c = u - 16
	m.G0 = c
	l = Fn3051(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	if l != 0 {
		goto f
	}
	e = -1
b:
	m.G0 = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	return base.B2i32(e == 0)
c:
	j = 20199788
	k = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < k {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = k + 1
	b = j
	goto a
f:
	v = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn3053(m, v, c+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if w&32 != 0 {
		goto g
	}
	if f == 20194384 {
		goto h
	}
	x = Fn2626(m, f, 20194384)
	a = m.M
	if x == 0 {
		goto i
	}
h:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, y, 16792923)
	a = m.M
	d = -1
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		e = d
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		e = d
		goto b
	}
	Fn2143(m, h)
	a = m.M
	e = d
	goto b
g:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 1
k:
	z = Fn1791(m, l0, g, b)
	a = m.M
	d = z
	goto e
i:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto e
}
func Fn8044(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4115(m, Z, 16925506)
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
	ad = *(*int32)(unsafe.Add(a, _consts[13]))
	t = ad
	goto c
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4229(m, l1, l1+16, aa, 16972231, j+12, 0)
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
	ae = Fn3181(m, e)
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
	F = Fn3111(m, D+B*p, B, A, 47, -1)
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
		ag = *(*int32)(unsafe.Add(a, _consts[18]))
		Fn4115(m, ag, 16930626)
		a = m.M
		g = af
		goto a
	}
	H = 20276568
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
	N = L*24 + 20303428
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
	ak = Fn3055(m, S, T+S*h, i)
	a = m.M
	o = ak
	goto b
x:
	ah = *(*int32)(unsafe.Add(a, uint32(e+28)))
	I = ah
	goto y
z:
	f = Fn3041(m, i, 127)
	a = m.M
	if f != 0 {
		goto D
	}
	g = 0
	goto a
A:
	N = L<<5 + 20302404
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
func Fn8046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, h, b, n, d, i, o, p, q, r, s, t, j, f, u, g int32
	var v, c, k, e int32
	l = m.G0
	h = 16
	b = l - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	n = m.G0
	d = n - h
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	i = 4
	o = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&i != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		t = Fn4229(m, l1, l1+16, s, 16972231, d+12, 0)
		a = m.M
		j = t
	} else {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, r, 16925506)
		a = m.M
		j = q
	}
	m.G0 = d + 16
	if j != 0 {
		f = 0
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = Fn3073(m, u, f)
		a = m.M
		if g == f {
			e = f
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(g)))
			Fn2364(m, g)
			a = m.M
			if v == 47 {
				c = 20151768
			} else {
				c = 20151784
			}
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
				e = c
			}
		}
	} else {
		e = 0
	}
	m.G0 = b + 16
	return e
}
func Fn8073(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	var d, e, f, g, o, h, i, b, j, k, l, c, a, n int32
	var p int64
	if 0 <= l2 {
		d = 16
		p = base.I64_rem_u_s(l2, int64(65521))
		e = base.I32_wrap_i64(p)
		f = l0 & 65535
		g = 65521
		o = base.I32_rem_u_s(f*e, g)
		h = int32(uint32(l0)>>(uint(d)%32)) + int32(uint32(l1)>>(uint(d)%32)) - e + o
		i = h + g
		if 131041 < uint32(i) {
			b = h + -65521
		} else {
			b = i
		}
		j = b << 16
		if 65520 < uint32(b) {
			k = j + 983040
		} else {
			k = j
		}
		l = f + l1&65535
		c = 65520
		if uint32(c) < uint32(l+c) {
			a = l + -1
		} else {
			a = c
		}
		if 65520 < uint32(a) {
			n = a + -65521
		} else {
			n = a
		}
		return k | n
	}
	return -1
}
func Fn8084(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, o, p, g, q, r, h, i, s, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, n, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	if d != 16 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e + f
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(e+o))) = uint8(p)
	g = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + f
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	*(*uint8)(unsafe.Add(a, uint32(g+q))) = uint8(r)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint16(h)
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96]))) = j
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(k) < uint32(l) {
		goto e
	}
	c = l
f:
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+16))
	base.MemoryCopy(m, w, x, c)
g:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + c
	z = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z + c
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A + c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = B - c
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n - c
	if n != c {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
a:
	return
b:
	if d < 8 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i + 1
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))))
	*(*uint8)(unsafe.Add(a, uint32(i+s))) = uint8(t)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[95]))) = uint16(u)
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[96])))
	j = v + -8
	goto c
e:
	c = k
	goto f
}
func Fn8096(m *base.Module, l0 int32) int32 {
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
func Fn8126(m *base.Module) int32 {
	a := m.M
	var e, c, g, f, b, h, d int32
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12722(m, e)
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
	b = Fn12722(m, f)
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
	d = Fn12722(m, 16)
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
	Fn12725(m, c)
	a = m.M
	goto d
e:
	Fn12725(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8140(m *base.Module, l0 int32) {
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
func Fn8145(m *base.Module, l0 int32) {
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
func Fn8175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, e, i, f, j, k, g, d, l int32
	_ = l
	h = m.G0
	b = h - 16
	m.G0 = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c&254 == 12 {
		f = 1
		goto a
	}
	e = (c + -8) & 255
	if 4 <= uint32(e) {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))))
	Fn8176(m, c, l0, l1, i)
	a = m.M
	f = 0
a:
	m.G0 = b + 16
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 234
	*(*int32)(unsafe.Add(a, uint32(b))) = 16962629
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	k = m.G0
	g = 16
	d = k - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	l = Fn12716(m, j, 17056924, b)
	a = m.M
	m.G0 = d + g
	Fn12459(m)
	a = m.M
	Fn12620(m)
	a = m.M
	Fn12314(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32) {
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
	Fn8189(m, l1, l2, 1, l3, l4+base.I64_extend_i32_u(l0), b)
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
func Fn8241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	g = *(*int32)(unsafe.Add(b, _consts[72]))
	h = m.G0
	d = h - c
	m.G0 = d
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = a
	i = Fn12716(m, g, 17059766, a)
	b = m.M
	m.G0 = d + c
	m.G0 = a + 48
	return
}
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		b = 4503
		goto a
	}
	d = -1
	e = 4479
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
	f = 4482
e:
	a = 33
	b = f
	goto a
d:
	f = 4484
	goto e
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, d, g, h, i, b, c, e int32
	switch l1 + -15 {
	case 0:
		e = 11
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	}
	if l1 != 28 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i != 0 {
		goto a
	}
	return 59
c:
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	e = c
	goto c
a:
	b = 4479
	c = -1
	goto b
e:
	g = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19570113)
	a = m.M
	if h == 0 {
		goto a
	}
	b = 4513
	c = 11
	goto b
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f != 0 {
		goto f
	}
	d = 4482
g:
	b = d
	c = 15
	goto b
f:
	d = 4484
	goto g
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	b = 4482
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return 20
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 17
	return 19
e:
	b = 4484
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	c = -1
	goto a
}
func Fn8450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, f, p, g, q, h, r, i, s, j, e, t, k, l, b int32
	var c, n int32
	_ = t
	if l1-l0 < 6 {
		n = -1
	} else {
		d = 0
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if o == 67 {
			f = l0 + 1
			p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
			if p != 68 {
				b = f
				c = d
			} else {
				g = l0 + 2
				q = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
				if q != 65 {
					b = g
					c = d
				} else {
					h = l0 + 3
					r = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
					if r != 84 {
						b = h
						c = d
					} else {
						i = l0 + 4
						s = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
						if s != 65 {
							b = i
							c = d
						} else {
							j = l0 + 5
							e = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
							t = base.B2i32(e == 91)
							if e == 91 {
								k = l0 + 6
							} else {
								k = j
							}
							if e == 91 {
								l = 8
							} else {
								l = 0
							}
							b = k
							c = l
						}
					}
				}
			}
		} else {
			b = l0
			c = d
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		n = c
	}
	return n
}
func Fn8467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, d, e, f, g, h, i, a int32
	*(*int32)(unsafe.Add(b, uint32(l2))) = 11
	c = 1
	if l1-l0 != 3 {
		a = c
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if d != 120 {
		goto b
	}
	e = 0
c:
	f = 1
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+f))))
	if g == 109 {
		h = e
		goto d
	}
	if g != 77 {
		a = f
		goto a
	}
	h = 1
d:
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0+2))))
	if i == 108 {
		goto e
	}
	if i != 76 {
		a = 1
		goto a
	}
	return 0
a:
	return a
b:
	if d != 88 {
		a = c
		goto a
	}
	e = 1
	goto c
e:
	if h != 0 {
		a = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 12
	a = 1
	goto a
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn8559(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[109]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540868, b+16, 19764276)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8587(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[115]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540328, b+16, 19578124)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8658(m *base.Module, l0 int32) {
	a := m.M
	var n, o, f, p, g, d, q, r, s, t, c, h, i, u, v, w int32
	var x, e, j, y, k, b, z int32
	var A, B, C, D, l int64
	n = 0
	o = m.G0
	f = o - 16
	m.G0 = f
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	g = p + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if d == 0 {
		l = 0
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, _consts[109]))
	if r == 2 {
		goto c
	}
	s = 0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = s
	i = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 15
	u = *(*int32)(unsafe.Add(a, _consts[109]))
	if u != 2 {
		goto d
	}
	Fn4272(m, i)
	a = m.M
	v = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = h
	w = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if w == v {
		goto a
	}
	Fn8558(m)
	a = m.M
a:
	m.G0 = c + 16
c:
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	if q == x {
		goto e
	}
	e = l0 + 8
	j = 0
	y = m.G0
	k = 48
	b = y - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn11410(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = D
	m.G0 = b + k
	l = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = f + 16
	return
e:
	Fn8565(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11405(m, c+4)
	a = m.M
	goto a
}
func Fn8685(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[117]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540392
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540528, b+16, 19578304)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8703(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		Fn12725(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(j < k) {
		Fn8596(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn8710(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, x, l, c, y, z, n, f, e, g, h, o, p, q int32
	var i, r, A, s, j, k, t, u, B, d int32
	v = m.G0
	b = v - 48
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	if w == 3 {
		n = 20515504
		goto c
	}
	x = m.G0
	l = 16
	c = x - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19606176
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515464, 4602, 19579719, 3, c+4)
	a = m.M
	m.G0 = c + l
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = z
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if f != e {
		goto e
	}
	t = 1
f:
	m.G0 = b + 48
	return t
d:
	u = 16
	B = m.G0
	d = B - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579719
	Fn11407(m, b+u)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto g
	}
	h = f
h:
	if h != e {
		goto i
	}
	k = 1
b:
	t = base.B2i32(k != 0)
	goto f
a:
	k = j
	goto b
g:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if q < 1 {
		j = p
		goto a
	}
	i = g + 16
	r = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == e {
		goto k
	}
	s = r + -1
	if s == 0 {
		j = p
		goto a
	}
	i = i + 4
	r = s
	goto j
l:
	j = base.B2i32(e == 20218840)
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if o != 0 {
		h = o
		goto h
	}
	goto l
k:
	k = 1
	goto b
}
func Fn8711(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, w, x, l, c, y, z, n, f, e, g, h, o, p, q int32
	var i, r, A, s, j, k, t, u, B, d int32
	v = m.G0
	b = v - 48
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	if w == 3 {
		n = 20515920
		goto c
	}
	x = m.G0
	l = 16
	c = x - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19607328
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515880, 4600, 19579707, 12, c+4)
	a = m.M
	m.G0 = c + l
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = z
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if f != e {
		goto e
	}
	t = 1
f:
	m.G0 = b + 48
	return t
d:
	u = 16
	B = m.G0
	d = B - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579707
	Fn11407(m, b+u)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto g
	}
	h = f
h:
	if h != e {
		goto i
	}
	k = 1
b:
	t = base.B2i32(k != 0)
	goto f
a:
	k = j
	goto b
g:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if q < 1 {
		j = p
		goto a
	}
	i = g + 16
	r = q
j:
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if A == e {
		goto k
	}
	s = r + -1
	if s == 0 {
		j = p
		goto a
	}
	i = i + 4
	r = s
	goto j
l:
	j = base.B2i32(e == 20218840)
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if o != 0 {
		h = o
		goto h
	}
	goto l
k:
	k = 1
	goto b
}
func Fn8767(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, b, j, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[108]))
			if j < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			} else {
				Fn8596(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
	} else {
		Fn12725(m, d)
		a = m.M
	}
	return
}
func Fn8810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, f, g, j, d, c, k, l, n, h, o, p, q int32
	var r, s, t, u int64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn2151(m, e)
	a = m.M
	if f != 0 {
		goto a
	}
	g = b + 48
	j = m.G0
	d = j - 16
	m.G0 = d
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l == 2 {
		goto c
	}
	Fn8559(m, d+15)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	if k == n {
		goto d
	}
	Fn8560(m, g, c)
	a = m.M
e:
	m.G0 = d + 16
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	h = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn8794(m, e, b, o, p)
	a = m.M
	m.G0 = b + 80
	return q
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = 0
	goto f
d:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8561(m, g)
	a = m.M
	goto e
}
func Fn8830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, c, d, f, k, e, g, l int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	c = 3
	d = j
	for {
		f = 15
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d&f)+uint32(_consts[120]))))
		*(*uint8)(unsafe.Add(a, uint32(b+14+c+-2))) = uint8(k)
		e = c + -1
		g = int32(uint32(d)>>4) & f
		if g != 0 {
			c = e
			d = g
			continue
		}
		break
		break
	}
	l = Fn9158(m, l1, 1, 20107708, 2, b+14+e+-1, 3-e)
	a = m.M
	m.G0 = b + 16
	return l
}
func Fn8860(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, f, c, e, g int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if b == 0 {
		} else {
			d = b << 2 & -8
			if d+b == -17 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)))
				Fn12725(m, f-d+-8)
				a = m.M
			}
		}
		Fn12725(m, l0)
		a = m.M
	}
	if l1 == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if c == 0 {
		} else {
			e = c << 2 & -8
			if e+c == -17 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				Fn12725(m, g-e+-8)
				a = m.M
			}
		}
		Fn12725(m, l1)
		a = m.M
	}
	return
}
func Fn8866(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, h, c, e, g, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b+4)))
		if d == 0 {
		} else {
			f = d << 2 & -8
			if f+d == -17 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				Fn12725(m, h-f+-8)
				a = m.M
			}
		}
		Fn12725(m, b)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if e == 0 {
		} else {
			g = e << 2 & -8
			if g+e == -17 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				Fn12725(m, i-g+-8)
				a = m.M
			}
		}
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn8906(m *base.Module) int32 {
	a := m.M
	var i, q, b, d, r, e, j, s, k, t, l, n, u, o, f, v int32
	var w, x, g, h, y, z, c, A int32
	var B, C, D, E, F, G, H, I, p int64
	_ = t
	i = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	d = b + 8
	r = m.G0
	e = r - 48
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, _consts[121]))
	if j == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	h = i
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.G0 = e + 48
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 1 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19766692
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	p = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(p)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(p)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 19766728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[121]))
	if s != 0 {
		goto b
	}
	k = Fn881(m, 16988856, 1)
	a = m.M
	if k == 0 {
		goto b
	}
	t = 0
	l = *(*int32)(unsafe.Add(a, _consts[121]))
	if l != 0 {
		goto e
	}
	n = k
f:
	*(*int32)(unsafe.Add(a, _consts[121])) = n
b:
	u = 0
	o = *(*int32)(unsafe.Add(a, _consts[121]))
	if o == u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	h = 0
	goto a
e:
	n = l
	goto f
g:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, _consts[109]))
	if w == 2 {
		goto i
	}
	Fn8559(m, e+47)
	a = m.M
i:
	x = *(*int32)(unsafe.Add(a, _consts[116]))
	if v == x {
		goto j
	}
	Fn8560(m, e+8, f)
	a = m.M
k:
	g = e + 8
	B = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	h = 1
	goto a
j:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8561(m, e+8)
	a = m.M
	goto k
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 80
	return A
}
func Fn8920(m *base.Module, l0 int32) {
	a := m.M
	var d, j, b, k, e, f, g, c, h, i int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(d) < 2 {
		goto a
	}
	switch d + -2 {
	default:
	case 1:
		goto c
	}
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + -1
	if i == 1 {
		Fn12725(m, l0)
		a = m.M
	}
d:
	return
c:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn8861(m, c+8)
	a = m.M
	if c == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + -1
	if h != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	goto a
	goto a
}
func Fn8939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, c, n, e, H, i, I, b, o, p, J, f, K, q, g int32
	var r, d, L, s, t, N, O, P, Q, R, S, h, j, u, T, v int32
	var w, x, y, z, A, U, k, l, B, C, D, V int32
	var E, W int64
	_ = T
	F = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = F
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if H == 3 {
		goto f
	}
	i = c + 4
	I = m.G0
	b = I - 64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i)+4))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch J + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(K)
	if f == 0 {
		goto i
	}
	Fn9151(m, p, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)+24))
	g = *(*int32)(unsafe.Add(a, uint32(f)+20))
	Fn8938(m, b, f)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	if r != 1 {
		goto c
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if L != 47 {
		goto c
	}
	if uint32(d) < uint32(g) {
		goto j
	}
	s = d + 1
	if uint32(s) <= uint32(g+q) {
		goto k
	}
j:
	Fn8668(m, 19599340, 139, 19599480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return l0
f:
	if e != 0 {
		goto l
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto a
c:
	Fn9152(m, b+24)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 64
	goto m
h:
	Fn9151(m, p, o)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	t = d - g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + (t ^ -1)
	E = base.I64_extend_i32_u(int32(4606)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E | base.I64_extend_i32_u(b+32)
	Fn8586(m, b+12, 16777217, b+48)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = N
	W = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	O = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(O)
	goto d
g:
	Fn8589(m, 19764202, 113, 19765716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8619(m, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = n
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if Q == P {
		goto a
	}
	R = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	j = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if j == 1 {
		goto o
	}
	u = j
p:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(u)
	if j != 1 {
		goto b
	}
	T = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	w = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(v)
	if v == w {
		goto q
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[112]))
	if y == x {
		goto r
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[113]))
	U = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = z
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(z)
	k = x
s:
	l = *(*int32)(unsafe.Add(a, uint32(A+k)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto e
	}
	Fn2143(m, l)
	a = m.M
e:
	D = k + 4
	if y<<2 != D {
		k = D
		goto s
	}
	if U == 0 {
		goto b
	}
	Fn12724(m, A)
	a = m.M
b:
	m.G0 = h + 16
	goto a
l:
	Fn4780(m, e)
	a = m.M
	goto n
o:
	u = R
	goto p
r:
	V = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(V)
	goto b
q:
	Fn10196(m, h+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9002(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		Fn12725(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(j < k) {
		Fn8596(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9006(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i != 0 {
		Fn12725(m, c)
		a = m.M
		return
	}
a:
	return
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(j < k) {
		Fn8596(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9027(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, c, i int32
	var e, j int64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = Fn8807(m, l1, b+12)
	a = m.M
	if g == d {
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 32
		return
	}
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	e = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9028(m *base.Module, l0 int32) {
	a := m.M
	var g, b, c, d, h, i, j, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if h != 0 {
		Fn12725(m, c)
		a = m.M
		return
	}
a:
	return
b:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	if !(i < j) {
		Fn8596(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9032(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, f, l, n, z, p, A, B, g, o, b, C, q, j, k, d int32
	var c, D, E, r, s, F, G, H, t, u, I, v, J, K, e, w int32
	var x, L, N, O, h, i, P, Q int32
	y = m.G0
	f = y - 16
	m.G0 = f
	l = 24
	n = 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+88)))
	if z != 1 {
		h = l
		i = n
		goto a
	}
	p = f + 8
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A != 1 {
		goto f
	}
	q = l1 + 4
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(d) < uint32(c) {
		goto b
	}
	if uint32(j) < uint32(d) {
		goto b
	}
	if c == j {
		goto d
	}
	if c == 0 {
		goto h
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(k+c))))
	if D <= -65 {
		goto b
	}
h:
	if d == j {
		goto d
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(k+d))))
	if E <= -65 {
		goto b
	}
d:
	r = d - c
	s = k + c
i:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(p))) = s
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if F != 1 {
		h = l
		i = n
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H != 47 {
		h = l
		i = n
		goto a
	}
	t = 80
	u = 76
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+84)))
	if I == 3 {
		h = t
		i = u
		goto a
	}
	v = l1 + 72
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = J
	x = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if L == 3 {
		goto j
	}
	Fn9150(m, v, e+4)
	a = m.M
e:
	m.G0 = e + 16
	h = t
	i = u
a:
	P = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = f + 16
	return
b:
	Fn8630(m, k, j, c, d, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 0 {
		q = l1 + 12
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(g) {
		goto k
	}
	if g == b {
		goto c
	}
l:
	Fn8630(m, o, g, b, g, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = g - b
	s = o + b
	goto i
k:
	C = int32(*(*int8)(unsafe.Add(a, uint32(o+b))))
	if C < -64 {
		goto l
	}
	goto c
j:
	Fn4272(m, x)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = w
	O = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if O == N {
		goto e
	}
	Fn8558(m)
	a = m.M
	goto e
}
func Fn9157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, c, d, j, e, f, k int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	c = 5
	d = i
	for {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d&15)+uint32(_consts[120]))))
		*(*uint8)(unsafe.Add(a, uint32(b+12+c+-2))) = uint8(j)
		e = c + -1
		f = int32(uint32(d)>>4) & 4095
		if f != 0 {
			c = e
			d = f
			continue
		}
		break
		break
	}
	k = Fn9158(m, l1, 1, 20107708, 2, b+12+e+-1, 5-e)
	a = m.M
	m.G0 = b + 16
	return k
}
func Fn9207(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, k, l, d int32
	var e, f int64
	g = m.G0
	b = g - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		e = 32
		f = base.I64_extend_i32_u(int32(4630)) << (uint(e) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(c+16)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(c+12)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4675))<<(uint(e)%64) | base.I64_extend_i32_u(c)
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = Fn8793(m, j, k, 16778482, b+8)
		a = m.M
		d = l
	} else {
		i = Fn12190(m, c, l1)
		a = m.M
		d = i
	}
	m.G0 = b + 32
	return d
}
func Fn9246(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, d, e, h int32
	g = m.G0
	a = 16
	b = g - a
	m.G0 = b
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0
	c = 14
	d = 12
	e = 4680
	h = Fn9269(m, l1, 19613189, c, 19612968, c, l0+d, e, 19612982, a, l0+a, e, 19612998, 6, l0+20, 4690, 20111542, 4, b+d, 4691)
	f = m.M
	m.G0 = b + a
	return h
}
func Fn9247(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, a, b, c, d, e, h int32
	g = m.G0
	a = 16
	b = g - a
	m.G0 = b
	*(*int32)(unsafe.Add(f, uint32(b)+12)) = l0
	c = 20
	d = 12
	e = 4680
	h = Fn9269(m, l1, 19612948, c, 19612968, 14, l0+d, e, 19612982, a, l0+a, e, 19612998, 6, l0+c, 4690, 20111542, 4, b+d, 4691)
	f = m.M
	m.G0 = b + a
	return h
}
func Fn9248(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, b, c, d, g int32
	f = m.G0
	a = 16
	b = f - a
	m.G0 = b
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = l0
	c = 12
	d = 4680
	g = Fn9269(m, l1, 19613041, 21, 19612968, 14, l0+c, d, 19612982, a, l0+a, d, 19612998, 6, l0+20, 4690, 20111542, 4, b+c, 4691)
	e = m.M
	m.G0 = b + a
	return g
}
func Fn9249(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, a, b, c, d, g int32
	f = m.G0
	a = 16
	b = f - a
	m.G0 = b
	*(*int32)(unsafe.Add(e, uint32(b)+12)) = l0
	c = 12
	d = 4680
	g = Fn9269(m, l1, 19613320, 17, 19612968, 14, l0+c, d, 19612982, a, l0+a, d, 19612998, 6, l0+20, 4690, 20111542, 4, b+c, 4691)
	e = m.M
	m.G0 = b + a
	return g
}
func Fn9250(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, b, a, c, d, e, h int32
	g = m.G0
	b = 16
	a = g - b
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l0
	c = 12
	d = 10
	e = 4692
	h = Fn9307(m, l1, 19614436, 15, 19592615, 5, l0+c, 4686, 19612806, d, l0+b, 4680, 19614451, 9, l0+20, e, 19603411, d, l0+21, e, 20111542, 4, a+c, 4691)
	f = m.M
	m.G0 = a + b
	return h
}
func Fn9251(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, b, a, c, f int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	c = 12
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l0 + c
	f = Fn9269(m, l1, 19614544, 19, 19592615, 5, l0+24, 4686, 19612806, 10, l0+28, 4680, 19601660, 6, l0, 4693, 20111542, 4, a+c, 4691)
	d = m.M
	m.G0 = a + b
	return f
}
func Fn9257(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, b, a, c, f int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l0 + 32
	c = 12
	f = Fn9269(m, l1, 19617064, 21, 19592620, 13, l0+c, 4697, 19615049, 6, l0+b, 4698, 19601588, 7, l0, 4699, 20111542, 4, a+c, 4700)
	d = m.M
	m.G0 = a + b
	return f
}
func Fn9258(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, c, a, b, f int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l0
	b = 12
	f = Fn9269(m, l1, 19613889, 17, 19613906, b, l0+b, 4701, 19613918, b, l0+c, 4702, 19613930, 11, l0+20, 4703, 20111542, 4, a+b, 4691)
	d = m.M
	m.G0 = a + c
	return f
}
func Fn9262(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l0 + 20
	e = Fn9269(m, l1, 19614510, 15, 19613837, 11, l0+8, 4705, 19602345, 19, l0, 4706, 19612998, 6, l0+32, 4688, 20111542, 4, a+12, 4691)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn9263(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, b, a, c, f int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	c = 12
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l0 + c
	f = Fn9269(m, l1, 19613817, 20, 19592615, 5, l0+24, 4686, 19613837, 11, l0, 4705, 19612998, 6, l0+28, 4688, 20111542, 4, a+c, 4691)
	d = m.M
	m.G0 = a + b
	return f
}
func Fn9305(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, b, j, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[108]))
			if j < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			} else {
				Fn8596(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l == 0 {
	} else {
		Fn12725(m, d)
		a = m.M
	}
	return
}
func Fn9359(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[122]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505688, b+16, 19578324)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9364(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[123]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505816, b+16, 19578264)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9367(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[124]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505672, b+16, 19578284)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9401(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540632, b+16, 19578224)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, d, e, g, b, h, i, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 2 {
		goto b
	}
	switch c + -2 {
	default:
	case 1:
		goto a
	}
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	h = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = m.T0[i].(func(*base.Module) int32)(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	k = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	goto a
b:
	f = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == e {
		goto d
	}
	if c != 1 {
		goto c
	}
	Fn8589(m, 20105324, 93, 20105372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8668(m, 19632748, 43, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	a := m.M
	var b, e, c, d, f, g, l, h int32
	var n, i, o, j, k, p int64
	b = l1 & base.I32_wrap_i64(l2)
	n = *(*int64)(unsafe.Add(a, uint32(l0+b)))
	i = n & -9187201950435737472
	if i != 0 {
		k = i
		f = b
	} else {
		e = b
		c = 8
		for {
			d = (e + c) & l1
			o = *(*int64)(unsafe.Add(a, uint32(l0+d)))
			j = o & -9187201950435737472
			if j == 0 {
				e = d
				c = c + 8
				continue
			}
			break
			break
		}
		k = j
		f = d
	}
	g = (int32(uint32(base.I32_wrap_i64(base.I64_ctz(k)))>>3) + f) & l1
	l = int32(*(*int8)(unsafe.Add(a, uint32(l0+g))))
	if l < 0 {
		h = g
	} else {
		p = *(*int64)(unsafe.Add(a, uint32(l0)))
		h = int32(uint32(base.I32_wrap_i64(base.I64_ctz(p&-9187201950435737472))) >> 3)
	}
	return h
}
func Fn9738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, k, b, h, l, i, j, c int32
	d = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l3)
	a = m.M
	if d != 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if e == 0 {
		goto b
	}
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, e, l3)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	if g != 0 {
		goto c
	}
	return 0
a:
	return c
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+116))
	b = k
	h = g << 2
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	i = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l, l3)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
	j = h + -4
	if j != 0 {
		b = b + 4
		h = j
		goto d
	}
	return 0
}
func Fn9747(m *base.Module, l0 int32) {
	a := m.M
	var d, j, b, k, e, f, g, c, h, i int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(d) < 2 {
		goto a
	}
	switch d + -2 {
	default:
	case 1:
		goto c
	}
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l0 == -1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i + -1
	if i == 1 {
		Fn12725(m, l0)
		a = m.M
	}
d:
	return
c:
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
	if g != 1 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn9745(m, c+8)
	a = m.M
	if c == -1 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + -1
	if h != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	goto a
	goto a
}
func Fn9777(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, b, j, k, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12725(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		Fn12725(m, i)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[108]))
	if j < k {
		goto c
	}
	Fn8596(m, b)
	a = m.M
	return
a:
	return
b:
	Fn9350(m, l0)
	a = m.M
	goto a
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return
}
func Fn9803(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, a, b, e, f, h int32
	g = m.G0
	d = 16
	a = g - d
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b + 52
	e = 4
	f = 12
	h = Fn9269(m, l1, 19617616, 14, 19776939, e, b+64, 4832, 19601588, 7, b+40, 4833, 19604978, f, b, 4834, 20111542, e, a+f, 4691)
	c = m.M
	m.G0 = a + d
	return h
}
func Fn9833(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var f, a, b, c, e, g int32
	f = m.G0
	a = 16
	b = f - a
	m.G0 = b
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	e = 12
	g = Fn9269(m, l1, 19612105, 13, 19601836, 8, c+e, 4686, 19612118, 19, c+a, 4765, 19612137, a, c+20, 4836, 20111542, 4, b+e, 4691)
	d = m.M
	m.G0 = b + a
	return g
}
func Fn9843(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, c, a, b, d, g int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	*(*int32)(unsafe.Add(e, uint32(a)+12)) = b + 8
	d = 10
	g = Fn9269(m, l1, 19616063, 25, 19596960, 6, b+c, 4692, 19598602, d, b+17, 4840, 19592555, d, b, 4706, 19592532, d, a+12, 4841)
	e = m.M
	m.G0 = a + c
	return g
}
func Fn9846(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var f, d, a, b, e, g int32
	f = m.G0
	d = 16
	a = f - d
	m.G0 = a
	b = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = b + 102
	e = 17
	g = Fn9269(m, l1, 19615532, e, 19596960, 6, b+100, 4692, 19612757, 11, b, 4844, 19601809, 22, b+101, 4845, 19601404, e, a+12, 4846)
	c = m.M
	m.G0 = a + d
	return g
}
func Fn9856(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var h, a, b, c, e, f, g, i int32
	h = m.G0
	a = 16
	b = h - a
	m.G0 = b
	c = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = c
	e = 20
	f = 12
	g = 4765
	i = Fn9269(m, l1, 19611960, e, 19596960, 6, c+e, 4692, 19611980, 13, c+f, g, 19611993, a, c+a, g, 20111542, 4, b+f, 4691)
	d = m.M
	m.G0 = b + a
	return i
}
func Fn9933(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, g, b, k, l, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -1 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if f == 0 {
		} else {
			c = e
			g = f
			for {
				b = *(*int32)(unsafe.Add(a, uint32(c)))
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[108]))
				if k < l {
					h = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = i
						if i != 0 {
						} else {
							Fn2143(m, b)
							a = m.M
						}
					}
				} else {
					Fn8596(m, b)
					a = m.M
				}
				j = g + -1
				if j != 0 {
					c = c + 8
					g = j
					continue
				}
				break
				break
			}
		}
		if d == 0 {
		} else {
			Fn12725(m, e)
			a = m.M
		}
	}
	return
}
func Fn10055(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g, h, i, j int32
	var k int64
	d = m.G0
	c = d - 32
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch e + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8586(m, c+12, 16969124, c+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	k = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	j = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
b:
	m.G0 = c + 32
	return
a:
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10056(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, e, f, b, g, h, i, j int32
	var k int64
	d = m.G0
	c = d - 32
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	switch e + -2 {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l1)
	Fn8586(m, c+12, 16969239, c+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	k = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	j = 3
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(j)
b:
	m.G0 = c + 32
	return
a:
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(g)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10258(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, b, j, k, g, h, i, l int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		f = e
		c = d
		for {
			b = *(*int32)(unsafe.Add(a, uint32(c)))
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[108]))
			if j < k {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = h
					if h != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			} else {
				Fn8596(m, b)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				c = c + 4
				continue
			}
			break
			break
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l == 0 {
	} else {
		Fn12725(m, d)
		a = m.M
	}
	return
}
func Fn10316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10260(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		Fn10453(m, b+8, l1, f)
		a = m.M
		Fn9630(m, l0)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 48
	return
}
func Fn10404(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, c, i, e, o, b, j, f, p, q, r, s, g, t, u int32
	var v, d, w, k int32
	var x, y, z, A, B, C, D, E, F, G, H, I, l int64
	h = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	i = 8
	e = c + i
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	j = Fn596(m, l0, b+i)
	a = m.M
	if j < h {
		goto d
	}
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
a:
	m.G0 = b + 96
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch u {
	case 0:
		goto f
	default:
	case 2:
		k = 0
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = I
	v = m.G0
	d = v - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(d))) = 19767160
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 48
	l = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 19767200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = b + 56
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = E
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	goto a
g:
	Fn8561(m, b+56)
	a = m.M
	goto c
h:
	Fn8560(m, b+56, f)
	a = m.M
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
d:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if q == 2 {
		goto i
	}
	Fn8559(m, b+95)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	if p != r {
		goto h
	}
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 80
	return k
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = w
	goto b
}
func Fn10405(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, n, c, i, e, o, b, j, f, p, q, r, s, g, t, u int32
	var v, d, w, k int32
	var x, y, z, A, B, C, D, E, F, G, H, I, l int64
	h = 0
	n = m.G0
	c = n - 80
	m.G0 = c
	i = 8
	e = c + i
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	j = Fn596(m, l0, b+i)
	a = m.M
	if j < h {
		goto d
	}
	if j != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 2
a:
	m.G0 = b + 96
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch u {
	case 0:
		goto f
	default:
	case 2:
		k = 0
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = I
	v = m.G0
	d = v - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(d))) = 19767108
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 48
	l = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 19767144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	g = b + 56
	x = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = y
	z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(e)+20)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = E
	t = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = t
	goto a
g:
	Fn8561(m, b+56)
	a = m.M
	goto c
h:
	Fn8560(m, b+56, f)
	a = m.M
	goto c
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	goto a
d:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, _consts[109]))
	if q == 2 {
		goto i
	}
	Fn8559(m, b+95)
	a = m.M
i:
	r = *(*int32)(unsafe.Add(a, _consts[116]))
	if p != r {
		goto h
	}
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 80
	return k
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = w
	goto b
}
func Fn10422(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, c, i int32
	var e, j int64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = Fn8842(m, l1, b+12)
	a = m.M
	if g == d {
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 32
		return
	}
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	e = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10427(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, b, g, h, c, i int32
	var e, j int64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = Fn8843(m, l1, b+12)
	a = m.M
	if g == d {
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 32
		return
	}
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	e = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, f, g, c, r, d, s, b, h, o, i, p, t, q, j, k int32
	var u, v, w, x, y, e, z, l, A, B int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = n - f
	c = base.I32_div_u_s(g, int32(72))
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(r-d) {
		goto c
	}
	s = m.G0
	b = s - 16
	m.G0 = b
	h = c + d
	if uint32(c) <= uint32(h) {
		goto d
	}
	o = 0
	Fn8629(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + c
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 0 {
		B = *(*int32)(unsafe.Add(a, uint32(l1)))
		Fn12725(m, B)
		a = m.M
	}
	return
b:
	if g == 0 {
		l = e
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, z+e*72, f, g)
	l = e
	goto a
c:
	if n == f {
		l = d
		goto a
	}
	e = d
	goto b
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = y
	goto b
d:
	i = 4
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = p << 1
	if uint32(h) < uint32(q) {
		goto f
	}
	j = h
g:
	if uint32(j) < uint32(i) {
		goto h
	}
	k = j
i:
	Fn8631(m, b+i, p, t, k, 8, 72)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = q
	goto g
h:
	k = i
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	m.G0 = b + 16
	goto e
}
func Fn10470(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540356
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540352, b+16, 19578144)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, h, b, p, q, x, y, e, z, f, g, i, r, d, s int32
	var A, j, k, l, n, t, o, u, v int32
	var B int64
	var C float64
	w = m.G0
	c = w - 96
	m.G0 = c
	h = Fn12722(m, 72)
	a = m.M
	if h != 0 {
		goto e
	}
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = c + 80
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < 0 {
		goto f
	}
	q = 3
g:
	switch q {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	v = c + 8
	Fn10553(m, v, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 2147483711
	base.MemoryCopy(m, h, v, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8629(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8629(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if u < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if 0 <= t {
		goto o
	}
	goto b
l:
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if A != r {
		goto r
	}
	k = s
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	C = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = C
	goto a
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto s
	}
	i = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	goto a
f:
	q = p ^ -2147483648
	goto g
s:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn12721(m, f)
	a = m.M
	if g == 0 {
		goto q
	}
	if f == 0 {
		i = g
		goto d
	}
	base.MemoryCopy(m, g, z, f)
	i = g
	goto d
r:
	if d == 0 {
		k = 1
		l = 0
		goto c
	}
	j = Fn12721(m, d)
	a = m.M
	if j == 0 {
		goto p
	}
	if d == 0 {
		goto t
	}
	base.MemoryCopy(m, j, s, d)
t:
	k = j
	l = d
	goto c
}
func Fn10544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10242(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		Fn10600(m, b+8, l1, l2)
		a = m.M
		Fn9630(m, l0)
		a = m.M
		f = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn10701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, c, p, q, k, r, b, s, l, d, t, f, i, e, u, g int32
	var j, h, v, w, n int32
	var x, y, z, A, B int64
	o = m.G0
	c = o - 48
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10585(m, l0, p+8, l2, l3, l4)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == -1 {
		goto d
	}
	k = c + 8
	r = m.G0
	b = r - 80
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s == -1 {
		goto e
	}
	Fn9659(m, b, l1)
	a = m.M
	Fn10716(m, k, b, l2, l3)
	a = m.M
f:
	m.G0 = b + 80
	Fn9630(m, l0)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
d:
	m.G0 = c + 48
	return
g:
	Fn8964(m, 19582480)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8629(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8629(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d == 0 {
		i = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Fn12721(m, d)
	a = m.M
	if f == 0 {
		goto i
	}
	if d == 0 {
		i = f
		goto a
	}
	base.MemoryCopy(m, f, t, d)
	i = f
a:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		j = l
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = Fn12721(m, e)
	a = m.M
	if g == 0 {
		goto h
	}
	if e == 0 {
		j = g
		goto b
	}
	base.MemoryCopy(m, g, u, e)
	j = g
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if h == 0 {
		goto c
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[108]))
	if w <= v {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483588
	Fn10716(m, k, b+40, l2, l3)
	a = m.M
	goto f
}
func Fn10881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f int32
	var g, h, i, j, k int64
	c = m.G0
	b = c - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	Fn10245(m, l0, d+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
		Fn10453(m, b+8, l1, f)
		a = m.M
		Fn9630(m, l0)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0))) = k
	}
	m.G0 = b + 48
	return
}
func Fn10937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, q, r, i, b, d, c, y, n, o, s, z, A, e, f int32
	var B, C, j, k, l, t, D, E, u, F, G, H, h, v, w, p int32
	x = m.G0
	g = x - 16
	m.G0 = g
	q = 8
	r = g + q
	i = l1 + q
	b = *(*int32)(unsafe.Add(a, uint32(i)+24))
	d = *(*int32)(unsafe.Add(a, uint32(i)+20))
	c = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if c == 0 {
		goto a
	}
	if uint32(c) < uint32(b) {
		goto f
	}
	if b == c {
		goto a
	}
g:
	Fn8630(m, d, b, c, b, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if l == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if -1 < l {
		goto j
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, E, 16908986)
	a = m.M
	h = D
b:
	if h != 0 {
		p = h
		goto c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = 1
	o = 0
	if uint32(b-c) < 3 {
		j = n
		k = o
		goto d
	}
	s = d + c
	z = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(s+2))))
	if (z^12090|(A^47))&65535 != 0 {
		j = n
		k = o
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(i)+36))
	f = c + 3
	if uint32(e) <= uint32(f) {
		j = n
		k = o
		goto d
	}
	if uint32(b) < uint32(e) {
		goto e
	}
	if f == 0 {
		goto k
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if B <= -65 {
		goto e
	}
k:
	if e == b {
		goto l
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(d+e))))
	if C <= -65 {
		goto e
	}
l:
	j = d + f
	k = e - f
d:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	goto h
f:
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+c))))
	if y < -64 {
		goto g
	}
	goto a
e:
	Fn8630(m, d, b, f, e, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	m.G0 = g + 16
	return
i:
	v = 20199788
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < w {
		p = v
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = w + 1
	p = v
	goto c
j:
	if t != 0 {
		u = 0
		F = Fn3049(m, t, l, 1, u, u)
		a = m.M
		h = F
		goto b
	}
	if l == 0 {
		h = 20276568
		goto b
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, H, 16909038)
	a = m.M
	h = G
	goto b
}
func Fn10939(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, g, s, t, h, b, c, d, y, o, i, z, A, e, B, j int32
	var C, f, D, E, k, l, p, q, F, G, u, H, I, J, n, v int32
	var w, r int32
	x = m.G0
	g = x - 16
	m.G0 = g
	s = 8
	t = g + s
	h = l1 + s
	b = *(*int32)(unsafe.Add(a, uint32(h)+24))
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	d = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(b) {
		goto g
	}
	if b == d {
		goto c
	}
h:
	Fn8630(m, c, b, d, b, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < q {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, G, 16908986)
	a = m.M
	n = F
d:
	if n != 0 {
		r = n
		goto e
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = 0
	if 3 <= uint32(b-d) {
		goto l
	}
	k = d
	l = o
a:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(t))) = l
	goto i
g:
	y = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if y < -64 {
		goto h
	}
	goto c
b:
	Fn8630(m, c, b, j, f, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8606(m, e, b, 20106660)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	i = c + d
	z = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(i+2))))
	if (z^12090|(A^47))&65535 != 0 {
		k = i
		l = o
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if e == b {
		k = i
		l = o
		goto a
	}
	if uint32(b) <= uint32(e) {
		goto m
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+e))))
	if B != 58 {
		k = i
		l = o
		goto a
	}
	j = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(h)+40))
	f = C + -1
	if uint32(f) <= uint32(e) {
		goto b
	}
	if uint32(b) < uint32(f) {
		goto b
	}
	if j == b {
		goto f
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(c+j))))
	if D < -64 {
		goto b
	}
	if f == b {
		goto f
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(c+f))))
	if E <= -65 {
		goto b
	}
f:
	k = f - j
	l = c + j
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	m.G0 = g + 16
	return
j:
	v = 20199788
	w = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < w {
		r = v
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = w + 1
	r = v
	goto e
k:
	if p != 0 {
		u = 0
		H = Fn3049(m, p, q, 1, u, u)
		a = m.M
		n = H
		goto d
	}
	if q == 0 {
		n = 20276568
		goto d
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, J, 16909038)
	a = m.M
	n = I
	goto d
}
func Fn10948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, g, o, p, e, u, v, b, c, d, w, x, f, y, z, i int32
	var j, k, l, A, B, q, C, D, E, h, r, s, n int32
	t = m.G0
	g = t - 16
	m.G0 = g
	o = 8
	p = g + o
	e = l1 + o
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u == 1 {
		goto g
	}
	i = 0
	j = 0
e:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	k = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k == 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if -1 < l {
		goto i
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, B, 16908986)
	a = m.M
	h = A
b:
	if h != 0 {
		n = h
		goto c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b = v + 1
	c = *(*int32)(unsafe.Add(a, uint32(e)+24))
	d = *(*int32)(unsafe.Add(a, uint32(e)+20))
	w = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if w != 0 {
		goto j
	}
	if b == 0 {
		goto d
	}
	if uint32(b) < uint32(c) {
		goto k
	}
	if c == b {
		goto d
	}
l:
	Fn8630(m, d, c, b, c, 20106376)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(f) < uint32(b) {
		goto a
	}
	if uint32(c) < uint32(f) {
		goto a
	}
	if c == b {
		goto f
	}
	if b == 0 {
		goto m
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if y <= -65 {
		goto a
	}
m:
	if f == c {
		goto f
	}
	z = int32(*(*int8)(unsafe.Add(a, uint32(d+f))))
	if z <= -65 {
		goto a
	}
f:
	i = d + b
	j = f - b
	goto e
d:
	i = d + b
	j = c - b
	goto e
k:
	x = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if x < -64 {
		goto l
	}
	goto d
a:
	Fn8630(m, d, c, b, f, 20107456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	m.G0 = g + 16
	return
h:
	r = 20199788
	s = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < s {
		n = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = s + 1
	n = r
	goto c
i:
	if k != 0 {
		q = 0
		C = Fn3049(m, k, l, 1, q, q)
		a = m.M
		h = C
		goto b
	}
	if l == 0 {
		h = 20276568
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, E, 16909038)
	a = m.M
	h = D
	goto b
}
func Fn10989(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, i, j, k, l, f, n int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g < 1 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12725(m, h)
				a = m.M
			}
			i = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if i < 1 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+16)))
				Fn12725(m, j)
				a = m.M
			}
			k = *(*int32)(unsafe.Add(a, uint32(b+24)))
			if k < 1 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b+28)))
				Fn12725(m, l)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 40
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	return
}
func Fn10996(m *base.Module, l0 int32) {
	a := m.M
	var v, w, c, i, d, x, y, z, A, B, e, f, j, C, k, l int32
	var n, o, p, q, D, g, h, r, s, t, E, u, F, b, G, H int32
	var I, J, K, L int32
	var N int64
	_ = C
	v = 0
	w = m.G0
	c = w - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	x = *(*int32)(unsafe.Add(a, _consts[127]))
	if x != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return
e:
	u = c + 4
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = G
	N = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540680, b+16, 19764356)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn4272(m, J)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = I
	L = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if L == K {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 32
	goto a
g:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if z == y {
		goto a
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto h
	}
	j = f
i:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(k)
	if k == l {
		goto j
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
l:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	t = g + 4
	if o<<2 != t {
		g = t
		goto l
	}
	if D == 0 {
		goto b
	}
	Fn12724(m, q)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	j = A
	goto i
k:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(E)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, af, ag, ah, q, r, s, G, H int32
	var I, J, K, L, h, i, d, t, u, ai, aj, ak, v, w, x, N int32
	var O, P, Q, R, S, j, k, e, y, z, al, am, an, A, B, C int32
	var T, U, V, W, X, Y, D, E, F, Z, aa, ab, ac, ad, ae int32
	if uint32(l3) < 8 {
		D = l0
		E = l1
		F = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 4
		f = l0 + l
		n = b * 28
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 4
			p = c * 28
			af = Fn11018(m, l0, l0+o, l0+p, c)
			a = m.M
			ag = Fn11018(m, f, f+o, f+p, c)
			a = m.M
			ah = Fn11018(m, g, g+o, g+p, c)
			a = m.M
			q = af
			r = ag
			s = ah
		}
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		H = *(*int32)(unsafe.Add(a, uint32(r)))
		I = base.B2i32(uint32(G) < uint32(H))
		J = *(*int32)(unsafe.Add(a, uint32(s)))
		if I^base.B2i32(uint32(H) < uint32(J)) != 0 {
			K = s
		} else {
			K = r
		}
		if I^base.B2i32(uint32(G) < uint32(J)) != 0 {
			L = q
		} else {
			L = K
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			v = l1
			w = h
			x = i
		} else {
			d = int32(uint32(b) >> 3)
			t = d << 4
			u = d * 28
			ai = Fn11018(m, l1, l1+t, l1+u, d)
			a = m.M
			aj = Fn11018(m, h, h+t, h+u, d)
			a = m.M
			ak = Fn11018(m, i, i+t, i+u, d)
			a = m.M
			v = ai
			w = aj
			x = ak
		}
		N = *(*int32)(unsafe.Add(a, uint32(v)))
		O = *(*int32)(unsafe.Add(a, uint32(w)))
		P = base.B2i32(uint32(N) < uint32(O))
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		if P^base.B2i32(uint32(O) < uint32(Q)) != 0 {
			R = x
		} else {
			R = w
		}
		if P^base.B2i32(uint32(N) < uint32(Q)) != 0 {
			S = v
		} else {
			S = R
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			A = l2
			B = j
			C = k
		} else {
			e = int32(uint32(b) >> 3)
			y = e << 4
			z = e * 28
			al = Fn11018(m, l2, l2+y, l2+z, e)
			a = m.M
			am = Fn11018(m, j, j+y, j+z, e)
			a = m.M
			an = Fn11018(m, k, k+y, k+z, e)
			a = m.M
			A = al
			B = am
			C = an
		}
		T = *(*int32)(unsafe.Add(a, uint32(A)))
		U = *(*int32)(unsafe.Add(a, uint32(B)))
		V = base.B2i32(uint32(T) < uint32(U))
		W = *(*int32)(unsafe.Add(a, uint32(C)))
		if V^base.B2i32(uint32(U) < uint32(W)) != 0 {
			X = C
		} else {
			X = B
		}
		if V^base.B2i32(uint32(T) < uint32(W)) != 0 {
			Y = A
		} else {
			Y = X
		}
		D = L
		E = S
		F = Y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = base.B2i32(uint32(Z) < uint32(aa))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab^base.B2i32(uint32(aa) < uint32(ac)) != 0 {
		ad = F
	} else {
		ad = E
	}
	if ab^base.B2i32(uint32(Z) < uint32(ac)) != 0 {
		ae = D
	} else {
		ae = ad
	}
	return ae
}
func Fn11038(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, h, i, f, j, k, l, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if h == 0 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12725(m, i)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
	} else {
		Fn12725(m, c)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		Fn12725(m, l)
		a = m.M
	}
	if l0 == -1 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + -1
		if g != 1 {
		} else {
			Fn12725(m, l0)
			a = m.M
		}
	}
	return
}
func Fn11039(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, c, a, b, d, g int32
	f = m.G0
	c = 16
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(e, uint32(a)+12)) = l0 + 258
	b = 5
	d = 4868
	g = Fn9269(m, l1, 19624854, 14, 19624842, 7, l0, 4921, 19624825, b, l0+256, d, 19624849, b, l0+257, d, 19624868, b, a+12, 4869)
	e = m.M
	m.G0 = a + c
	return g
}
func Fn11058(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, b, a, c, d, e, h int32
	g = m.G0
	b = 16
	a = g - b
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l0 + 20
	c = 9
	d = 8
	e = 12
	h = Fn9269(m, l1, 19776324, c, 19776333, d, l0+e, 4924, 19776341, 7, l0, 4930, 19776348, d, l0+b, 4637, 19776356, c, a+e, 4710)
	f = m.M
	m.G0 = a + b
	return h
}
func Fn11087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, f, o, x, p, q, h, r, i, d, y, e, j, c, z int32
	var A, B, C, g, s, t, k, l, n, D, u, E, F int32
	var v int64
	w = m.G0
	b = w - 16
	m.G0 = b
	f = b + 4
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = o << 1
	q = l2 + l1
	if uint32(q) < uint32(p) {
		goto d
	}
	h = q
e:
	r = 4
	if uint32(r) < uint32(h) {
		goto f
	}
	i = r
g:
	d = 4
	y = m.G0
	e = y - 16
	m.G0 = e
	j = 1
	v = base.I64_extend_i32_u(d) * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(v)>>32)) == 0 {
		goto h
	}
	k = 0
	l = j
	n = d
a:
	*(*int32)(unsafe.Add(a, uint32(f+n))) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	m.G0 = e + 16
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 1 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		goto j
	}
	Fn8566(m, u, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = p
	goto e
f:
	i = h
	goto g
h:
	c = base.I32_wrap_i64(v)
	if !(uint32(c) <= 2147483644) {
		k = 0
		l = j
		n = d
		goto a
	}
	if o == 0 {
		goto k
	}
	z = Fn12727(m, x, c)
	a = m.M
	g = z
b:
	if g != 0 {
		s = g
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	t = j
m:
	k = c
	l = t
	n = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = s
	t = 0
	goto m
k:
	if c == 0 {
		s = d
		goto c
	}
	if uint32(d) <= uint32(c) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	A = Fn12729(m, e+12, 4, c)
	a = m.M
	if A != 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = B
	goto b
n:
	C = Fn12721(m, c)
	a = m.M
	g = C
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = F
	m.G0 = b + 16
	return
j:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, c int32
	if 1073741823 < uint32(l3) {
		goto a
	}
	b = l3 << 2
	if uint32(b) < 2147483645 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
b:
	if l1 == 0 {
		goto c
	}
	d = Fn12727(m, l2, b)
	a = m.M
	c = d
d:
	if c != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
c:
	e = Fn12722(m, b)
	a = m.M
	c = e
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, aj, ak, al, q, r, s, am, t int32
	var K, an, L, N, ao, O, P, Q, h, i, d, u, v, ap, aq, ar int32
	var w, x, y, as, z, R, at, S, T, au, U, V, W, j, k, e int32
	var A, B, av, aw, ax, C, D, E, ay, F, X, az, Y, Z, aA, aa int32
	var ab, ac, G, H, I, aB, J, ad, aC, ae, af, aD, ag, ah, ai int32
	if uint32(l3) < 8 {
		G = l0
		H = l1
		I = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 4
		f = l0 + l
		n = b * 28
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 4
			p = c * 28
			aj = Fn11202(m, l0, l0+o, l0+p, c)
			a = m.M
			ak = Fn11202(m, f, f+o, f+p, c)
			a = m.M
			al = Fn11202(m, g, g+o, g+p, c)
			a = m.M
			q = aj
			r = ak
			s = al
		}
		am = *(*int32)(unsafe.Add(a, uint32(q)))
		t = 24
		K = int32(uint32(am) >> (uint(t) % 32))
		an = *(*int32)(unsafe.Add(a, uint32(r)))
		L = int32(uint32(an) >> (uint(t) % 32))
		N = base.B2i32(uint32(K) < uint32(L))
		ao = *(*int32)(unsafe.Add(a, uint32(s)))
		O = int32(uint32(ao) >> (uint(t) % 32))
		if N^base.B2i32(uint32(L) < uint32(O)) != 0 {
			P = s
		} else {
			P = r
		}
		if N^base.B2i32(uint32(K) < uint32(O)) != 0 {
			Q = q
		} else {
			Q = P
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			w = l1
			x = h
			y = i
		} else {
			d = int32(uint32(b) >> 3)
			u = d << 4
			v = d * 28
			ap = Fn11202(m, l1, l1+u, l1+v, d)
			a = m.M
			aq = Fn11202(m, h, h+u, h+v, d)
			a = m.M
			ar = Fn11202(m, i, i+u, i+v, d)
			a = m.M
			w = ap
			x = aq
			y = ar
		}
		as = *(*int32)(unsafe.Add(a, uint32(w)))
		z = 24
		R = int32(uint32(as) >> (uint(z) % 32))
		at = *(*int32)(unsafe.Add(a, uint32(x)))
		S = int32(uint32(at) >> (uint(z) % 32))
		T = base.B2i32(uint32(R) < uint32(S))
		au = *(*int32)(unsafe.Add(a, uint32(y)))
		U = int32(uint32(au) >> (uint(z) % 32))
		if T^base.B2i32(uint32(S) < uint32(U)) != 0 {
			V = y
		} else {
			V = x
		}
		if T^base.B2i32(uint32(R) < uint32(U)) != 0 {
			W = w
		} else {
			W = V
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			C = l2
			D = j
			E = k
		} else {
			e = int32(uint32(b) >> 3)
			A = e << 4
			B = e * 28
			av = Fn11202(m, l2, l2+A, l2+B, e)
			a = m.M
			aw = Fn11202(m, j, j+A, j+B, e)
			a = m.M
			ax = Fn11202(m, k, k+A, k+B, e)
			a = m.M
			C = av
			D = aw
			E = ax
		}
		ay = *(*int32)(unsafe.Add(a, uint32(C)))
		F = 24
		X = int32(uint32(ay) >> (uint(F) % 32))
		az = *(*int32)(unsafe.Add(a, uint32(D)))
		Y = int32(uint32(az) >> (uint(F) % 32))
		Z = base.B2i32(uint32(X) < uint32(Y))
		aA = *(*int32)(unsafe.Add(a, uint32(E)))
		aa = int32(uint32(aA) >> (uint(F) % 32))
		if Z^base.B2i32(uint32(Y) < uint32(aa)) != 0 {
			ab = E
		} else {
			ab = D
		}
		if Z^base.B2i32(uint32(X) < uint32(aa)) != 0 {
			ac = C
		} else {
			ac = ab
		}
		G = Q
		H = W
		I = ac
	}
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	J = 24
	ad = int32(uint32(aB) >> (uint(J) % 32))
	aC = *(*int32)(unsafe.Add(a, uint32(H)))
	ae = int32(uint32(aC) >> (uint(J) % 32))
	af = base.B2i32(uint32(ad) < uint32(ae))
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = int32(uint32(aD) >> (uint(J) % 32))
	if af^base.B2i32(uint32(ae) < uint32(ag)) != 0 {
		ah = I
	} else {
		ah = H
	}
	if af^base.B2i32(uint32(ad) < uint32(ag)) != 0 {
		ai = G
	} else {
		ai = ah
	}
	return ai
}
func Fn11211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, f, n, g, c, o, p, af, ag, ah, q, r, s, G, H int32
	var I, J, K, L, h, i, d, t, u, ai, aj, ak, v, w, x, N int32
	var O, P, Q, R, S, j, k, e, y, z, al, am, an, A, B, C int32
	var T, U, V, W, X, Y, D, E, F, Z, aa, ab, ac, ad, ae int32
	if uint32(l3) < 8 {
		D = l0
		E = l1
		F = l2
	} else {
		b = int32(uint32(l3) >> 3)
		l = b << 5
		f = l0 + l
		n = b * 56
		g = l0 + n
		if uint32(b) < 8 {
			q = l0
			r = f
			s = g
		} else {
			c = int32(uint32(b) >> 3)
			o = c << 5
			p = c * 56
			af = Fn11211(m, l0, l0+o, l0+p, c)
			a = m.M
			ag = Fn11211(m, f, f+o, f+p, c)
			a = m.M
			ah = Fn11211(m, g, g+o, g+p, c)
			a = m.M
			q = af
			r = ag
			s = ah
		}
		G = *(*int32)(unsafe.Add(a, uint32(q)))
		H = *(*int32)(unsafe.Add(a, uint32(r)))
		I = base.B2i32(uint32(G) < uint32(H))
		J = *(*int32)(unsafe.Add(a, uint32(s)))
		if I^base.B2i32(uint32(H) < uint32(J)) != 0 {
			K = s
		} else {
			K = r
		}
		if I^base.B2i32(uint32(G) < uint32(J)) != 0 {
			L = q
		} else {
			L = K
		}
		h = l1 + l
		i = l1 + n
		if uint32(b) < 8 {
			v = l1
			w = h
			x = i
		} else {
			d = int32(uint32(b) >> 3)
			t = d << 5
			u = d * 56
			ai = Fn11211(m, l1, l1+t, l1+u, d)
			a = m.M
			aj = Fn11211(m, h, h+t, h+u, d)
			a = m.M
			ak = Fn11211(m, i, i+t, i+u, d)
			a = m.M
			v = ai
			w = aj
			x = ak
		}
		N = *(*int32)(unsafe.Add(a, uint32(v)))
		O = *(*int32)(unsafe.Add(a, uint32(w)))
		P = base.B2i32(uint32(N) < uint32(O))
		Q = *(*int32)(unsafe.Add(a, uint32(x)))
		if P^base.B2i32(uint32(O) < uint32(Q)) != 0 {
			R = x
		} else {
			R = w
		}
		if P^base.B2i32(uint32(N) < uint32(Q)) != 0 {
			S = v
		} else {
			S = R
		}
		j = l2 + l
		k = l2 + n
		if uint32(b) < 8 {
			A = l2
			B = j
			C = k
		} else {
			e = int32(uint32(b) >> 3)
			y = e << 5
			z = e * 56
			al = Fn11211(m, l2, l2+y, l2+z, e)
			a = m.M
			am = Fn11211(m, j, j+y, j+z, e)
			a = m.M
			an = Fn11211(m, k, k+y, k+z, e)
			a = m.M
			A = al
			B = am
			C = an
		}
		T = *(*int32)(unsafe.Add(a, uint32(A)))
		U = *(*int32)(unsafe.Add(a, uint32(B)))
		V = base.B2i32(uint32(T) < uint32(U))
		W = *(*int32)(unsafe.Add(a, uint32(C)))
		if V^base.B2i32(uint32(U) < uint32(W)) != 0 {
			X = C
		} else {
			X = B
		}
		if V^base.B2i32(uint32(T) < uint32(W)) != 0 {
			Y = A
		} else {
			Y = X
		}
		D = L
		E = S
		F = Y
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	ab = base.B2i32(uint32(Z) < uint32(aa))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab^base.B2i32(uint32(aa) < uint32(ac)) != 0 {
		ad = F
	} else {
		ad = E
	}
	if ab^base.B2i32(uint32(Z) < uint32(ac)) != 0 {
		ae = D
	} else {
		ae = ad
	}
	return ae
}
func Fn11240(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, g, h, i, d, j int32
	var e int64
	f = m.G0
	c = 32
	a = f - c
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(b, uint32(l1)))
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = base.I32_ctz(d)
	e = 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(int32(4637))<<(uint(e)%64) | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(int32(4939))<<(uint(e)%64) | base.I64_extend_i32_u(a+8)
	j = Fn8793(m, h, g, 17042928, a+16)
	b = m.M
	m.G0 = a + c
	return j
}
func Fn11347(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var ad, f, n, x, s, y, z, b, A, c, ae, o, B, t, af, e int32
	var C, D, E, h, i, j, ag, ah, p, ai, d, k, F, G, H, I int32
	var u, g, J, K, L, N, O, P, Q, q, R, S, aj, ak, T, al int32
	var am, an, ao, ap, aq int32
	var ar, l, U, as, V, at, r, W, au, X, av, Y, v, Z, aa, aw int64
	var ab, ac, w, ax, ay int64
	ad = m.G0
	f = ad - 32
	m.G0 = f
	if uint64(l1) < 4294967296 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = l1
	s = f + 12
	y = 2
	z = y + n
	if 536870911 <= uint32(z) {
		goto g
	}
	b = n + 3
	A = b << 2
	c = Fn12726(m, A, 1)
	a = m.M
	if c == 0 {
		goto h
	}
	Fn11366(m, c, b, x, n, f+24, y)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(c+b<<2+-4)))
	if ae == 0 {
		goto i
	}
	h = b
	i = b
	j = c
b:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		Fn12725(m, x)
		a = m.M
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ah
	ar = *(*int64)(unsafe.Add(a, uint32(f)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
j:
	m.G0 = f + 32
	return
f:
	p = base.I32_wrap_i64(l1)
	ai = m.G0
	d = ai - 16
	m.G0 = d
	switch p {
	case 0:
		goto k
	case 1:
		goto a
	default:
	}
	if base.I32_popcnt(p) == 1 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == 0 {
		goto a
	}
	F = (k + -1) & 1073741823
	G = F + 1
	H = 3
	I = G & H
	l = base.I64_extend_i32_u(p)
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(F) < uint32(H) {
		Q = u
		Z = 0
		goto m
	}
	g = u
	J = G & 2147483644
	U = 0
n:
	as = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	V = as*l + U
	*(*uint32)(unsafe.Add(a, uint32(g))) = uint32(V)
	K = g + 4
	at = int64(*(*uint32)(unsafe.Add(a, uint32(K))))
	r = 32
	W = at*l + int64(uint64(V)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(K))) = uint32(W)
	L = g + 8
	au = int64(*(*uint32)(unsafe.Add(a, uint32(L))))
	X = au*l + int64(uint64(W)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(L))) = uint32(X)
	N = g + 12
	av = int64(*(*uint32)(unsafe.Add(a, uint32(N))))
	Y = av*l + int64(uint64(X)>>(uint(r)%64))
	*(*uint32)(unsafe.Add(a, uint32(N))) = uint32(Y)
	v = int64(uint64(Y) >> (uint(r) % 64))
	O = g + 16
	P = J + -4
	if P != 0 {
		g = O
		J = P
		U = v
		goto n
	}
	if I == 0 {
		w = v
		goto o
	}
	Q = O
	Z = v
m:
	q = Q
	R = I
	aa = Z
p:
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(q))))
	ab = aw*l + aa
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(ab)
	ac = int64(uint64(ab) >> 32)
	S = R + -1
	if S != 0 {
		q = q + 4
		R = S
		aa = ac
		goto p
	}
	w = ac
o:
	if w == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != aj {
		T = u
		goto q
	}
	Fn11264(m, l0)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = ak
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + 1
	*(*int32)(unsafe.Add(a, uint32(T+k<<2))) = base.I32_wrap_i64(w)
a:
	m.G0 = d + 16
	goto j
r:
	Fn8629(m, 4, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8589(m, 19772984, 73, 19773020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(int32(uint32(b)>>2)) <= uint32(e) {
		h = e
		i = b
		j = c
		goto b
	}
	if uint32(b) < uint32(e) {
		goto s
	}
	if e != 0 {
		goto t
	}
	Fn12724(m, c)
	a = m.M
	C = 0
	h = C
	i = C
	j = 4
	goto b
h:
	Fn8629(m, 4, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	o = z << 2
	B = n + 4
u:
	if o != -4 {
		goto v
	}
	e = 0
	goto c
w:
	if uint32(t) <= uint32(b) {
		e = t
		goto c
	}
	h = b
	i = b
	j = c
	goto b
v:
	t = B + -1
	af = *(*int32)(unsafe.Add(a, uint32(c+o)))
	if af == 0 {
		o = o + -4
		B = t
		goto u
	}
	goto w
t:
	D = e << 2
	E = Fn12727(m, c, D)
	a = m.M
	if E == 0 {
		goto r
	}
	h = e
	i = e
	j = E
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	goto a
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if al == -1 {
		goto x
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if am != 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = an
	ax = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ax
e:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aq
	ay = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto a
d:
	Fn11367(m, d, l0, 0, base.I32_ctz(p))
	a = m.M
	goto e
x:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if ap != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = 17179869184
	goto e
}
func Fn11349(m *base.Module) {
	a := m.M
	var d, e, c, f, g, h, b, i int32
	d = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	switch d {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	e = 2
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(e)
	c = Fn12722(m, 20)
	a = m.M
	if c == 0 {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[129])) = c
	g = 3
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(g)
b:
	return
a:
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11351(m *base.Module) {
	a := m.M
	var d, e, c, f, g, h, b, i int32
	d = int32(*(*uint8)(unsafe.Add(a, _consts[130])))
	switch d {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	e = 2
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(e)
	c = Fn12722(m, 20)
	a = m.M
	if c == 0 {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, _consts[131])) = c
	g = 3
	*(*uint8)(unsafe.Add(a, _consts[130])) = uint8(g)
b:
	return
a:
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, h, s, t, i, j, k, g, b, c, d, l, u, v, n int32
	var o, p, q, w, x, r int32
	if uint32(l2) < 4 {
		b = l0
		c = l1
		d = l2
		goto a
	}
	e = l0
	f = l1
	h = l2
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if s == t {
		goto d
	}
	return 0
a:
	l = 1
	if uint32(d) <= uint32(l) {
		o = b
		p = c
		q = d
		goto b
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if u == v {
		goto e
	}
	return 0
f:
	b = k
	c = j
	d = g
	goto a
d:
	i = 4
	j = f + i
	k = e + i
	g = h + -4
	if 3 < uint32(g) {
		e = k
		f = j
		h = g
		goto c
	}
	goto f
b:
	if q == 0 {
		r = l
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	r = base.B2i32(w == x)
g:
	return r
e:
	n = 2
	o = b + n
	p = c + n
	q = d + -2
	goto b
}
func Fn11363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, b, j, k, d, i, e, f, g int32
	c = 1
	h = 4
	if uint32(l3) <= 1073741823 {
		b = l3 << 2
		if uint32(b) <= 2147483644 {
			if l1 == 0 {
				k = Fn12722(m, b)
				a = m.M
				d = k
			} else {
				j = Fn12727(m, l2, b)
				a = m.M
				d = j
			}
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
				i = 0
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
				i = c
			}
			e = b
			f = i
			g = 8
		} else {
			e = 0
			f = c
			g = h
		}
	} else {
		e = 0
		f = c
		g = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+g))) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn11381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, v, w, b, f, i, j, x, k, g, l, h, y, z, A int32
	var B, C, e, n, o, p, q, r, s, t, u int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(d) {
		u = l1
		goto a
	}
	c = l1 - d
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(c) <= uint32(v-d) {
		e = d
		goto b
	}
	w = m.G0
	b = w - 16
	m.G0 = b
	f = c + d
	if uint32(c) <= uint32(f) {
		goto c
	}
	i = 0
	Fn8629(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = 2
	p = n + e<<(uint(o)%32)
	if uint32(c) < uint32(o) {
		s = e
		t = p
		goto d
	}
	q = c<<2 + -4
	if q == 0 {
		goto e
	}
	base.MemoryFill(m, p, int32(0), q)
e:
	r = e + c
	s = r + -1
	t = n + r<<2 + -4
d:
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = s + 1
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = C
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(f) < uint32(k) {
		goto g
	}
	g = f
h:
	l = 4
	if uint32(l) < uint32(g) {
		goto i
	}
	h = l
j:
	Fn11363(m, b+4, j, x, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = k
	goto h
i:
	h = g
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	m.G0 = b + 16
	goto f
}
func Fn11399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, f, g, j, d, c, k, l, n, h, o, p, q int32
	var r, s, t, u int64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = Fn2151(m, e)
	a = m.M
	if f != 0 {
		goto a
	}
	g = b + 48
	j = m.G0
	d = j - 16
	m.G0 = d
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l == 2 {
		goto c
	}
	Fn8559(m, d+15)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	if k == n {
		goto d
	}
	Fn8560(m, g, c)
	a = m.M
e:
	m.G0 = d + 16
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	h = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = Fn8794(m, e, b, o, p)
	a = m.M
	m.G0 = b + 80
	return q
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = 0
	goto f
d:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8561(m, g)
	a = m.M
	goto e
}
func Fn11446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, d, e, f, g, i, b, j, k int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 2 {
		goto b
	}
	switch c + -2 {
	default:
	case 1:
		goto a
	}
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19764202
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	k = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	goto a
b:
	h = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	if d == e {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if g != 0 {
		goto c
	}
	Fn8668(m, 19632748, 43, 19764664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8668(m, 19632748, 43, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11485(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, u, e, v, i, w, x, y, z, c, f, j, A, k, l, n int32
	var o, p, q, B, g, h, r, s, t, C, D, E, F, G, H, d int32
	var I int32
	_, _ = A, D
	b = 0
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if x == w {
		goto f
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto g
	}
	j = f
h:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto a
	}
	A = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	if k == l {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto j
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	B = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
k:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	t = g + 4
	if o<<2 != t {
		g = t
		goto k
	}
	if B == 0 {
		goto a
	}
	Fn12724(m, q)
	a = m.M
a:
	m.G0 = c + 16
f:
	D = 17103021
	E = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if E != 30 {
		d = b
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if F != 4 {
		d = b
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if G != 255 {
		d = b
		goto b
	}
	H = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	d = base.B2i32(H == 255)
b:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d)
	return 1
d:
	Fn4780(m, i)
	a = m.M
	goto e
g:
	j = y
	goto h
j:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(C)
	goto a
i:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11486(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, i, v, w, x, y, c, f, j, z, k, l, n, o int32
	var p, q, A, g, h, r, s, t, B, C, D, E, F, G, d, H int32
	var I int32
	_, _ = z, C
	b = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if i != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[108])) = u
	w = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if w == v {
		goto f
	}
	x = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if f == 1 {
		goto g
	}
	j = f
h:
	*(*uint8)(unsafe.Add(a, _consts[110])) = uint8(j)
	if f != 1 {
		goto a
	}
	z = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[111])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	if k == l {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	if o == n {
		goto j
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[113]))
	A = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*int64)(unsafe.Add(a, _consts[114])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[112])) = p
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(p)
	g = n
k:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	t = g + 4
	if o<<2 != t {
		g = t
		goto k
	}
	if A == 0 {
		goto a
	}
	Fn12724(m, q)
	a = m.M
a:
	m.G0 = c + 16
f:
	C = 17103021
	D = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if D != 30 {
		d = b
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if E != 4 {
		d = b
		goto b
	}
	F = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	if F != 255 {
		d = b
		goto b
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	d = base.B2i32(G == 255)
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(d)
	return 1
d:
	Fn4780(m, i)
	a = m.M
	goto e
g:
	j = x
	goto h
j:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[111])) = uint8(B)
	goto a
i:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11661(m *base.Module) int32 {
	b := m.M
	var c, f, a, j, d, g, h, k, e int32
	var i int64
	c = int32(*(*int16)(unsafe.Add(b, _consts[136])))
	if c != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(b, _consts[76])) = 28
	a = -1
a:
	switch a + 1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		e = a
	}
c:
	return e
b:
	e = 8
	goto c
f:
	i = *(*int64)(unsafe.Add(b, _consts[137]))
	d = base.I32_wrap_i64(int64(uint64(i) >> 32))
	g = 255
	h = base.I32_wrap_i64(i) & g
	if h == g {
		e = d
		goto c
	}
	if h != 3 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(d)+12))
	m.T0[k].(func(*base.Module, int32))(m, d)
	b = m.M
	goto b
e:
	j = *(*int32)(unsafe.Add(b, _consts[138]))
	if j == 20104424 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[138])) = 20104424
	goto b
d:
	if -2 < c {
		goto g
	}
	switch c&255 + -1 {
	case 0:
		f = 200809
		goto h
	case 1:
		goto i
	default:
	case 3:
		goto j
	case 5, 6:
		goto k
	case 9:
		goto l
	case 10:
		goto m
	}
g:
	f = c
h:
	a = f
	goto a
l:
	a = 0
	goto a
k:
	a = 1
	goto a
m:
	a = 2147483647
	goto a
j:
	a = 65536
	goto a
i:
	a = 131072
	goto a
}
func Fn11740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if e != 1 {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		*(*uint8)(unsafe.Add(a, uint32(b)+7)) = uint8(j)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4968))<<32 | base.I64_extend_i32_u(b+7)
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = Fn8793(m, k, l, 16780778, b+8)
		a = m.M
		c = n
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = *(*int32)(unsafe.Add(a, uint32(g)+12))
		i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, 19777814, 3)
		a = m.M
		c = i
	}
	m.G0 = b + 16
	return c
}
func Fn11837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var c, k, l, f, d, n, a, g, h int32
	var e, i, j int64
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if l5 != l4 {
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
c:
	g = c + l4
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = g
	h = 1
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = g + h
	*(*int32)(unsafe.Add(b, uint32(l0))) = h
	return
a:
	d = 19777948
	n = m.G0
	a = n - 32
	m.G0 = a
	if uint32(l3) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	e = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto f
	}
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l5
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778123, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	c = 0
g:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l2+l4+c))))
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l1+k))))
	if l != 0 {
		goto c
	}
	f = c + 1
	if l5-l4 != f {
		c = f
		goto g
	}
	*(*int32)(unsafe.Add(b, uint32(l0))) = 0
	return
f:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778798, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l5
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	j = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = j | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778798, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l4
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l3
	i = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i | base.I64_extend_i32_u(a+12)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i | base.I64_extend_i32_u(a+8)
	Fn8589(m, 16778741, a+16, d)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11844(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var g, b, a, c, d, e, h int32
	g = m.G0
	b = 16
	a = g - b
	m.G0 = a
	*(*int32)(unsafe.Add(f, uint32(a)+12)) = l0 + 20
	c = 9
	d = 8
	e = 12
	h = Fn9269(m, l1, 19776324, c, 19776333, d, l0+e, 4992, 19776341, 7, l0, 4996, 19776348, d, l0+b, 4637, 19776356, c, a+e, 4710)
	f = m.M
	m.G0 = a + b
	return h
}
func Fn11944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, d, h, e, i, b, c int32
	if l2 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+340))
	if f == 0 {
		goto c
	}
	b = f
	c = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
d:
	Fn11116(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11116(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = Fn12722(m, 2)
	a = m.M
	if e == 0 {
		goto d
	}
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
	b = e
	c = 1
	goto a
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	if g != 0 {
		b = g
		c = 0
		goto a
	}
	d = Fn12722(m, 2)
	a = m.M
	if d == 0 {
		goto e
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
	b = d
	c = h
	goto a
}
func Fn12078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, g, n, c, d, o, b, i, p, j, h, q, r, s, t, u int32
	var e, v, k, w, x, f int32
	var y, z, A int64
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g != n {
		goto a
	}
	c = 4
	d = l0 + c
	o = m.G0
	b = o - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	j = i << 1
	if uint32(c) < uint32(j) {
		goto c
	}
	h = c
d:
	Fn12062(m, b+c, i, p, h, 4, 28)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G0
	f = x - 16
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(f+15)
	Fn8589(m, 16780778, f, 19831564)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = u + g*28
	v = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v
	y = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + k
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + k
	return
c:
	h = j
	goto d
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	m.G0 = b + 16
	goto a
}
func Fn12105(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, a, c, d, g int32
	f = m.G0
	b = 16
	a = f - b
	m.G0 = a
	*(*int32)(unsafe.Add(e, uint32(a)+12)) = l0 + 8
	c = 3
	d = 12
	g = Fn9269(m, l1, 20088389, 10, 20088399, c, l0+d, 4637, 20088402, c, l0, 5020, 20088405, 6, l0+b, 4692, 20088411, c, a+d, 5021)
	e = m.M
	m.G0 = a + b
	return g
}
func Fn12120(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ak, c, j, d, b, A, B, f, C, D, al, k, E, F, G, l int32
	var H, I, am, n, J, K, L, o, N, an, p, O, P, q, Q, R int32
	var ao, ap, S, T, aq, U, V, ar, as, r, W, g, e, s, t, X int32
	var Y, Z, aa, at, u, ab, ac, ad, v, w, h, ae, af, i, au, x int32
	var ag, ah, ai, av, aw, y, z, aj int32
	var ax int64
	ak = m.G0
	c = ak - 32
	m.G0 = c
	j = c + 20
	d = 19781668
	b = 6
	A = Fn12674(m, d, d, b)
	a = m.M
	if A != 0 {
		goto b
	}
	B = 0
c:
	if 0 < B {
		goto d
	}
	f = 3
e:
	C = f + 2
	D = C << 4
	al = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[139])))
	k = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	if uint32(k) < uint32(b) {
		goto f
	}
	E = b
g:
	F = Fn12674(m, al, d, E)
	a = m.M
	if F != 0 {
		goto h
	}
	G = k - b
i:
	if 0 < G {
		goto j
	}
	l = C
k:
	H = l + 1
	I = H << 4
	am = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[139])))
	n = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[140])))
	if uint32(n) < uint32(b) {
		goto l
	}
	J = b
m:
	K = Fn12674(m, am, d, J)
	a = m.M
	if K != 0 {
		goto n
	}
	L = n - b
o:
	if 0 < L {
		goto p
	}
	o = H
q:
	N = o << 4
	an = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	p = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[140])))
	if uint32(p) < uint32(b) {
		goto r
	}
	O = b
s:
	P = Fn12674(m, an, d, O)
	a = m.M
	if P != 0 {
		goto t
	}
	q = p - b
u:
	if q != 0 {
		S = f
		T = 0
		goto v
	}
	Q = int32(uint32(q)>>31) + o
	if 6 < uint32(Q) {
		goto w
	}
	R = Q << 4
	ao = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[141])))
	ap = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[142])))
	S = ao
	T = ap
v:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = T
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aq)
	V = 1
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if ar != V {
		goto x
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(as)
	aj = V
y:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aj)
	m.G0 = c + 32
	return
b:
	B = A
	goto c
d:
	f = 0
	goto e
f:
	E = k
	goto g
h:
	G = F
	goto i
j:
	l = f
	goto k
w:
	U = 7
	Fn8606(m, U, U, 19952388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = n
	goto m
n:
	L = K
	goto o
p:
	o = l
	goto q
r:
	O = p
	goto s
t:
	q = P
	goto u
z:
	Fn8668(m, 19632748, 43, 19832016)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	r = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if r == 0 {
		goto z
	}
	W = c + 8
	g = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = 0
	switch g {
	case 0:
		y = e
		z = e
		goto a
	case 1:
		h = e
		ae = e
		goto A
	default:
	}
	s = 0
	t = g
B:
	X = int32(uint32(t) >> 1)
	Y = X + s
	Z = 4
	aa = r + Y<<(uint(Z)%32)
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	u = *(*int32)(unsafe.Add(a, uint32(aa+Z)))
	if uint32(u) < uint32(l2) {
		goto C
	}
	ab = l2
D:
	ac = Fn12674(m, at, l1, ab)
	a = m.M
	if ac != 0 {
		goto E
	}
	ad = u - l2
F:
	if 0 < ad {
		goto G
	}
	v = Y
H:
	w = t - X
	if 1 < uint32(w) {
		s = v
		t = w
		goto B
	}
	h = v
	ae = w
A:
	af = 4
	i = r + h<<(uint(af)%32)
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i+af)))
	if uint32(x) < uint32(l2) {
		goto I
	}
	ag = l2
J:
	ah = Fn12674(m, au, l1, ag)
	a = m.M
	if ah != 0 {
		goto K
	}
	ai = x - l2
L:
	if ai != 0 {
		y = e
		z = ae
		goto a
	}
	if uint32(g) <= uint32(h) {
		goto M
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(i)+8))
	y = aw
	z = av
a:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	ax = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ax
	aj = 0
	goto y
M:
	Fn8606(m, h, g, 19831964)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	ab = u
	goto D
E:
	ad = ac
	goto F
G:
	v = s
	goto H
I:
	ag = x
	goto J
K:
	ai = ah
	goto L
}
func Fn12191(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, d, g, t, h, i, e, j, c, k, u, v, f, l, n int32
	var o, p, q, w, r, x, y int32
	s = m.G0
	b = s - 16
	m.G0 = b
	d = b + 4
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = g << 1
	i = l2 + l1
	if uint32(i) < uint32(h) {
		e = h
	} else {
		e = i
	}
	j = 8
	if uint32(j) < uint32(e) {
		c = e
	} else {
		c = j
	}
	k = 0
	if k <= c {
		if g == 0 {
			v = Fn12721(m, c)
			a = m.M
			f = v
		} else {
			u = Fn12727(m, t, c)
			a = m.M
			f = u
		}
		if f != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
			n = 0
		} else {
			l = 1
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
			n = l
		}
		o = n
		p = 8
		q = c
	} else {
		o = 1
		p = 4
		q = k
	}
	*(*int32)(unsafe.Add(a, uint32(d+p))) = q
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 1 {
		y = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
		m.G0 = b + 16
		return
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if r == 0 {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		Fn8566(m, r, x)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn12214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, d, b, i, j, c, e, k int32
	var l, f, g int64
	h = m.G0
	d = 32
	b = h - d
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	f = 32
	g = base.I64_extend_i32_u(int32(4630)) << (uint(f) % 64)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(c+12)
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(c+e)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(b)
	k = Fn8793(m, j, i, 16777333, b+e)
	a = m.M
	m.G0 = b + d
	return k
}
func Fn12254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, c, d, o, e, f, b, p, q, r int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -1 {
		c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(a, uint32(o)))
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		if b&1 == 0 {
			r = Fn8793(m, d, c, f, b)
			a = m.M
			return r
		}
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, d, f, int32(uint32(b)>>1))
		a = m.M
		return q
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, h, i, j)
	a = m.M
	return n
}
func Fn12317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, d, h, e, i, c int32
	var f, j int64
	g = m.G0
	b = g - 16
	m.G0 = b
	if l4 == 0 {
		e = 0
		i = Fn12316(m, l0, l1, l2, l3, e, e)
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
			h = Fn12316(m, l0, l1, l2, l3, b, d)
			a = m.M
			c = h
		} else {
			*(*int32)(unsafe.Add(a, _consts[76])) = 28
			c = -1
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	e = Fn12404(m, l1, b+8, 20541028, 20541032, 1)
	a = m.M
	if e == -1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	u = 20541020
	f = Fn12404(m, l3, b+12, u, 20541024, 1)
	a = m.M
	if f == -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[144]))
	w = Fn12390(m, e, t, f, v)
	a = m.M
	g = w
g:
	m.G0 = b + 16
	return g
b:
	o = Fn12367(m, l0, l1, l2, l3)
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
	k = Fn12404(m, l3, d+12, 20541020, 20541024, 1)
	a = m.M
	l = -1
	if k != l {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 44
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
	h = Fn12404(m, l1, c+12, 20541020, 20541024, 1)
	a = m.M
	i = -1
	if h != i {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = 44
	j = i
o:
	m.G0 = c + 16
	return j
a:
	*(*int32)(unsafe.Add(a, _consts[76])) = 44
	g = -1
	goto g
n:
	z = *(*int32)(unsafe.Add(a, _consts[144]))
	A = Fn12390(m, h, z, l2, l3)
	a = m.M
	j = A
	goto o
k:
	D = *(*int32)(unsafe.Add(a, _consts[144]))
	E = Fn12390(m, l0, l1, k, D)
	a = m.M
	n = E
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[76])) = o
	p = -1
	goto i
}
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var e, a, d, f, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	if uint32(l3) < 4 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		d = Fn12375(m, l0, a+8, 1, l3, a+4, a+2)
		b = m.M
		if d == 0 {
			f = *(*int32)(unsafe.Add(b, uint32(a)+4))
			c = f
		} else {
			*(*int32)(unsafe.Add(b, _consts[76])) = d
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[76])) = 58
		c = -1
	}
	m.G0 = a + 16
	return c
}
func Fn12449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, g int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	d = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = Fn12374(m, l0, c, b+12)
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
		*(*int32)(unsafe.Add(a, _consts[76])) = e
		g = d
	}
	m.G0 = b + 16
	return g
}
func Fn12452(m *base.Module, l0 int32) int32 {
	a := m.M
	var Y, A, e, B, f, C, D, g, E, c, r, F, s, G, H, I int32
	var t, u, J, v, K, j, L, b, k, l, n, Z, aa, w, N, o int32
	var x, O, y, d, z, h, P, Q, R, S, p, q, T, U, ab, V int32
	var W, ac, X, i int32
	Y = *(*int32)(unsafe.Add(a, _consts[77]))
	if Y != -1 {
		goto g
	}
	Fn12408(m)
	a = m.M
g:
	if l0&3 == 0 {
		c = l0
		goto b
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A != 0 {
		goto h
	}
	k = l0
e:
	if k == l0 {
		return 0
	}
	l = 0
	n = k - l0
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+n))))
	if Z != 0 {
		i = l
		goto c
	}
	aa = 0
	w = *(*int32)(unsafe.Add(a, _consts[77]))
	if w == aa {
		i = l
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N == 0 {
		i = l
		goto c
	}
	o = N
	x = w + 4
i:
	if n != 0 {
		goto j
	}
	V = 0
k:
	if V != 0 {
		goto l
	}
	W = o + n
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ac == 61 {
		goto m
	}
l:
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	if X != 0 {
		o = X
		x = x + 4
		goto i
	}
	i = l
c:
	return i
a:
	k = b
	goto e
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	F = -2139062144
	if (16843008-r|r)&F != F {
		v = c
		goto f
	}
	s = c
	G = r
n:
	H = G ^ 1027423549
	I = -2139062144
	if (16843008-H|H)&I != I {
		v = s
		goto f
	}
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	J = -2139062144
	if (16843008-u|u)&J == J {
		s = t
		G = u
		goto n
	}
	v = t
f:
	K = v + -1
o:
	j = K + 1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if L == 0 {
		b = j
		goto a
	}
	if L != 61 {
		K = j
		goto o
	}
	b = j
	goto a
p:
	e = l0 + 1
	if e&3 != 0 {
		goto q
	}
	c = e
	goto b
h:
	if A != 61 {
		goto p
	}
	k = l0
	goto e
q:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if B == 0 {
		b = e
		goto a
	}
	if B == 61 {
		b = e
		goto a
	}
	f = l0 + 2
	if f&3 == 0 {
		c = f
		goto b
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if C == 0 {
		b = f
		goto a
	}
	if C == 61 {
		b = f
		goto a
	}
	D = 3
	g = l0 + D
	if g&D == 0 {
		c = g
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if E == 0 {
		b = g
		goto a
	}
	if E == 61 {
		b = g
		goto a
	}
	c = l0 + 4
	goto b
m:
	i = W + 1
	goto c
j:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O != 0 {
		goto r
	}
	T = o
	U = 0
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	V = U - ab
	goto k
r:
	y = l0 + 1
	d = o
	z = n + -1
	h = O
t:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&255 != P {
		p = d
		q = h
		goto d
	}
	if P == 0 {
		p = d
		q = h
		goto d
	}
	if z == 0 {
		p = d
		q = h
		goto d
	}
	Q = 1
	R = d + Q
	S = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if S != 0 {
		y = y + Q
		d = R
		z = z + -1
		h = S
		goto t
	}
	p = R
	q = 0
d:
	T = p
	U = q & 255
	goto s
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, f, c, g, h, e, i int32
	var b int64
	d = 0
	f = m.G0
	c = f - 48
	b = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l1))) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = d
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = base.B2i32(2 < g)
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		return 0
	}
	return 52
}
func Fn12484(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, p, d, q, h, r, s, i, b, e, j, f, g int32
	var k, t int32
	_ = p
	l = *(*int32)(unsafe.Add(a, _consts[84]))
	if l == 20542480 {
		goto b
	}
	c = 20542480
	*(*int32)(unsafe.Add(a, _consts[84])) = c
	n = 0
	*(*int32)(unsafe.Add(a, _consts[145])) = n
	*(*int32)(unsafe.Add(a, _consts[146])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[147])) = 16777216
	o = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, _consts[149])) = o
	*(*int32)(unsafe.Add(a, _consts[150])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[151])) = c
	*(*int32)(unsafe.Add(a, _consts[152])) = c
b:
	p = Fn12513(m, 20541920, 0)
	a = m.M
	d = 20542480
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(q+l0<<2))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 20542480 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0<<2)+uint32(_consts[153]))) = 0
	r = 20541920
	s = *(*int32)(unsafe.Add(a, _consts[154]))
d:
	i = 0
	b = *(*int32)(unsafe.Add(a, _consts[155]))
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
	g = *(*int32)(unsafe.Add(a, _consts[155]))
	if g == b {
		goto i
	}
	k = g
j:
	*(*int32)(unsafe.Add(a, _consts[155])) = k
	t = *(*int32)(unsafe.Add(a, _consts[156]))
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
	Fn12490(m, r, e, s^128)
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
func Fn12499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	p = *(*int32)(unsafe.Add(a, _consts[84]))
	if p == 20542480 {
		goto b
	}
	q = Fn12479(m, 20542480)
	a = m.M
b:
	if g == 0 {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	*(*int32)(unsafe.Add(a, uint32(g))) = r
c:
	*(*uint8)(unsafe.Add(a, _consts[157])) = uint8(o)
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
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	if z == 20542480 {
		goto l
	}
	A = Fn12479(m, 20542480)
	a = m.M
l:
	*(*uint8)(unsafe.Add(a, _consts[157])) = uint8(l)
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
	w = Fn12323(m, l2, c)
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
func Fn12537(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	if 250 < uint32(l0) {
		goto a
	}
	a = int32(*(*int16)(unsafe.Add(c, uint32(l0<<1)+uint32(_consts[158]))))
	if a != 0 {
		goto b
	}
a:
	*(*int32)(unsafe.Add(c, _consts[76])) = 28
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
func Fn12558(m *base.Module, l0 float64) float64 {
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
func Fn12560(m *base.Module, l0 float64, l1 float64) float64 {
	var b, a, c, d, e float64
	b = float64(1)
	a = base.F64_mul(l0, l0)
	c = base.F64_mul(a, float64(0.5))
	d = base.F64_sub(b, c)
	e = base.F64_mul(a, a)
	return base.F64_add(d, base.F64_add(base.F64_sub(base.F64_sub(b, d), c), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, l1))))
}
func Fn12563(m *base.Module, l0 float64, l1 float64, l2 int32) float64 {
	var a, c, b float64
	a = base.F64_mul(l0, l0)
	c = base.F64_add(base.F64_mul(base.F64_mul(a, base.F64_mul(a, a)), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))
	b = base.F64_mul(l0, a)
	if l2 != 0 {
		return base.F64_sub(l0, base.F64_add(base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(l1, float64(0.5)), base.F64_mul(b, c))), l1), base.F64_mul(b, float64(0.16666666666666632))))
	}
	return base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(a, c), float64(-0.16666666666666632))), l0)
}
func Fn12576(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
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
func Fn12580(m *base.Module, l0 float64, l1 int32) float64 {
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
	o = Fn12580(m, base.F64_mul(b, float64(1.8446744073709552e+19)), l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + -64
	e = o
	goto c
}
func Fn12590(m *base.Module, l0 float64, l1 float64) float64 {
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
func Fn12621(m *base.Module, l0 int32) int32 {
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
func Fn12629(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	a := m.M
	var g, b, d, e, h, f int32
	var i, c int64
	g = m.G0
	b = g - 16
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l1
	if uint32(l2) < 3 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		e = *(*int32)(unsafe.Add(a, uint32(d)+12))
		if e != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(d)))
			f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, h, b+8, l2)
			a = m.M
			if -1 < f {
				i = *(*int64)(unsafe.Add(a, uint32(b)+8))
				c = i
			} else {
				c = base.I64_extend_i32_s(f)
			}
		} else {
			*(*int32)(unsafe.Add(a, _consts[76])) = 58
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[76])) = 28
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn12630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = Fn12630(m, l0, b, g)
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
func Fn12660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 5770
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = a + 132
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 143
	f = Fn12716(m, a, l2, l3)
	b = m.M
	m.G0 = a + 144
	return f
}
func Fn12686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12694(m *base.Module, l0 int32, l1 int32) int32 {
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
