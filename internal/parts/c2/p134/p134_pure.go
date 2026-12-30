//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p133"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, b, v, w, c, x, aa, n, o, y, p, z, A, B, ab, C int32
	var ac, D, q, r, E, ad, F, G, s, d, e, ae, af, ag, ah, H int32
	var t, I, u, J, g, ai, aj, ak, al, am, K, h, L, N, i, O int32
	var P, Q, R, f, j, an, ao, ap, k, S, T, l, U, V, W, X int32
	var Y int32
	var aq int64
	_, _ = ak, ap
	Z = m.G0
	b = Z - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	v = 2
	if v < l2 {
		goto k
	}
	w = v
l:
	c = m.Env.PyTuple_FromArray(m, l1+8, w+-2)
	a = m.M
	if c == 0 {
		goto a
	}
	x = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto i
	}
	if n == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
m:
	A = 2
	if l2 < A {
		goto q
	}
	B = A
r:
	ab = m.G1
	C = 0
	ac = Fn532(m, l3, l1+l2<<2, b+56, b+72, B, n, ab+44681, C)
	a = m.M
	if ac < C {
		goto i
	}
	if 1 < l2 {
		goto b
	}
	D = (2 - l2) & 3
	if D == 0 {
		s = l2
		goto s
	}
	q = b + 72 + l2<<2
	r = l2
	E = D
t:
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if ad == 0 {
		f = r
		goto c
	}
	F = r + 1
	G = E + -1
	if G != 0 {
		q = q + 4
		r = F
		E = G
		goto t
	}
	s = F
s:
	if uint32(l2+1) < 3 {
		goto b
	}
	d = b + 72 + s<<2
	e = s
u:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae == 0 {
		f = e
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af != 0 {
		goto v
	}
	f = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 44681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, j+122245, b+32)
	a = m.M
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= W {
		goto j
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	Y = m.G1
	Fn487(m, Y+44643, 20, Y+1194)
	a = m.M
a:
	m.G0 = b + 80
	return 0
k:
	w = l2
	goto l
w:
	f = e + 2
	goto c
x:
	f = e + 3
	goto c
b:
	al = m.G17
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	Fn533(m, am)
	a = m.M
	K = m.G1
	Fn487(m, K+44643, 21, K+1194)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if h == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
h:
	if l2 < 2 {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = I + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < J {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	goto b
q:
	B = l2
	goto r
v:
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag == 0 {
		goto w
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ah == 0 {
		goto x
	}
	H = e + 4
	if H != 2 {
		d = d + 16
		e = H
		goto u
	}
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, g+122245, b)
	a = m.M
	goto d
}
func Fn1223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn1178(m, X+87416, 22, X+3178)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+122245, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[4])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn1178(m, K+87416, 23, K+3178)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn1224(m, l3, x, b+56, b+72, l2, j, af+92332)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn1224(m, l3, x, b+56, b+72, l2, j, aa+92332)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn1241(m *base.Module) int32 {
	a := m.M
	var F, b, q, c, i, G, H, I, J, K, L, N, r, j, O, P int32
	var Q, R, S, T, s, d, U, V, W, X, Y, Z, aa, ab, t, e int32
	var ac, ad, ae, af, ag, ah, ai, aj, u, k, ak, al, am, an, ao, ap int32
	var v, f, aq, ar, as, at, au, av, aw, ax, w, g, ay, az, aA, aB int32
	var aC, aD, aE, aF, x, h, aG, aH, aI, aJ, aK, aL, aM, aN, y, l int32
	var aO, aP, aQ, aR, aS, z, A, B, o, C, p, D, E, n int32
	F = m.G0
	b = F - 64
	m.G0 = b
	q = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		n = q
		goto b
	}
	i = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	I = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	r = Fn1257(m, b+44, b+48, K, L, N, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = r
	if r == 0 {
		goto a
	}
	j = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	s = Fn1257(m, b+40, b+48, R, S, T, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	t = Fn1257(m, b+36, b+48, Z, aa, ab, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = t
	if t == 0 {
		goto a
	}
	e = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	u = Fn1257(m, b+32, b+48, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = u
	if u == 0 {
		goto a
	}
	k = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = al
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	v = Fn1257(m, b+28, b+48, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = v
	if v == 0 {
		goto a
	}
	f = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	aw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	w = Fn1257(m, b+24, b+48, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = w
	if w == 0 {
		goto a
	}
	g = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	x = Fn1257(m, b+20, b+48, aD, aE, aF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37]))) = x
	if x == 0 {
		goto a
	}
	h = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	y = Fn1257(m, b+16, b+48, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41]))) = y
	if y == 0 {
		goto a
	}
	l = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	aR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	aS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	z = Fn1257(m, b+12, b+48, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45]))) = z
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		n = 0
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	o = 0
	if B == o {
		E = o
		goto c
	}
	n = o
b:
	m.G0 = b + 64
	return n
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	goto b
a:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		n = q
		goto b
	}
	p = -1
	D = C + p
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		n = p
		goto b
	}
	E = p
	goto c
}
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, ad, r, s, A, ae, af, d, j, ag, ah, ai, k, B int32
	var c, aj, C, ak, D, al, l, am, an, ao, E, F, ap, n, G, H int32
	var aq, I, ar, J, as, at, e, au, K, av, L, aw, ax, g, t, u int32
	var N, ay, O, az, P, aA, aB, h, aC, Q, aD, R, aE, aF, o, v int32
	var w, x, y, f, S, T, U, V, W, X, Y, p, q, Z, aa, ab int32
	var i int32
	var aG int64
	_, _ = ai, ao
	z = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ad = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == z {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 94231
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 122704
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+122245, b)
	a = m.M
a:
	ab = m.G1
	Fn1707(m, ab+94194, 475, ab+3009)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
f:
	G = 479
	H = 0
	if n != 0 {
		goto k
	}
	t = 0
	u = G
g:
	N = 0
	v = t
	w = N
	x = u
	y = N
h:
	S = v
	T = w
	U = x
	V = y
	W = 0
l:
	Fn1684(m, n)
	a = m.M
	Fn1684(m, S)
	a = m.M
	Fn1684(m, T)
	a = m.M
	Fn1684(m, V)
	a = m.M
	Fn1684(m, W)
	a = m.M
	X = m.G1
	Fn1707(m, X+94194, U, X+3009)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		i = H
		goto b
	}
	p = H
	q = Y
m:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		i = p
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
	goto b
n:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	n = ap
	goto f
o:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	aj = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[47])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if D == 0 {
		goto n
	}
	al = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	n = al
	goto f
d:
	if l2 != 1 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
e:
	ae = m.G1
	af = Fn1792(m, l3, l1+l2<<2, b+64, b+76, l2, r, ae+94231)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto o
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 94231
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+122245, b+32)
	a = m.M
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
r:
	f = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if f == 0 {
		S = e
		T = g
		U = G
		V = h
		W = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	p = f
	q = c
	goto m
s:
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[50])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if P == 0 {
		goto t
	}
	aA = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = aA
u:
	if h != 0 {
		goto v
	}
	v = e
	w = g
	x = 482
	y = 0
	goto h
k:
	aq = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if J == 0 {
		goto w
	}
	as = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = as
x:
	if e != 0 {
		goto y
	}
	t = 0
	u = 480
	goto g
w:
	at = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = at
	goto x
y:
	au = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[49])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if L == 0 {
		goto z
	}
	aw = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	g = aw
A:
	if g != 0 {
		goto s
	}
	t = e
	u = 481
	goto g
z:
	ax = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	g = ax
	goto A
t:
	aB = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = aB
	goto u
v:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if R == 0 {
		goto B
	}
	aE = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	o = aE
C:
	if o != 0 {
		goto r
	}
	v = e
	w = g
	x = 483
	y = h
	goto h
B:
	aF = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	o = aF
	goto C
}
func Fn2449(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+102074)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+92802)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+102030)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G38
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[52])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn2629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn2630(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn2631(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn2632(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn2633(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn2650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, c, b, af, ag, ah, ai, aj, f, x, ak, al, am, an, ao, ap int32
	var aq, y, z, p, q, ar, i, d, as, r, A, l, B, C, s, D int32
	var at, e, au, av, E, aw, ax, ay, az, aA, t, u, F, G, H, I int32
	var J, j, K, g, aB, aC, L, N, O, P, Q, R, n, S, T, U int32
	var V, W, X, Y, k, h, Z, aa, ab, ac, v, aD, ad, o, w int32
	_, _ = am, ay
	ae = m.G0
	c = ae - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch af {
	case 0:
		goto m
	case 1:
		goto n
	default:
		w = 0
	}
h:
	m.G0 = c + 32
	return w
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2466(m, l0)
	a = m.M
	w = o
	goto h
a:
	v = 0
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aD == v {
		o = v
		goto b
	}
	ad = m.G1
	Fn2652(m)
	a = m.M
	Fn2452(m, ad+35496, 265, ad+2445)
	a = m.M
	o = v
	goto b
c:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if h == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if as <= i {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(d+i<<2+16)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
p:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	if l == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < D {
		e = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = D + 1
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = at
q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if av != 0 {
		goto r
	}
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E + 52693
	aw = m.G11
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = m.Env.PyErr_Format(m, ax, E+61685, c+16)
	a = m.M
	k = d
	h = e
	goto c
n:
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	if l2 == q {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+24))
	i = ar
	d = p
	goto d
m:
	ag = m.G5
	if l2 == ag {
		goto t
	}
	if l2 == 0 {
		goto a
	}
	ah = m.G1
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+36199)
	a = m.M
	goto a
t:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(c))) = x + 115234
		ak = m.G41
		al = *(*int32)(unsafe.Add(a, uint32(ak)))
		am = m.Env.PyErr_Format(m, al, x+8717, c)
		a = m.M
		goto a
	}
	an = m.G5
	if f == an {
		ao = m.G1
		ap = m.G10
		aq = *(*int32)(unsafe.Add(a, uint32(ap)))
		m.Env.PyErr_SetString(m, aq, ao+64693)
		a = m.M
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		i = y
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	i = y
	d = f
	goto d
s:
	if p == 0 {
		goto a
	}
	k = p
	h = q
	goto c
o:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto j
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = V
	if V != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	W = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		o = W
		goto b
	}
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(Y))) = X + 1
	o = Y
	goto b
r:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = m.G27
	if az == aA {
		goto u
	}
	J = c + 28
	j = e
	K = -2147483647
	g = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	L = 0
	N = Fn2479(m, j, J, K, L)
	a = m.M
	if g == L {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	if R != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if N != 0 {
		goto w
	}
	k = d
	h = 0
	goto c
u:
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = F + 1
x:
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < G {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = G + 1
y:
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto l
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	J = c + 24
	j = t
	K = 2
	g = u
	goto v
w:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if n == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto g
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	w = N
	goto h
}
func Fn2705(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+102074)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+92802)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+102030)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G38
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[53])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn2899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn2927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn2928(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn2929(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn2930(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn2931(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn2950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn2952(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn2954(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn2953(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn2955(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn3037(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+102074)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+92802)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+102030)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G38
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[54])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn3137(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn3144(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn3146(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn3145(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn3147(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn3271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn3278(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn3280(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn3279(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn3281(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn3291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aw, o, b, ax, ay, y, az, aA, aB, d, K, aC, aD, aE, p, aF int32
	var aG, L, N, z, q, O, aH, P, r, Q, R, S, aI, e, A, c int32
	var aJ, T, aK, B, U, C, V, W, D, E, X, i, F, Y, Z, aL int32
	var aM, aN, aa, ab, ac, k, ad, s, ae, af, aO, ag, G, aP, ah, aQ int32
	var aR, l, ai, aS, aj, H, aT, ak, aU, aV, t, n, I, al, aW, am int32
	var u, an, ao, j, ap, aq, ar, as, at, v, au, f, g, h, w, aX int32
	var av, x, J int32
	_ = aE
	aw = m.G0
	o = aw - 16
	m.G0 = o
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ax {
	case 0:
		goto n
	case 1:
		goto o
	default:
		J = 0
	}
h:
	m.G0 = o + 16
	return J
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3197(m, l0)
	a = m.M
	J = x
	goto h
a:
	Fn3168(m, h)
	a = m.M
	Fn3168(m, g)
	a = m.M
	Fn3168(m, f)
	a = m.M
	w = 0
	Fn3168(m, w)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aX == w {
		x = w
		goto b
	}
	av = m.G1
	Fn3293(m)
	a = m.M
	Fn3186(m, av+35496, 74, av+2222)
	a = m.M
	x = w
	goto b
c:
	au = 0
	f = au
	g = v
	h = au
	goto a
d:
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
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto b
p:
	m.Env.PyErr_Clear(m)
	a = m.M
	j = i
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ac
	if s == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ae {
		goto e
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	if af != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aO = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[55])))
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aP)+72))
	if ah == 0 {
		goto q
	}
	aQ = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, G, ag)
	a = m.M
	l = aQ
r:
	ai = 0
	if l != 0 {
		goto s
	}
	f = ai
	g = 0
	h = k
	goto a
k:
	Y = m.T0[F].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if Y != 0 {
		ab = X
		ac = Y
		k = i
		ad = F
		goto j
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		j = i
		goto d
	}
	aL = m.G18
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	aN = Fn3208(m, Z, aM)
	a = m.M
	if aN != 0 {
		goto p
	}
	aa = 0
	f = aa
	g = aa
	h = i
	goto a
f:
	aJ = m.G28
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A != aJ {
		goto t
	}
	if T <= e {
		j = c
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aK+e<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if U < 1073741824 {
		W = U
		D = B
		goto l
	}
	E = B
m:
	ab = e + 1
	ac = E
	k = c
	ad = 0
	goto j
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	if l2 != 0 {
		goto u
	}
	f = Q
	g = 0
	h = r
	goto a
n:
	ay = m.G5
	if l2 == ay {
		goto v
	}
	y = 0
	if l2 == y {
		v = y
		goto c
	}
	az = m.G1
	aA = m.G10
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	m.Env.PyErr_SetString(m, aB, az+36199)
	a = m.M
	v = y
	goto c
v:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		K = m.G1
		*(*int32)(unsafe.Add(a, uint32(o))) = K + 115234
		aC = m.G41
		aD = *(*int32)(unsafe.Add(a, uint32(aC)))
		aE = m.Env.PyErr_Format(m, aD, K+8717, o)
		a = m.M
		v = 0
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G28
	if p == aF {
		goto w
	}
	aG = m.G29
	if p != aG {
		goto x
	}
w:
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		e = L
		A = p
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	e = L
	A = p
	c = d
	goto f
x:
	z = 0
	q = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if q == z {
		v = z
		goto c
	}
	O = 0
	aH = *(*int32)(unsafe.Add(a, uint32(q)+4))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+112))
	if P == O {
		f = O
		g = z
		h = q
		goto a
	}
	X = -1
	i = q
	F = P
	goto k
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if S != 0 {
		X = R
		i = r
		F = S
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)+4))
	e = R
	A = aI
	c = r
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
	E = D
	goto m
t:
	if T <= e {
		j = c
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		E = C
		goto m
	}
	W = V
	D = C
	goto l
q:
	aR = m.Env.PyObject_GetAttr(m, G, ag)
	a = m.M
	l = aR
	goto r
s:
	aS = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[56])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aT)+72))
	if ak == 0 {
		goto y
	}
	aU = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, H, aj)
	a = m.M
	t = aU
z:
	if t == 0 {
		f = ai
		g = l
		h = k
		goto a
	}
	n = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if n != 0 {
		goto A
	}
	f = t
	g = l
	h = k
	goto a
y:
	aV = m.Env.PyObject_GetAttr(m, H, aj)
	a = m.M
	t = aV
	goto z
A:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = l
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	al = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < al {
		am = I
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = al + 1
	aW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	am = aW
B:
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ab
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	J = n
	goto h
}
func Fn3296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, W, b, X, p, q, u, r, Y, Z, e, i, aa, ab, ac, j int32
	var v, d, ad, w, ae, x, af, k, ag, ah, ai, y, z, aj, c, A int32
	var ak, B, al, C, am, an, g, ao, ap, f, D, E, F, G, H, I int32
	var J, l, n, K, L, N, s, O, P, Q, R, S, h, T, U, V int32
	var o int32
	var aq int64
	_, _ = ac, ai
	t = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t
	X = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == t {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 5111
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
b:
	V = m.G1
	Fn3186(m, V+5083, 123, V+2222)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
h:
	if c == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
o:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto p
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, d, B)
	a = m.M
	g = am
q:
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), int32(0))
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
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if f == 0 {
		goto a
	}
	J = 0
	l = Fn3301(m, f, 1, J)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == J {
		goto s
	}
	if 1073741823 < n {
		h = l
		goto e
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		o = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = h
	goto d
t:
	aj = m.Env.PyObject_GetAttr(m, d, w)
	a = m.M
	c = aj
	goto h
u:
	if e == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if x == 0 {
		goto t
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, d, w)
	a = m.M
	c = af
	goto h
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = v + 1
	d = j
	goto c
g:
	r = 0
	Y = m.G1
	Z = Fn3269(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Y+5111, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < r {
		goto u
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 5111
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+122245, b+32)
	a = m.M
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < u {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = u + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
a:
	S = m.G1
	Fn3186(m, S+5083, 130, S+2222)
	a = m.M
	h = 0
	goto e
p:
	an = m.Env.PyObject_GetAttr(m, d, B)
	a = m.M
	g = an
	goto q
l:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto a
	}
	s = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		P = s
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto a
	}
	P = O
w:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto a
	}
	R = c
	goto l
s:
	if 1073741823 < n {
		goto a
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = f
		goto l
	}
	goto a
	goto a
}
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, W, b, X, p, q, v, r, Y, Z, e, i, aa, ab, ac, j int32
	var w, d, ad, x, ae, y, af, k, ag, ah, ai, z, A, aj, c, B int32
	var ak, C, al, D, am, an, g, ao, ap, f, E, F, G, H, I, J int32
	var s, l, n, K, L, N, t, O, P, Q, R, S, h, T, U, V int32
	var o int32
	var aq int64
	_, _ = ac, ai
	u = 0
	W = m.G0
	b = W - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u
	X = m.G1
	aq = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == u {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto b
	}
	if p == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 50252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122704
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+122245, b)
	a = m.M
b:
	V = m.G1
	Fn3186(m, V+50224, 147, V+2222)
	a = m.M
	o = 0
d:
	m.G0 = b + 64
	return o
h:
	if c == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
o:
	ak = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[56])))
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if D == 0 {
		goto p
	}
	am = m.T0[D].(func(*base.Module, int32, int32) int32)(m, d, C)
	a = m.M
	g = am
q:
	if g == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, ap, b+56, int32(-2147483646), int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto i
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto k
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if f == 0 {
		goto a
	}
	s = 0
	l = Fn3301(m, f, s, s)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if l == s {
		goto s
	}
	if 1073741823 < n {
		h = l
		goto e
	}
	K = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		h = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = l
e:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		o = h
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		o = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = h
	goto d
t:
	aj = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	c = aj
	goto h
u:
	if e == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
c:
	ad = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[58])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+72))
	if y == 0 {
		goto t
	}
	af = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	c = af
	goto h
f:
	if l2 != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = w + 1
	d = j
	goto c
g:
	r = 0
	Y = m.G1
	Z = Fn3269(m, l3, l1+l2<<2, b+56, r, b+52, l2, p, Y+50252, r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Z < r {
		goto u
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
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 50252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 122704
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, i+122245, b+32)
	a = m.M
	goto b
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	goto g
a:
	S = m.G1
	Fn3186(m, S+50224, 150, S+2222)
	a = m.M
	h = 0
	goto e
p:
	an = m.Env.PyObject_GetAttr(m, d, C)
	a = m.M
	g = an
	goto q
l:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
r:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto a
	}
	t = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		P = t
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto a
	}
	P = O
w:
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto a
	}
	R = c
	goto l
s:
	if 1073741823 < n {
		goto a
	}
	L = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L == 0 {
		R = f
		goto l
	}
	goto a
	goto a
}
func Fn3693(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+102074)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+92802)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+102030)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G38
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[60])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn3963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, b, w, Z, j, x, p, y, q, z, aa, ab, r, A, s, B int32
	var k, ac, ad, ae, af, ag, C, t, u, D, ah, E, F, v, c, d int32
	var ai, aj, ak, al, G, am, H, e, f, an, I, ao, ap, J, K, L int32
	var N, O, g, P, Q, R, S, h, l, aq, ar, as, n, T, U, o int32
	var V, W, X, i int32
	var at int64
	_, _ = ae, as
	Y = m.G0
	b = Y - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	at = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	if l3 == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto b
	}
	if j == 0 {
		goto g
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 27185
	ac = m.G10
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = m.Env.PyErr_Format(m, ad, k+122245, b)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if o == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto f
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	X = m.G1
	Fn3913(m, X+89810, 23, X+3408)
	a = m.M
	i = 0
d:
	m.G0 = b + 80
	return i
b:
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if n == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 27185
	aq = m.G10
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	as = m.Env.PyErr_Format(m, ar, l+122245, b+32)
	a = m.M
	goto b
o:
	h = c + 2
	goto a
p:
	h = c + 3
	goto a
e:
	am = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(f)+4))
	I = *(*int32)(unsafe.Add(a, uint32(an)+76))
	if I == 0 {
		goto q
	}
	ao = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, f, H, e)
	a = m.M
	J = ao
r:
	if -1 < J {
		goto s
	}
	K = m.G1
	Fn3913(m, K+89810, 24, K+3408)
	a = m.M
	g = 0
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto j
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if e == 0 {
		i = g
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		i = g
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
		i = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto d
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto t
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
u:
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if ah == 0 {
		h = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto u
	}
	v = E
t:
	if uint32(l2+1) < 3 {
		goto e
	}
	c = v
	d = b + 72 + v<<2
v:
	ai = *(*int32)(unsafe.Add(a, uint32(d)))
	if ai == 0 {
		h = c
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aj != 0 {
		goto w
	}
	h = c + 1
	goto a
l:
	af = m.G1
	ag = Fn3964(m, l3, x, b+56, b+72, l2, j, af+92332)
	a = m.M
	if ag < 0 {
		goto b
	}
	goto k
g:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
h:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	aa = m.G1
	ab = Fn3964(m, l3, x, b+56, b+72, l2, j, aa+92332)
	a = m.M
	if ab < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto h
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ak == 0 {
		goto o
	}
	al = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if al == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto v
	}
	goto e
q:
	ap = m.Env.PyObject_SetAttr(m, f, H, e)
	a = m.M
	J = ap
	goto r
s:
	L = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < N {
		g = L
		goto i
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(O))) = N + 1
	g = O
	goto i
}
func Fn4504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn4514(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn4516(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn4515(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn4517(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn4534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn4815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b, p, R, g, u, q, v, S, T, r, U, V, W, X, h int32
	var Y, Z, aa, ab, ac, ad, i, ae, af, ag, c, d, e, f, s, w int32
	var x, y, z, A, B, C, D, t, E, ah, ai, aj, ak, al, j, F int32
	var G, k, H, I, l, J, K, n, L, N, O, o int32
	var P, am, an int64
	_, _, _, _ = X, aa, ag, al
	Q = m.G0
	b = Q - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	p = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	am = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	if l3 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < 0 {
		goto a
	}
	if g == 0 {
		goto h
	}
	u = l1 + l2<<2
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 25926
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 122704
	Y = m.G10
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, h+122245, b+16)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if k == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if n == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	O = m.G1
	Fn4655(m, O+25899, 583, O+2246)
	a = m.M
	o = 0
f:
	m.G0 = b + 144
	return o
a:
	j = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if j == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if c != 0 {
		goto p
	}
	t = b + 96 | 4
j:
	E = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(t)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 25926
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, E+107563, b+48)
	a = m.M
	goto a
m:
	ab = m.G1
	ac = Fn4764(m, l3, u, b+96, b+128, l2, g, ab+25926)
	a = m.M
	if ac < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 25926
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 122704
	ae = m.G10
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, i+122245, b+64)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto o
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 25926
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	V = m.G10
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, r+107563, b)
	a = m.M
	goto a
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	S = m.G1
	T = Fn4764(m, l3, u, b+96, b+128, l2, g, S+25926)
	a = m.M
	if T < 0 {
		goto a
	}
	goto i
p:
	d = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if d == 0 {
		t = b + 96 | 8
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if e == 0 {
		t = b + 96 | 12
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	s = Fn4816(m, f, c, d, e)
	a = m.M
	if f == 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto l
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		o = s
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		o = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = s
	goto f
}
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, o, V, p, q, t, W, X, u, Y, v, Z, w, c, x int32
	var aa, y, ab, z, d, ac, e, A, ad, ae, af, ag, ah, r, ai, aj int32
	var ak, al, g, am, an, ao, h, ap, aq, ar, i, B, C, j, D, E int32
	var k, F, G, l, H, I, J, f, s, K, L, N, O, P, Q, R int32
	var S, n int32
	var T, as, at int64
	_, _, _, _ = ah, al, ao, ar
	U = m.G0
	b = U - 144
	m.G0 = b
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	o = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = V
	as = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	if l3 == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto l
	default:
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g + 25649
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g + 122704
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, g+122245, b+16)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if l == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	J = m.G1
	Fn4655(m, J+25622, 709, J+2246)
	a = m.M
	n = 0
f:
	m.G0 = b + 144
	return n
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)+128))
	s = Fn4819(m, f, e, c, d)
	a = m.M
	if f == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto j
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = O
	if O != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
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
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < R {
		n = s
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		n = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	n = s
	goto f
a:
	i = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if i == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h + 25649
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h + 122704
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, h+122245, b+48)
	a = m.M
	goto a
h:
	if l2 != 1 {
		goto m
	}
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 25649
	ai = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	aj = m.G10
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = m.Env.PyErr_Format(m, ak, r+107563, b)
	a = m.M
	goto a
i:
	W = m.G1
	X = Fn4764(m, l3, l1+l2<<2, b+96, b+128, l2, p, W+25649)
	a = m.M
	if X < 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if u != 0 {
		c = u
		goto p
	}
	Y = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < v {
		goto q
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = v + 1
q:
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	c = w
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if x != 0 {
		d = x
		goto r
	}
	aa = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < y {
		goto s
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = y + 1
s:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	d = z
r:
	if l2 != 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ac == 0 {
		goto o
	}
t:
	e = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e != 0 {
		goto n
	}
	A = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A + 25649
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, A+107563, b+80)
	a = m.M
	goto a
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = q
	goto i
}
func Fn5341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn5345(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn5346(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn5347(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn5348(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn5349(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn5351(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn5350(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn5352(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn5944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn5947(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn5948(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn5949(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn5950(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, g, b, ay, az, x, aA, aB, aC, e, N, aD, aE, aF, k, aG int32
	var aH, O, P, y, l, Q, aI, R, n, z, S, T, aJ, f, A, d int32
	var aK, U, aL, B, V, C, W, X, D, E, Y, h, F, Z, aa, aM int32
	var aN, aO, ab, j, ac, ad, o, ae, af, aP, c, ag, aQ, aR, aS, ah int32
	var G, aT, aU, aV, ai, aW, aX, p, aj, ak, q, H, al, aY, am, r int32
	var an, ao, i, ap, aq, ar, as, at, au, I, J, s, av, t, u, v int32
	var K, aZ, aw, w, L int32
	_, _ = aF, aS
	ax = m.G0
	g = ax - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto r
	case 1:
		goto s
	default:
		L = 0
	}
i:
	m.G0 = g + 32
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6139(m, l0)
	a = m.M
	L = w
	goto i
b:
	Fn6104(m, u)
	a = m.M
	Fn6104(m, t)
	a = m.M
	Fn6104(m, v)
	a = m.M
	K = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == K {
		w = K
		goto a
	}
	aw = m.G1
	Fn6240(m)
	a = m.M
	Fn6125(m, aw+35496, 47, aw+2338)
	a = m.M
	w = K
	goto a
c:
	av = 0
	t = s
	u = av
	v = av
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
j:
	I = 0
	J = au
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		w = ar
		goto a
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	w = at
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if c != 0 {
		goto u
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag + 56383
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ag+61685, g+16)
	a = m.M
	au = j
	goto j
m:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		j = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		i = h
		goto d
	}
	aM = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn6151(m, aa, aN)
	a = m.M
	if aO != 0 {
		goto t
	}
	au = h
	goto j
g:
	aK = m.G28
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aK {
		goto v
	}
	if U <= f {
		i = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aL+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto n
	}
	E = B
o:
	ab = f + 1
	j = d
	ac = E
	ad = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		I = z
		J = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		h = n
		F = T
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = S
	A = aJ
	d = n
	goto g
r:
	az = m.G5
	if l2 == az {
		goto w
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aA = m.G1
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36199)
	a = m.M
	s = x
	goto c
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 115234
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, N+8717, g)
		a = m.M
		s = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G28
	if k == aG {
		goto x
	}
	aH = m.G29
	if k != aH {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = k
	d = e
	goto g
y:
	y = 0
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == y {
		s = y
		goto c
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if R == Q {
		t = y
		u = l
		v = Q
		goto b
	}
	Y = -1
	h = l
	F = R
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto o
v:
	if U <= f {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto o
	}
	X = W
	D = C
	goto n
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ai == 0 {
		goto p
	}
	aW = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = aW
A:
	if p == 0 {
		I = c
		J = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto B
	}
	t = 0
	u = j
	v = p
	goto b
p:
	aX = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = aX
	goto A
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		am = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = aY
C:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = q
	goto i
}
func Fn6644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn6650(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn6651(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn6652(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn6653(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn6838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, f, y, ak, r, al, i, z, A, am, an, ao, B, c, ap, C int32
	var aq, D, ar, as, e, n, E, F, G, H, I, at, au, J, av, s int32
	var aw, j, K, L, ax, ay, az, N, aA, aB, g, aC, aD, k, O, P int32
	var t, Q, R, S, T, U, d, aE, aF, u, v, V, W, X, Y, l int32
	var h, Z, aa, ab, ac, ad, ae, af, o, p, ag, ah, w, x, b, ai int32
	var q int32
	aj = m.G0
	f = aj - 16
	m.G0 = f
	y = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[68])))
	r = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[69])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ak, r, al)
	a = m.M
	if i == 0 {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	c = i
e:
	ap = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[70])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(aq)+72))
	if D == 0 {
		goto o
	}
	ar = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	e = ar
p:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto q
	}
	if 1073741823 < n {
		goto f
	}
	E = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	F = m.Env.PyObject_IsInstance(m, l1, e)
	a = m.M
	if F != -1 {
		goto r
	}
	o = 134
	p = e
s:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		b = o
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		b = o
		goto a
	}
	w = o
	x = p
g:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = w
a:
	ai = m.G1
	Fn6726(m, ai+37122, b, ai+1482)
	a = m.M
	q = 0
b:
	m.G0 = f + 16
	return q
n:
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A == 0 {
		goto h
	}
	am = m.G13
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_GivenExceptionMatches(m, A, an)
	a = m.M
	if ao != 0 {
		goto t
	}
	b = 134
	goto a
h:
	B = Fn6733(m, r)
	a = m.M
	if B != 0 {
		c = B
		goto e
	}
	b = 134
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
o:
	as = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	e = as
	goto p
c:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = m.G27
	if aE == aF {
		goto u
	}
	l = d
	h = 0
	Z = f + 12
	aa = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = h
	ab = Fn6723(m, l, Z, aa)
	a = m.M
	if h == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if ab != 0 {
		q = ab
		goto b
	}
	b = 138
	goto a
q:
	if n <= 1073741823 {
		goto w
	}
	b = 134
	goto a
r:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto j
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if F == 0 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < I {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	q = l1
	goto b
x:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at)+87)))
	if au&24 == 0 {
		goto y
	}
	J = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[68])))
	s = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	aw = *(*int32)(unsafe.Add(a, uint32(s)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, av, s, aw)
	a = m.M
	if j == 0 {
		goto z
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		d = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = K + 1
	d = j
	goto c
y:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[71])))
	g = Fn6722(m, aB)
	a = m.M
	if g != 0 {
		goto A
	}
	b = 140
	goto a
z:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto k
	}
	ax = m.G13
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_GivenExceptionMatches(m, L, ay)
	a = m.M
	if az != 0 {
		goto B
	}
	b = 138
	goto a
k:
	N = Fn6733(m, s)
	a = m.M
	if N != 0 {
		d = N
		goto c
	}
	b = 138
	goto a
B:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto k
A:
	aC = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[72])))
	k = Fn6760(m, g, aD)
	a = m.M
	if k == 0 {
		o = 140
		p = g
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto l
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	t = 0
	Fn6759(m, k, t, t, t)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(Q <= 1073741823) {
		b = 140
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	S = 140
	if R == 0 {
		w = S
		x = k
		goto g
	}
	b = S
	goto a
w:
	T = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	U = 134
	if T != 0 {
		b = U
		goto a
	}
	w = U
	x = c
	goto g
u:
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = V + 1
C:
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = W + 1
D:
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
	l = u
	h = v
	Z = f + 8
	aa = 2
	goto v
}
func Fn7618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, b int32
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
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ae == 0 {
		goto B
	}
	af = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ae, l2)
	a = m.M
	if af != 0 {
		b = af
		goto a
	}
B:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if ag == 0 {
		goto C
	}
	ah = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ag, l2)
	a = m.M
	if ah != 0 {
		b = ah
		goto a
	}
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if ai == 0 {
		goto D
	}
	aj = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ai, l2)
	a = m.M
	if aj != 0 {
		b = aj
		goto a
	}
D:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if ak == 0 {
		goto E
	}
	al = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ak, l2)
	a = m.M
	if al != 0 {
		b = al
		goto a
	}
E:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if am == 0 {
		goto F
	}
	an = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, am, l2)
	a = m.M
	if an != 0 {
		b = an
		goto a
	}
F:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if ao == 0 {
		goto G
	}
	ap = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, ao, l2)
	a = m.M
	if ap != 0 {
		b = ap
		goto a
	}
G:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if aq == 0 {
		goto H
	}
	ar = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, aq, l2)
	a = m.M
	if ar != 0 {
		b = ar
		goto a
	}
H:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if as == 0 {
		goto I
	}
	at = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, as, l2)
	a = m.M
	if at != 0 {
		b = at
		goto a
	}
I:
	b = 0
a:
	return b
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, ab, b, ac, r, s, z, t, ad, ae, d, l, af, ag, ah, n int32
	var A, c, ai, B, aj, C, ak, o, al, am, an, D, E, ao, e, p int32
	var F, ap, u, aq, j, G, H, ar, as, at, I, f, J, K, L, N int32
	var v, O, au, P, av, Q, aw, ax, g, R, S, T, ay, az, aA, q int32
	var U, V, w, x, W, X, h, i, Y, Z, aa, k int32
	var aB int64
	_, _ = ah, an
	y = 0
	ab = m.G0
	b = ab - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ac = m.G1
	aB = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == y {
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
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 70035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 122704
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, o+122245, b)
	a = m.M
a:
	aa = m.G1
	Fn7562(m, aa+70009, 923, aa+2283)
	a = m.M
	k = 0
b:
	m.G0 = b + 80
	return k
h:
	p = 0
	if e == p {
		x = p
		goto c
	}
	F = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[77])))
	aq = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ap, u, aq)
	a = m.M
	if j == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		f = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = G + 1
	f = j
i:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto k
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if e == f {
		goto q
	}
	v = m.G21
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O < 1073741824 {
		V = O
		w = v
		goto l
	}
	h = c
	i = v
d:
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Y {
		k = i
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	if Z != 0 {
		k = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	k = i
	goto b
r:
	ao = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	e = ao
	goto h
s:
	if d == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	ai = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(aj)+72))
	if C == 0 {
		goto r
	}
	ak = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	e = ak
	goto h
f:
	if l2 != 1 {
		goto o
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	c = n
	goto e
g:
	t = 0
	ad = m.G1
	ae = Fn7687(m, l3, l1+l2<<2, b+64, t, b+76, l2, r, ad+70035, t)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ae < t {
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
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 70035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 122704
	af = m.G10
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = m.Env.PyErr_Format(m, ag, l+122245, b+32)
	a = m.M
	goto a
n:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < z {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = z + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto g
c:
	Fn7518(m, x)
	a = m.M
	W = m.G1
	Fn7562(m, W+70009, 929, W+2283)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		k = p
		goto b
	}
	h = X
	i = p
	goto d
p:
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		goto v
	}
	ar = m.G13
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	at = m.Env.PyErr_GivenExceptionMatches(m, H, as)
	a = m.M
	if at == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
v:
	I = Fn7565(m, u)
	a = m.M
	if I != 0 {
		f = I
		goto i
	}
w:
	x = e
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = V + 1
	h = c
	i = w
	goto d
q:
	au = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[78])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if Q == 0 {
		goto x
	}
	aw = m.T0[Q].(func(*base.Module, int32, int32) int32)(m, c, P)
	a = m.M
	g = aw
y:
	R = 0
	if g == R {
		x = R
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		goto m
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	ay = m.G5
	az = m.G21
	aA = m.G22
	if g == ay {
		goto z
	}
	q = az
A:
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741824 <= U {
		h = c
		i = q
		goto d
	}
	V = U
	w = q
	goto l
x:
	ax = m.Env.PyObject_GetAttr(m, c, P)
	a = m.M
	g = ax
	goto y
z:
	q = aA
	goto A
}
func Fn7738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn7740(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn7741(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn7742(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn7743(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn7936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, ac, b, s, t, c, u, o, p, v, w, ad, ae, x, af, y int32
	var ag, z, e, A, ah, B, ai, C, f, g, D, aj, ak, al, am, an int32
	var q, ao, ap, aq, ar, h, E, F, as, G, at, i, H, I, J, K int32
	var L, N, O, P, Q, au, R, av, aw, j, ax, ay, az, k, S, T int32
	var l, U, V, n, W, X, Y, Z, aa, d int32
	var ab, aA, aB int64
	_, _, _ = an, ar, az
	r = 0
	ac = m.G0
	b = ac - 96
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	s = 1
	if s < l2 {
		goto n
	}
	t = s
o:
	c = m.Env.PyTuple_FromArray(m, l1+4, t+-1)
	a = m.M
	if c == 0 {
		d = r
		goto a
	}
	u = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aB
	if l3 == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	if l2 == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	w = 0
	ad = m.G1
	ae = Fn7913(m, l3, l1+l2<<2, b+64, b+80|4, w, o, ad+38218)
	a = m.M
	if ae < w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x != 0 {
		e = x
		goto q
	}
	af = m.G47
	y = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < y {
		goto r
	}
	ag = m.G47
	*(*int32)(unsafe.Add(a, uint32(ag))) = y + 1
r:
	z = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	e = z
q:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if A != 0 {
		f = A
		goto s
	}
	ah = m.G47
	B = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < B {
		goto t
	}
	ai = m.G47
	*(*int32)(unsafe.Add(a, uint32(ai))) = B + 1
t:
	C = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	f = C
s:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if g != 0 {
		goto u
	}
	D = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D + 38218
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = m.Env.PyErr_Format(m, am, D+107563, b+48)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if h == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	if F != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if n == 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < W {
		goto f
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	if X != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= Y {
		goto j
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aa = m.G1
	Fn7809(m, aa+38187, 389, aa+1441)
	a = m.M
	d = r
a:
	m.G0 = b + 96
	return d
n:
	t = l2
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38218
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 122704
	ax = m.G10
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	az = m.Env.PyErr_Format(m, ay, j+122245, b)
	a = m.M
	goto b
u:
	as = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < G {
		goto v
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = G + 1
v:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto k
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto l
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		goto m
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	au = m.G5
	if 1073741824 <= Q {
		d = au
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	av = m.G5
	if R != 0 {
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aw = m.G5
	d = aw
	goto a
h:
	if l2 < 1 {
		goto i
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 38218
	ao = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao
	ap = m.G10
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, q+107563, b+32)
	a = m.M
	goto c
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, X, b, Y, u, x, Z, aa, f, y, ab, ac, ad, ae, af, v int32
	var ag, ah, ai, aj, z, A, B, q, C, ak, D, E, k, al, am, F int32
	var G, H, I, J, r, an, ao, ap, c, K, s, d, L, aq, ar, as int32
	var N, at, au, av, l, O, aw, ax, ay, az, e, n, o, P, Q, i int32
	var j, R, h, g, S, T, t, U, V, W, p int32
	var aA int64
	_, _, _, _ = af, aj, al, ap
	w = 0
	X = m.G0
	b = X - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	Y = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aA
	if l3 == w {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto a
	}
	if u == 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	x = 0
	Z = m.G1
	aa = Fn7913(m, l3, l1+l2<<2, b+64, b+76, x, u, Z+37423)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa < x {
		goto l
	}
	if f != 0 {
		goto m
	}
	y = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 37423
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	ad = m.G10
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = m.Env.PyErr_Format(m, ae, y+107563, b+48)
	a = m.M
a:
	W = m.G1
	Fn7809(m, W+37392, 677, W+1441)
	a = m.M
	p = 0
d:
	m.G0 = b + 80
	return p
c:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		goto i
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = T
	if T != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if t == 0 {
		p = g
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		p = g
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		p = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	p = g
	goto d
b:
	R = m.G1
	Fn7809(m, R+37392, i, R+1441)
	a = m.M
	h = j
	g = 0
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = K + 1
n:
	s = 732
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		i = s
		j = c
		goto b
	}
	L = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	ar = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[84])))
	as = m.Env.PyDict_SetItem(m, d, aq, ar)
	a = m.M
	if as < 0 {
		goto e
	}
	N = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	au = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	av = m.Env.PyDict_SetItem(m, d, at, au)
	a = m.M
	if av < 0 {
		goto e
	}
	l = m.G1
	O = 0
	aw = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	ax = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[88])))
	ay = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[89])))
	az = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[90])))
	e = Fn7799(m, l+847480, O, aw, c, ax, ay, az)
	a = m.M
	if e == O {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = d
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	if n == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= o {
		h = c
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	if o == 1073741823 {
		h = c
		g = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		h = c
		g = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = c
	g = e
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 37423
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, r+122245, b+16)
	a = m.M
	goto a
m:
	B = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[91])))
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[92])))
	if C < 1 {
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if ak != 12 {
		goto k
	}
	D = m.G1
	E = C + -1
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[92]))) = E
	k = *(*int32)(unsafe.Add(a, uint32(D+971476+E<<2)+1772))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	al = m.Env.PyObject_Init(m, k, q)
	a = m.M
	m.Env.PyObject_GC_Track(m, k)
	a = m.M
	c = k
	goto j
l:
	if f == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
g:
	if l2 != 0 {
		goto h
	}
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 37423
	ag = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, v+107563, b)
	a = m.M
	goto a
k:
	am = *(*int32)(unsafe.Add(a, uint32(q)+152))
	F = m.T0[am].(func(*base.Module, int32, int32) int32)(m, q, 0)
	a = m.M
	if F != 0 {
		c = F
		goto j
	}
	G = 677
	H = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		i = G
		j = H
		goto b
	}
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = I + 1
	i = G
	j = J
	goto b
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		i = s
		j = c
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
		i = s
		j = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = s
	j = c
	goto b
}
func Fn8187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn8194(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn8196(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn8195(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn8197(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn8200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, b, w, W, g, x, o, y, p, z, X, Y, q, A, r, B int32
	var h, Z, aa, ab, ac, ad, C, s, t, D, ae, E, F, u, c, d int32
	var af, ag, ah, ai, G, H, aj, ak, al, am, e, v, I, J, K, i int32
	var L, N, j, O, P, f, k, an, ao, ap, l, Q, R, n, S, T int32
	var U int32
	var aq int64
	_, _ = ab, ap
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	aq = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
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
	x = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 27185
	Z = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, h+122245, b)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < S {
		goto f
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = T
	if T != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	U = m.G1
	Fn8000(m, U+83866, 625, U+3548)
	a = m.M
e:
	m.G0 = b + 80
	return 0
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 83906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, k+122245, b+32)
	a = m.M
	goto c
o:
	f = c + 2
	goto a
p:
	f = c + 3
	goto a
b:
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	aj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	e = Fn7993(m, am, b+60, -2147483647)
	a = m.M
	if e == H {
		goto g
	}
	v = 0
	Fn8035(m, e, v, v, v)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto g
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	K = m.G1
	Fn8000(m, K+83866, 628, K+3548)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if i == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto e
k:
	C = (2 - l2) & 3
	if C == 0 {
		u = l2
		goto q
	}
	s = l2
	t = b + 72 + l2<<2
	D = C
r:
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if ae == 0 {
		f = s
		goto a
	}
	E = s + 1
	F = D + -1
	if F != 0 {
		s = E
		t = t + 4
		D = F
		goto r
	}
	u = E
q:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = u
	d = b + 72 + u<<2
s:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if af == 0 {
		f = c
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ag != 0 {
		goto t
	}
	f = c + 1
	goto a
l:
	ac = m.G1
	ad = Fn8137(m, l3, x, b+56, b+72, l2, g, ac+83906)
	a = m.M
	if ad < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = p
	X = m.G1
	Y = Fn8137(m, l3, x, b+56, b+72, l2, g, X+83906)
	a = m.M
	if Y < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto j
t:
	ah = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if ai == 0 {
		goto p
	}
	G = c + 4
	if G != 2 {
		c = G
		d = d + 16
		goto s
	}
	goto b
	goto b
}
func Fn8202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 81960
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+122245, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8000(m, V+81920, 641, V+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 81960
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8000(m, L+81920, 650, L+3548)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8137(m, l3, y, b+56, b+72, l2, i, ad+81960)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8137(m, l3, y, b+56, b+72, l2, i, Y+81960)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn8203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 79431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+122245, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8000(m, V+79391, 652, V+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 79431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[98])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8000(m, L+79391, 661, L+3548)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8137(m, l3, y, b+56, b+72, l2, i, ad+79431)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8137(m, l3, y, b+56, b+72, l2, i, Y+79431)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn8302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, x, X, i, y, q, z, r, A, Y, Z, s, B, t, C int32
	var j, aa, ab, ac, ad, ae, D, u, v, E, af, F, G, w, c, d int32
	var ag, ah, ai, aj, H, e, I, ak, al, am, J, K, L, f, k, N int32
	var O, l, P, Q, g, n, an, ao, ap, o, R, S, p, T, U, V int32
	var h int32
	var aq int64
	_, _ = ac, ap
	W = m.G0
	b = W - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	x = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	aq = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aq
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto c
	}
	if i == 0 {
		goto i
	}
	y = l1 + l2<<2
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
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 74074
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27185
	aa = m.G10
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_Format(m, ab, j+122245, b)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if p == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = U
	if U != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	V = m.G1
	Fn8000(m, V+74034, 2349, V+3548)
	a = m.M
	h = 0
e:
	m.G0 = b + 80
	return h
c:
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == 0 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 74074
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 27185
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, n+122245, b+32)
	a = m.M
	goto c
o:
	g = c + 2
	goto a
p:
	g = c + 3
	goto a
b:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto g
	}
	I = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	al = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	am = m.Env.PyDict_SetItem(m, e, ak, al)
	a = m.M
	if -1 < am {
		f = e
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	L = m.G1
	Fn8000(m, L+74034, 2363, L+3548)
	a = m.M
	f = 0
q:
	k = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if k == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto h
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		h = f
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		h = f
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		h = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	h = f
	goto e
k:
	D = (2 - l2) & 3
	if D == 0 {
		w = l2
		goto r
	}
	u = l2
	v = b + 72 + l2<<2
	E = D
s:
	af = *(*int32)(unsafe.Add(a, uint32(v)))
	if af == 0 {
		g = u
		goto a
	}
	F = u + 1
	G = E + -1
	if G != 0 {
		u = F
		v = v + 4
		E = G
		goto s
	}
	w = F
r:
	if uint32(l2+1) < 3 {
		goto b
	}
	c = w
	d = b + 72 + w<<2
t:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if ag == 0 {
		g = c
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ah != 0 {
		goto u
	}
	g = c + 1
	goto a
l:
	ad = m.G1
	ae = Fn8137(m, l3, y, b+56, b+72, l2, i, ad+74074)
	a = m.M
	if ae < 0 {
		goto c
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	C = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < C {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = C + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	Y = m.G1
	Z = Fn8137(m, l3, y, b+56, b+72, l2, i, Y+74074)
	a = m.M
	if Z < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto b
	}
	goto k
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto j
u:
	ai = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ai == 0 {
		goto o
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if aj == 0 {
		goto p
	}
	H = c + 4
	if H != 2 {
		c = H
		d = d + 16
		goto t
	}
	goto b
	goto b
}
func Fn9080(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn9081(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn9082(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn9083(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn9084(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn9155(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, i, e, aj, v, k, q, ak, al, am, an, l, ao, ap, aq, ar int32
	var as, at, B, C, D, j, E, F, b, w, au, av, aw, n, x, G int32
	var ax, ay, az, H, aA, aB, aC, I, aD, J, aE, o, K, L, g, aF int32
	var aG, aH, aI, r, N, O, P, Q, R, aJ, aK, aL, y, S, T, U int32
	var V, s, W, h, z, X, aM, A, Y, Z, t, aa, aN, aO, aP, aQ int32
	var aR, u, ab, ac, ad, f, c, d, ae, af, ag, ah, p int32
	ai = m.G0
	i = ai - 16
	m.G0 = i
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto p
	}
	p = -1
c:
	m.G0 = i + 16
	return p
p:
	aj = m.G1
	v = m.Env.PyObject_GetAttrString(m, l0, aj+102074)
	a = m.M
	if v != 0 {
		j = v
		goto h
	}
	k = 0
	q = -1
	ak = m.G4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_ExceptionMatches(m, al)
	a = m.M
	if am == k {
		c = q
		d = k
		goto b
	}
	an = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	l = m.Env.PyObject_GetAttrString(m, l0, an+92802)
	a = m.M
	if l != 0 {
		goto q
	}
	ao = m.G4
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_ExceptionMatches(m, ap)
	a = m.M
	if aq == 0 {
		c = q
		d = k
		goto b
	}
	ar = m.G1
	as = m.G3
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	m.Env.PyErr_SetString(m, at, ar+102030)
	a = m.M
	c = q
	d = k
b:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if d == 0 {
		p = c
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		p = c
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = c
	goto c
h:
	E = 0
	F = m.Env.PySequence_GetItem(m, j, E)
	a = m.M
	if F == E {
		goto r
	}
	b = F
	w = 1
s:
	if v != 0 {
		goto d
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if av&16 == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aw == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = n & 32
	switch int32(uint32(n)>>2)&7 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
	if x == 0 {
		goto v
	}
	if n&64 != 0 {
		goto w
	}
	I = 28
x:
	J = b + I
y:
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	o = aE
e:
	if o != 95 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	R = m.Env.PySequence_GetItem(m, j, w)
	a = m.M
	if R != 0 {
		b = R
		w = w + 1
		goto s
	}
r:
	aJ = m.G38
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_ExceptionMatches(m, aK)
	a = m.M
	if aL != 0 {
		goto z
	}
	y = 1
j:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	U = 0
	V = -1
	if y != 0 {
		c = V
		d = U
		goto b
	}
	s = m.Env.PyDict_Items(m, e)
	a = m.M
	if s == 0 {
		c = V
		d = U
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if W < 1 {
		goto A
	}
	h = -1
	z = 0
	X = W
B:
	aM = *(*int32)(unsafe.Add(a, uint32(s)+12))
	A = *(*int32)(unsafe.Add(a, uint32(aM+z)))
	if A == 0 {
		f = h
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if Y == 0 {
		f = h
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if Z == 0 {
		f = h
		goto a
	}
	t = m.Env.PyUnicode_FromObject(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = t
	if t == 0 {
		f = h
		goto a
	}
	aa = m.Env.PyUnicode_GetLength(m, t)
	a = m.M
	if 0 < aa {
		goto C
	}
	if aa < 0 {
		u = t
		goto l
	}
D:
	ad = X + -1
	if ad != 0 {
		z = z + 4
		X = ad
		goto B
	}
A:
	f = 0
a:
	c = f
	d = s
	goto b
q:
	B = m.Env.PyMapping_Keys(m, l)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto m
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if B == 0 {
		c = q
		d = k
		goto b
	}
	j = B
	goto h
E:
	y = int32(uint32(r) >> 31)
	goto j
d:
	g = m.Env.PyObject_GetAttr(m, l0, b)
	a = m.M
	if g != 0 {
		goto F
	}
	r = -1
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto o
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
o:
	if g == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto g
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if r != 0 {
		goto E
	}
	goto f
u:
	if x == 0 {
		goto G
	}
	if n&64 != 0 {
		goto H
	}
	H = 28
I:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b+H))))
	o = aA
	goto e
t:
	if x == 0 {
		goto J
	}
	if n&64 != 0 {
		goto K
	}
	G = 28
L:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(b+G))))
	o = ax
	goto e
J:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+28))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	o = az
	goto e
K:
	G = 20
	goto L
G:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	o = aC
	goto e
H:
	H = 20
	goto I
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+28))
	J = aD
	goto y
w:
	I = 20
	goto x
F:
	aF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G9
	if aF == aG {
		aH = m.Env.PyDict_SetItem(m, e, b, g)
		a = m.M
		r = aH
		goto n
	}
	aI = m.Env.PyObject_SetItem(m, e, b, g)
	a = m.M
	r = aI
	goto n
z:
	m.Env.PyErr_Clear(m)
	a = m.M
	y = 0
	goto j
l:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		f = h
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = h
	goto a
C:
	aN = m.G1
	m.Env.PyUnicode_InternInPlace(m, i+12)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[100])))
	aP = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = m.Env.PyObject_SetAttr(m, aO, aP, Z)
	a = m.M
	if -1 < aQ {
		goto D
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = aR
	goto l
}
func Fn9945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ay = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[101])))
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
	ak = Fn9946(m, B, b+64, l, b+76, aj+92332)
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
	Fn9830(m, ad+86743, 80, ad+2063)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122704
	av = m.G10
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = m.Env.PyErr_Format(m, aw, g+122245, b+32)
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
	am = Fn9947(m, l3, b+64, b+72, k, d, al+92332, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 122704
	an = m.G10
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = m.Env.PyErr_Format(m, ao, e+122245, b)
	a = m.M
	goto a
}
func Fn9975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn9976(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn9977(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn9978(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn9979(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn10221(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn10222(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn10223(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn10224(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn10235(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn10237(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn10236(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn10238(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn10436(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn10437(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn10438(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn10439(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ax, g, b, ay, az, x, aA, aB, aC, e, N, aD, aE, aF, k, aG int32
	var aH, O, P, y, l, Q, aI, R, n, z, S, T, aJ, f, A, d int32
	var aK, U, aL, B, V, C, W, X, D, E, Y, h, F, Z, aa, aM int32
	var aN, aO, ab, j, ac, ad, o, ae, af, aP, c, ag, aQ, aR, aS, ah int32
	var G, aT, aU, aV, ai, aW, aX, p, aj, ak, q, H, al, aY, am, r int32
	var an, ao, i, ap, aq, ar, as, at, au, I, J, s, av, t, u, v int32
	var K, aZ, aw, w, L int32
	_, _ = aF, aS
	ax = m.G0
	g = ax - 32
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ay {
	case 0:
		goto r
	case 1:
		goto s
	default:
		L = 0
	}
i:
	m.G0 = g + 32
	return L
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10784(m, l0)
	a = m.M
	L = w
	goto i
b:
	Fn10740(m, u)
	a = m.M
	Fn10740(m, t)
	a = m.M
	Fn10740(m, v)
	a = m.M
	K = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aZ == K {
		w = K
		goto a
	}
	aw = m.G1
	Fn10916(m)
	a = m.M
	Fn10771(m, aw+35496, 186, aw+2309)
	a = m.M
	w = K
	goto a
c:
	av = 0
	t = s
	u = av
	v = av
	goto b
e:
	t = I
	u = J
	v = 0
	goto b
j:
	I = 0
	J = au
	goto e
d:
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto k
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		w = ar
		goto a
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	w = at
	goto a
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	i = h
	goto d
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	if o == 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ae {
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = af
	if af != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if c != 0 {
		goto u
	}
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ag + 56383
	aQ = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, ag+61685, g+16)
	a = m.M
	au = j
	goto j
m:
	Z = m.T0[F].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if Z != 0 {
		ab = Y
		j = h
		ac = Z
		ad = F
		goto l
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		i = h
		goto d
	}
	aM = m.G18
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	aO = Fn10795(m, aa, aN)
	a = m.M
	if aO != 0 {
		goto t
	}
	au = h
	goto j
g:
	aK = m.G28
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if A != aK {
		goto v
	}
	if U <= f {
		i = d
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	B = *(*int32)(unsafe.Add(a, uint32(aL+f<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if V < 1073741824 {
		X = V
		D = B
		goto n
	}
	E = B
o:
	ab = f + 1
	j = d
	ac = E
	ad = 0
	goto l
s:
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if l2 == z {
		I = z
		J = n
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if T != 0 {
		Y = S
		h = n
		F = T
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = S
	A = aJ
	d = n
	goto g
r:
	az = m.G5
	if l2 == az {
		goto w
	}
	x = 0
	if l2 == x {
		s = x
		goto c
	}
	aA = m.G1
	aB = m.G10
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	m.Env.PyErr_SetString(m, aC, aA+36199)
	a = m.M
	s = x
	goto c
w:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = N + 115234
		aD = m.G41
		aE = *(*int32)(unsafe.Add(a, uint32(aD)))
		aF = m.Env.PyErr_Format(m, aE, N+8717, g)
		a = m.M
		s = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = m.G28
	if k == aG {
		goto x
	}
	aH = m.G29
	if k != aH {
		goto y
	}
x:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		f = O
		A = k
		d = e
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	f = O
	A = k
	d = e
	goto g
y:
	y = 0
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l == y {
		s = y
		goto c
	}
	Q = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aI)+112))
	if R == Q {
		t = y
		u = l
		v = Q
		goto b
	}
	Y = -1
	h = l
	F = R
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
	E = D
	goto o
v:
	if U <= f {
		i = d
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+f<<2+16)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		E = C
		goto o
	}
	X = W
	D = C
	goto n
u:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT)+87)))
	if aU&16 == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(aV)+72))
	if ai == 0 {
		goto p
	}
	aW = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, G)
	a = m.M
	p = aW
A:
	if p == 0 {
		I = c
		J = j
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto B
	}
	t = 0
	u = j
	v = p
	goto b
p:
	aX = m.Env.PyObject_GetAttr(m, c, G)
	a = m.M
	p = aX
	goto A
B:
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		am = H
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
	aY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	am = aY
C:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ab
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		goto h
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	L = q
	goto i
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn10911(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn10913(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn10912(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn10914(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
func Fn10956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, R, u, S, T, o, v, U, w, c, V, W, X, Y, Z, j int32
	var x, y, aa, z, ab, k, p, A, B, C, D, E, g, F, q, r int32
	var s, ac, ad, G, H, ae, t, I, af, J, d, ag, ah, ai, aj, ak int32
	var l, K, L, al, am, an, ao, ap, N, aq, ar, as, at, au, O, av int32
	var aw, ax, ay, e, az, aA, aB, aC, aD, n, P, Q, b, aE, aF int32
	var aG, aH, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = m.G25
	if f != R {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = m.G25
	if u != S {
		goto h
	}
	aG = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_ne(aG, aH) == 0 {
		return 1
	}
a:
	return 0
i:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(aE-aF == 0)
b:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if e != 0 {
		goto j
	}
	return -1
g:
	aa = m.G24
	if f != aa {
		goto k
	}
	if l0 == l1 {
		b = 1
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = m.G24
	if z != ab {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != p {
		goto m
	}
	g = int32(uint32(k) >> 3)
n:
	if g == 0 {
		b = 1
		goto b
	}
	if g == 1 {
		goto i
	}
	F = g<<2 + 8
	q = l0 + F
	r = l1 + F
	s = g
o:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	G = ac - ad
	if uint32(s) < 2 {
		goto p
	}
	H = -4
	if G == 0 {
		q = q + H
		r = r + H
		s = s + -1
		goto o
	}
p:
	return base.B2i32(G == 0)
h:
	T = m.G24
	if u != T {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	v = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ne(h, base.F64_convert_i32_s(U*(v-o&3))) != 0 {
		goto a
	}
	b = v
	goto b
q:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		goto a
	}
	w = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	if 1 < uint32(w) {
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if w == 0 {
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto s
t:
	V = m.G22
	if c == V {
		goto d
	}
	W = m.G21
	if c == W {
		goto d
	}
	X = m.G5
	if c != X {
		goto u
	}
d:
	Y = m.G22
	j = base.B2i32(c == Y)
v:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		b = j
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		b = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	Z = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = Z
	goto v
k:
	al = m.G26
	if f != al {
		goto w
	}
	if l0 != l1 {
		goto x
	}
	return 1
l:
	ae = m.G25
	if z != ae {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto y
	}
	I = 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_eq(i, base.F64_convert_i32_s(af*(I-t&3))) != 0 {
		b = I
		goto b
	}
	goto a
m:
	A = 3
	B = k & A
	if B != p&A {
		return 0
	}
	C = 0
	D = 3
	E = int32(uint32(k) >> (uint(D) % 32))
	if base.B2i32(E-int32(uint32(p)>>(uint(D)%32)) != C)&base.B2i32(B != 1) != 0 {
		b = C
		goto b
	}
	g = E
	goto n
y:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		goto a
	}
	J = t & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	if 1 < uint32(J) {
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if J == 0 {
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto A
B:
	ag = m.G22
	if d == ag {
		goto e
	}
	ah = m.G21
	if d == ah {
		goto e
	}
	ai = m.G5
	if d != ai {
		goto C
	}
e:
	aj = m.G22
	l = base.B2i32(d == aj)
D:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < K {
		b = l
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = L
	if L != 0 {
		b = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ak = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ak
	goto D
w:
	ap = m.G30
	if f != ap {
		goto E
	}
	if l0 != l1 {
		goto F
	}
	return 1
x:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = m.G26
	if am != an {
		goto c
	}
	ao = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(ao != 0)
E:
	au = m.G31
	if f != au {
		goto c
	}
	if l0 != l1 {
		goto G
	}
	return 1
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = m.G30
	if N == aq {
		ar = Fn10960(m, l0, l1)
		a = m.M
		return ar
	}
	as = m.G31
	if N != as {
		goto c
	}
	at = Fn10961(m, l0, l1)
	a = m.M
	return at
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G31
	if O == av {
		aw = Fn10962(m, l0, l1)
		a = m.M
		return aw
	}
	ax = m.G30
	if O != ax {
		goto c
	}
	ay = Fn10963(m, l0, l1)
	a = m.M
	return ay
j:
	az = m.G22
	if e == az {
		goto f
	}
	aA = m.G21
	if e == aA {
		goto f
	}
	aB = m.G5
	if e != aB {
		goto H
	}
f:
	aC = m.G22
	n = base.B2i32(e == aC)
I:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		b = n
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		b = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto b
H:
	aD = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aD
	goto I
}
func Fn10971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, e, al, t, am, u, v, w, an, x, y, ao int32
	var ap, z, aq, A, B, ar, as, C, at, D, E, au, av, F, G, aw int32
	var H, ax, I, ay, J, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, b int32
	var aJ, aK, K, f, aL, L, g, aM float64
	_, _ = aj, aH
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aK = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aJ, aK))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	ak = m.G24
	if h != ak {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = m.G24
	if e != al {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = am * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aL))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ah = m.G10
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_Format(m, ai, ag+122549, c)
	a = m.M
	b = 0
	goto a
k:
	aI = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aI
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	aw = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if aw != H {
		b = H
		goto a
	}
	ax = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < I {
		goto c
	}
	ay = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J != 0 {
		goto c
	}
	az = m.G32
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 15659
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aB
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aF = m.G10
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = m.Env.PyErr_Format(m, aG, aE+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	as = m.G25
	if e != as {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = at * (1 - C&3)
	if D != 0 {
		goto u
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto v
	}
	b = l1
	goto a
h:
	aq = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(aq)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	ar = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ar
	goto a
m:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ap&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto w
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = an * (1 - w&3)
	if x != 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto y
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
x:
	ao = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ao
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	av = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aM))
	a = m.M
	b = av
	goto a
u:
	g = base.F64_convert_i32_s(D)
	goto g
t:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
}
func Fn11090(m *base.Module) int32 {
	a := m.M
	var D, b, l, E, n, F, o, G, H, I, J, K, L, f, N, p int32
	var O, q, P, Q, R, S, T, U, g, V, r, W, s, X, Y, Z int32
	var aa, ab, ac, h, ad, t, ae, u, af, ag, ah, ai, aj, ak, i, al int32
	var v, am, w, an, ao, ap, aq, ar, as, j, at, x, au, y, av, aw int32
	var ax, ay, az, aA, k, aB, z, aC, A, B, aD, aE, aF, aG, aH, c int32
	var aI, e, C, d int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = F, K, O, T, W, ab, ae, aj, am, ar, au, az, aC, aH
	D = m.G0
	b = D - 112
	m.G0 = b
	l = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[103])))
	F = m.Env.PyObject_GetOptionalAttr(m, E, n, b+108)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if o != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = o
		N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
		p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
		O = m.Env.PyObject_GetOptionalAttr(m, N, p, b+108)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+108))
		if q != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = q
			V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
			r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
			W = m.Env.PyObject_GetOptionalAttr(m, V, r, b+108)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)+108))
			if s != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = s
				ad = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
				t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[109])))
				ae = m.Env.PyObject_GetOptionalAttr(m, ad, t, b+108)
				a = m.M
				u = *(*int32)(unsafe.Add(a, uint32(b)+108))
				if u != 0 {
					i = m.G1
					*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110]))) = u
					al = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
					v = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
					am = m.Env.PyObject_GetOptionalAttr(m, al, v, b+108)
					a = m.M
					w = *(*int32)(unsafe.Add(a, uint32(b)+108))
					if w != 0 {
						j = m.G1
						*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = w
						at = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
						x = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
						au = m.Env.PyObject_GetOptionalAttr(m, at, x, b+108)
						a = m.M
						y = *(*int32)(unsafe.Add(a, uint32(b)+108))
						if y != 0 {
							k = m.G1
							*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[114]))) = y
							aB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
							z = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
							aC = m.Env.PyObject_GetOptionalAttr(m, aB, z, b+108)
							a = m.M
							A = *(*int32)(unsafe.Add(a, uint32(b)+108))
							if A != 0 {
								c = m.G1
								aI = m.G53
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = aI
								e = m.G9
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = e
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = A
								C = c + 1009928
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = C
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = C
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = c + 1010020
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = c + 1009652
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = c + 1009488
								*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = c + 1009448
								d = 0
							} else {
								B = -1
								aD = m.Env.PyErr_Occurred(m)
								a = m.M
								if aD != 0 {
									d = B
								} else {
									*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
									aE = m.G1
									aF = m.G11
									aG = *(*int32)(unsafe.Add(a, uint32(aF)))
									aH = m.Env.PyErr_Format(m, aG, aE+70190, b+96)
									a = m.M
									d = B
								}
							}
						} else {
							av = m.Env.PyErr_Occurred(m)
							a = m.M
							if av != 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
								aw = m.G1
								ax = m.G11
								ay = *(*int32)(unsafe.Add(a, uint32(ax)))
								az = m.Env.PyErr_Format(m, ay, aw+70190, b+80)
								a = m.M
							}
							aA = m.G1
							*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[114]))) = 0
							d = -1
						}
					} else {
						an = m.Env.PyErr_Occurred(m)
						a = m.M
						if an != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
							ao = m.G1
							ap = m.G11
							aq = *(*int32)(unsafe.Add(a, uint32(ap)))
							ar = m.Env.PyErr_Format(m, aq, ao+70190, b+64)
							a = m.M
						}
						as = m.G1
						*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[112]))) = 0
						d = -1
					}
				} else {
					af = m.Env.PyErr_Occurred(m)
					a = m.M
					if af != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
						ag = m.G1
						ah = m.G11
						ai = *(*int32)(unsafe.Add(a, uint32(ah)))
						aj = m.Env.PyErr_Format(m, ai, ag+70190, b+48)
						a = m.M
					}
					ak = m.G1
					*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[110]))) = 0
					d = -1
				}
			} else {
				X = m.Env.PyErr_Occurred(m)
				a = m.M
				if X != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
					Y = m.G1
					Z = m.G11
					aa = *(*int32)(unsafe.Add(a, uint32(Z)))
					ab = m.Env.PyErr_Format(m, aa, Y+70190, b+32)
					a = m.M
				}
				ac = m.G1
				*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[108]))) = 0
				d = -1
			}
		} else {
			P = m.Env.PyErr_Occurred(m)
			a = m.M
			if P != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
				Q = m.G1
				R = m.G11
				S = *(*int32)(unsafe.Add(a, uint32(R)))
				T = m.Env.PyErr_Format(m, S, Q+70190, b+16)
				a = m.M
			}
			U = m.G1
			*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106]))) = 0
			d = -1
		}
	} else {
		G = m.Env.PyErr_Occurred(m)
		a = m.M
		if G != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			H = m.G1
			I = m.G11
			J = *(*int32)(unsafe.Add(a, uint32(I)))
			K = m.Env.PyErr_Format(m, J, H+70190, b)
			a = m.M
		}
		L = m.G1
		*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104]))) = 0
		d = -1
	}
	m.G0 = b + 112
	return d
}
func Fn11269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, W, A, X, Y, o, B, Z, p, C, q, c, aa, ab, ac, ad int32
	var ae, j, D, E, af, F, ag, k, r, G, H, I, J, K, g, L int32
	var s, t, u, ah, ai, v, N, aj, w, O, ak, x, P, y, d, al int32
	var am, an, ao, ap, l, Q, R, aq, ar, as, at, au, S, av, aw, ax int32
	var ay, az, T, aA, aB, aC, aD, e, aE, aF, aG, aH, aI, n, U, V int32
	var b, aJ, aK, z int32
	var aL, aM, h, i float64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = m.G25
	if f != W {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G25
	if A != X {
		goto i
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_eq(aL, aM) != 0 {
		goto b
	}
	return 1
d:
	return base.B2i32(z != 0)
b:
	return 0
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	z = aJ - aK
	goto d
a:
	return b
c:
	e = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if e != 0 {
		goto k
	}
	return -1
h:
	af = m.G24
	if f != af {
		goto l
	}
	if l0 == l1 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = m.G24
	if F != ag {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != r {
		goto n
	}
	g = int32(uint32(k) >> 3)
o:
	if g != 0 {
		goto p
	}
	return 0
i:
	Y = m.G24
	if A != Y {
		goto c
	}
	h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(o) {
		goto q
	}
	B = 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(h, base.F64_convert_i32_s(Z*(B-o&3))) != 0 {
		goto b
	}
	b = B
	goto a
q:
	p = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(h)<<1) {
		b = p
		goto a
	}
	C = o & 3
	if base.F64_ge(h, float64(0)) == 0 {
		goto r
	}
	q = 1
	if uint32(q) < uint32(C) {
		b = q
		goto a
	}
	if base.F64_lt(h, float64(1.073741824e+09)) != 0 {
		b = q
		goto a
	}
s:
	c = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if c != 0 {
		goto t
	}
	return -1
r:
	if C == 0 {
		b = p
		goto a
	}
	if base.F64_gt(h, float64(-1.073741824e+09)) != 0 {
		b = p
		goto a
	}
	goto s
t:
	aa = m.G22
	if c == aa {
		goto e
	}
	ab = m.G21
	if c == ab {
		goto e
	}
	ac = m.G5
	if c != ac {
		goto u
	}
e:
	ad = m.G22
	j = base.B2i32(c == ad)
v:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		b = j
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		b = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return j
u:
	ae = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	j = ae
	goto v
l:
	aq = m.G26
	if f != aq {
		goto w
	}
	if l0 == l1 {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = m.G26
	if ar != as {
		goto c
	}
	at = m.Env.PyUnicode_Equal(m, l0, l1)
	a = m.M
	return base.B2i32(at == 0)
m:
	aj = m.G25
	if F != aj {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(w) {
		goto x
	}
	O = 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if base.F64_ne(i, base.F64_convert_i32_s(ak*(O-w&3))) != 0 {
		b = O
		goto a
	}
	goto b
n:
	G = 3
	H = k & G
	if H != r&G {
		return 1
	}
	I = 1
	J = 3
	K = int32(uint32(k) >> (uint(J) % 32))
	if base.B2i32(K-int32(uint32(r)>>(uint(J)%32)) != 0)&base.B2i32(H != I) != 0 {
		b = I
		goto a
	}
	g = K
	goto o
p:
	if g == 1 {
		goto j
	}
	L = g<<2 + 8
	s = l0 + L
	t = l1 + L
	u = g
y:
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	v = ah - ai
	if uint32(u) < 2 {
		z = v
		goto d
	}
	N = -4
	if v == 0 {
		s = s + N
		t = t + N
		u = u + -1
		goto y
	}
	z = v
	goto d
x:
	x = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(i)<<1) {
		b = x
		goto a
	}
	P = w & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto z
	}
	y = 1
	if uint32(y) < uint32(P) {
		b = y
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) != 0 {
		b = y
		goto a
	}
A:
	d = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	if d != 0 {
		goto B
	}
	return -1
z:
	if P == 0 {
		b = x
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) != 0 {
		b = x
		goto a
	}
	goto A
B:
	al = m.G22
	if d == al {
		goto f
	}
	am = m.G21
	if d == am {
		goto f
	}
	an = m.G5
	if d != an {
		goto C
	}
f:
	ao = m.G22
	l = base.B2i32(d == ao)
D:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		b = l
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return l
C:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	l = ap
	goto D
w:
	au = m.G30
	if f != au {
		goto E
	}
	if l0 == l1 {
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = m.G30
	if S != av {
		goto F
	}
	aw = Fn11280(m, l0, l1)
	a = m.M
	return aw
E:
	az = m.G31
	if f != az {
		goto c
	}
	if l0 == l1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = m.G31
	if T != aA {
		goto G
	}
	aB = Fn11282(m, l0, l1)
	a = m.M
	return aB
F:
	ax = m.G31
	if S != ax {
		goto c
	}
	ay = Fn11281(m, l0, l1)
	a = m.M
	return ay
G:
	aC = m.G30
	if T != aC {
		goto c
	}
	aD = Fn11283(m, l0, l1)
	a = m.M
	return aD
k:
	aE = m.G22
	if e == aE {
		goto g
	}
	aF = m.G21
	if e == aF {
		goto g
	}
	aG = m.G5
	if e != aG {
		goto H
	}
g:
	aH = m.G22
	n = base.B2i32(e == aH)
I:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < U {
		b = n
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = n
	goto a
H:
	aI = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	n = aI
	goto I
}
