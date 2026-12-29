//go:build !arm64 && !amd64

package p111

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p110"
	"math"
	"unsafe"
)

func Fn74(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, q, r, s, e, t, c, u, j, k, l, v, d, n, w, x int32
	var y, z, A, f, g, B, C, o, D, E, F, G, H, b, h, p int32
	_ = A
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != q {
		e = i
		goto c
	}
	r = Fn64(m, l0)
	a = m.M
	if r < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(t+e<<2)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u != 1 {
		p = 0
		goto a
	}
	j = 8
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = e + 1
	k = 4
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	v = m.G0
	d = v - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l+k)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if w&j != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(n+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn4103(m, z, 16944285, d)
	a = m.M
	f = y
f:
	m.G0 = d + 16
	if f != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
a:
	return p
g:
	g = Fn75(m, l0, f)
	a = m.M
	if g != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
e:
	f = l + 16
	goto f
h:
	B = *(*int32)(unsafe.Add(a, uint32(c+12)))
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	o = 20
	D = *(*int32)(unsafe.Add(a, uint32(c+o)))
	E = *(*int32)(unsafe.Add(a, uint32(c+24)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if g != 0 {
		goto i
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, H, 16922581)
	a = m.M
	h = G
b:
	p = h
	goto a
i:
	b = Fn4698(m, F, 36)
	a = m.M
	if b == 0 {
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 26
	*(*int32)(unsafe.Add(a, uint32(b+32))) = E
	*(*int32)(unsafe.Add(a, uint32(b+28))) = D
	*(*int32)(unsafe.Add(a, uint32(b+24))) = C
	*(*int32)(unsafe.Add(a, uint32(b+20))) = B
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	h = b
	goto b
}
func Fn137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, x, y, z, A, B, g, C, D, E, b, h, c, i, j int32
	var k, F, d, l, n, o, p, G, H, q, r, I, e, s, t, u int32
	var v, J int32
	_, _ = G, J
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != 26 {
		goto b
	}
	f = l1 + 4
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = Fn3169(m, x, 16790958)
	a = m.M
	if y == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	A = Fn3169(m, z, 16959899)
	a = m.M
	if A == 0 {
		goto a
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = 8
	C = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	D = *(*int32)(unsafe.Add(a, uint32(B+C<<2+-4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+g)))
	if E == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	c = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	i = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if c <= i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	k = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	l = -5
	if b == l {
		goto d
	}
	n = b + 1
e:
	o = -5
	if j == o {
		goto f
	}
	p = j + 1
g:
	G = Fn89(m, l0, h, c, n, c, p, 16995070, k)
	a = m.M
	m.G0 = d + 16
	return 0
a:
	return 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	r = 0
	I = m.G0
	e = I - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	s = -5
	if b == s {
		goto h
	}
	t = b + 1
i:
	u = -5
	if q == u {
		goto j
	}
	v = q + 1
k:
	J = Fn89(m, l0, h, i, t, H, v, 16995070, r)
	a = m.M
	m.G0 = e + 16
	goto a
d:
	n = l
	goto e
f:
	p = o
	goto g
h:
	t = s
	goto i
j:
	v = u
	goto k
}
func Fn147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, v, f, g, h, i, j, w, x, y, z, k, c, l, A int32
	var n, o, B, p, q, C, d, r, s, t, u, D int32
	_ = D
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e < 2 {
		goto a
	}
	if l2 != 0 {
		goto b
	}
	f = -1
c:
	g = 2
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(b+e<<(uint(g)%32)+h)))
	j = *(*int32)(unsafe.Add(a, uint32(i+24)))
	w = *(*int32)(unsafe.Add(a, uint32(i+20)))
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	k = *(*int32)(unsafe.Add(a, uint32(z+f<<(uint(g)%32))))
	c = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if c == x {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 0 {
		goto e
	}
d:
	n = k + 4
f:
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(o+28)))
	p = *(*int32)(unsafe.Add(a, uint32(o+32)))
	q = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = -5
	if j == r {
		goto g
	}
	s = j + 1
h:
	t = -5
	if p == t {
		goto i
	}
	u = p + 1
j:
	D = Fn89(m, l0, y, w, s, B, u, 16946766, q)
	a = m.M
	m.G0 = d + 16
a:
	return 0
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = v + -1
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = A + l<<2 + -4
	goto f
g:
	s = r
	goto h
i:
	u = t
	goto j
}
func Fn288(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, c, d, i, j, A, k, l, n, o, B, C, p, D, q int32
	var r, E, F, G, f, H, s, I, t, u, v, J, b, K, w, L int32
	var x, N, y, e, z, O int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C != 0 {
		e = 0
		goto a
	}
	p = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn165(m, l0)
	a = m.M
	if q == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if r != E {
		f = r
		goto f
	}
	F = Fn64(m, l0)
	a = m.M
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(H+f<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if I != 11 {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto b
	}
	v = Fn165(m, l0)
	a = m.M
	if v == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4698(m, J, 8)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b+4))) = v
j:
	if b == 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if K == 0 {
		e = b
		goto a
	}
k:
	w = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if x == w {
		y = w
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = N
l:
	if y == 0 {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
m:
	e = 0
a:
	z = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = O + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, B, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(c+788)))
	j = 8192
	if uint32(i+j) < uint32(d) {
		o = 0
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if A != 0 {
		l = 1
		n = i
		goto o
	}
	Fn3722(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	l = base.B2i32(uint32(d) <= uint32(k+j))
	n = k
o:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(d))
n:
	m.G0 = d
	if o == 0 {
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn316(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, d, o, p, P, q, r, s, t, Q, R, u, e, S int32
	var T, U, g, V, v, W, w, x, y, z, X, Y, Z, A, h, B int32
	var aa, C, i, ab, ac, ad, ae, j, af, ag, ah, b, D, ai, E, F int32
	var aj, ak, al, k, am, G, an, H, I, ao, J, ap, K, aq, L, ar int32
	var N, f, O, as int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto g
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto i
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto c
	}
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != S {
		g = e
		goto j
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = U
j:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 7 {
		w = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	w = v
l:
	x = w
m:
	if x == 0 {
		goto d
	}
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto n
	}
	X = Fn4805(m)
	a = m.M
	Y = Fn3721(m, X, 1)
	a = m.M
	if Y == 0 {
		goto o
	}
n:
	Fn95(m, l0)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z != 0 {
		goto a
	}
	A = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Fn352(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		goto a
	}
	C = Fn74(m, l0)
	a = m.M
	if C == 0 {
		goto p
	}
	i = Fn110(m, l0, C, 2)
	a = m.M
	if i == 0 {
		goto q
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab == 0 {
		b = i
		goto b
	}
q:
	ac = Fn4117(m)
	a = m.M
	if ac == 0 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	b = 0
b:
	D = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + -1
	if b == 0 {
		goto d
	}
	E = 8
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != aj {
		k = F
		goto r
	}
	ak = Fn64(m, l0)
	a = m.M
	if ak < 0 {
		goto s
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = al
r:
	am = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(am+k<<2)))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if an != E {
		H = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = k + 1
	H = G
t:
	I = H
u:
	if I == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ao == 0 {
		f = b
		goto e
	}
	J = 0
	ap = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if K == J {
		L = J
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = aq
v:
	if L == 0 {
		f = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	f = 0
e:
	O = l0 + 88
	as = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = as + -1
	return f
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto h
i:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto w
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if P != 0 {
		r = 1
		s = o
		goto x
	}
	Fn3722(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
x:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
w:
	m.G0 = d
	if t == 0 {
		goto h
	}
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		goto c
	}
	N = Fn352(m, l0)
	a = m.M
	if N != 0 {
		f = N
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		goto a
	}
	ae = Fn70(m, l0, 7)
	a = m.M
	if ae == 0 {
		goto f
	}
	j = Fn318(m, l0)
	a = m.M
	if j == 0 {
		goto f
	}
	af = Fn70(m, l0, 8)
	a = m.M
	if af == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		b = j
		goto b
	}
	ah = Fn4117(m)
	a = m.M
	if ah == 0 {
		b = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = 0
	goto u
}
func Fn335(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, f, k, l, J, n, o, p, q, K, r, L, s, t int32
	var u, v, N, O, w, P, x, y, z, A, Q, R, g, S, T, U int32
	var B, C, V, W, h, X, Y, b, D, Z, aa, e, ab, ac, E, ad int32
	var F, ae, G, af, H, c, I, ag int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		c = r
		goto b
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto i
	}
	N = Fn4805(m)
	a = m.M
	O = Fn3721(m, N, 1)
	a = m.M
	if O == 0 {
		goto j
	}
i:
	Fn95(m, l0)
	a = m.M
j:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		b = w
		goto a
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn334(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = Fn344(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	Q = Fn70(m, l0, 17)
	a = m.M
	if Q == 0 {
		goto c
	}
	R = Fn70(m, l0, 12)
	a = m.M
	if R == 0 {
		goto c
	}
	g = Fn119(m, l0, z, A)
	a = m.M
	if g == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S == 0 {
		b = g
		goto a
	}
k:
	T = Fn4117(m)
	a = m.M
	if T == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	if b == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn3603(m, 1, aa)
	a = m.M
	if e == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
m:
	if e == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
n:
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == E {
		G = E
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
o:
	if G == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	c = 0
b:
	I = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, K, 16915269)
	a = m.M
	goto f
h:
	f = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(d+788)))
	l = 8192
	if uint32(k+l) < uint32(f) {
		q = 0
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if J != 0 {
		o = 1
		p = k
		goto r
	}
	Fn3722(m, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = base.B2i32(uint32(f) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(f))
q:
	m.G0 = f
	if q == 0 {
		goto f
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		c = r
		goto b
	}
	H = Fn344(m, l0)
	a = m.M
	if H != 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		b = w
		goto a
	}
	B = Fn334(m, l0)
	a = m.M
	if B == 0 {
		goto d
	}
	C = Fn344(m, l0)
	a = m.M
	if C == 0 {
		goto d
	}
	V = Fn70(m, l0, 17)
	a = m.M
	if V == 0 {
		goto d
	}
	W = Fn68(m, 1, 6, l0, 11)
	a = m.M
	if W == 0 {
		goto d
	}
	h = Fn119(m, l0, B, C)
	a = m.M
	if h == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = h
		goto a
	}
s:
	Y = Fn4117(m)
	a = m.M
	if Y == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto g
}
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, d, f, k, l, J, n, o, p, q, K, r, L, s, t int32
	var u, v, N, O, w, P, x, y, z, A, Q, R, g, S, T, U int32
	var B, C, V, W, h, X, Y, b, D, Z, aa, e, ab, ac, E, ad int32
	var F, ae, G, af, H, c, I, ag int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d != 0 {
		goto h
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		c = r
		goto b
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto i
	}
	N = Fn4805(m)
	a = m.M
	O = Fn3721(m, N, 1)
	a = m.M
	if O == 0 {
		goto j
	}
i:
	Fn95(m, l0)
	a = m.M
j:
	w = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		b = w
		goto a
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = Fn382(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = Fn390(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	Q = Fn70(m, l0, 17)
	a = m.M
	if Q == 0 {
		goto c
	}
	R = Fn70(m, l0, 12)
	a = m.M
	if R == 0 {
		goto c
	}
	g = Fn119(m, l0, z, A)
	a = m.M
	if g == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S == 0 {
		b = g
		goto a
	}
k:
	T = Fn4117(m)
	a = m.M
	if T == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
g:
	b = 0
a:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	if b == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = Fn3603(m, 1, aa)
	a = m.M
	if e == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = b
m:
	if e == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
n:
	E = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if F == E {
		G = E
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = ae
o:
	if G == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	c = 0
b:
	I = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, K, 16915269)
	a = m.M
	goto f
h:
	f = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(d+788)))
	l = 8192
	if uint32(k+l) < uint32(f) {
		q = 0
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if J != 0 {
		o = 1
		p = k
		goto r
	}
	Fn3722(m, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = base.B2i32(uint32(f) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(f))
q:
	m.G0 = f
	if q == 0 {
		goto f
	}
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		c = r
		goto b
	}
	H = Fn390(m, l0)
	a = m.M
	if H != 0 {
		c = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto p
c:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U != 0 {
		b = w
		goto a
	}
	B = Fn382(m, l0)
	a = m.M
	if B == 0 {
		goto d
	}
	C = Fn390(m, l0)
	a = m.M
	if C == 0 {
		goto d
	}
	V = Fn70(m, l0, 17)
	a = m.M
	if V == 0 {
		goto d
	}
	W = Fn68(m, 1, 6, l0, 8)
	a = m.M
	if W == 0 {
		goto d
	}
	h = Fn119(m, l0, B, C)
	a = m.M
	if h == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = h
		goto a
	}
s:
	Y = Fn4117(m)
	a = m.M
	if Y == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto g
}
func Fn393(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, e, q, r, P, s, t, u, v, Q, w, R, x, i int32
	var S, T, U, j, V, y, W, z, A, B, X, c, C, D, Y, f int32
	var Z, aa, E, k, ab, F, ac, ad, d, G, l, n, H, ae, g, af int32
	var ag, ah, I, J, ai, K, aj, L, ak, N, h, O, al int32
	_, _ = ab, ai
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		h = w
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != S {
		j = i
		goto h
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(V+j<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	if W != 4 {
		z = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	z = y
j:
	A = z
k:
	if A == 0 {
		goto e
	}
	B = 0
	X = Fn68(m, B, 6, l0, 5)
	a = m.M
	if X == B {
		goto e
	}
	c = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = 16896055
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z == c {
		goto l
	}
	aa = Fn4117(m)
	a = m.M
	if aa != 0 {
		goto f
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if E != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	k = 0
	ab = Fn89(m, l0, C, k, k, k, -1, D, c)
	a = m.M
f:
	m.G0 = f + 16
	K = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	L = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if L == K {
		N = K
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ak
n:
	if N == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
a:
	O = l0 + 88
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = al + -1
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Q, 16915269)
	a = m.M
	goto d
g:
	e = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = 8192
	if uint32(q+r) < uint32(e) {
		v = 0
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if P != 0 {
		t = 1
		u = q
		goto p
	}
	Fn3722(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b+788)))
	t = base.B2i32(uint32(e) <= uint32(s+r))
	u = s
p:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(e))
o:
	m.G0 = e
	if v == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	h = w
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto k
m:
	F = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if F != 0 {
		d = F
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+(E+-1)<<2)))
	d = ad
q:
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if G != -1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != H {
		goto s
	}
	g = 0
b:
	af = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+20)))
	I = af + 1
	if I != 0 {
		goto t
	}
	J = -1
u:
	ai = Fn89(m, l0, C, ag, g, ah, J, D, c)
	a = m.M
	goto f
r:
	g = G + 1
	goto b
s:
	if H == 0 {
		g = n - 0
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+2708)))
	g = n - ae
	goto b
t:
	J = I
	goto u
}
func Fn466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, ar, d, A, f, B, j, C, D, k, E, F, l, G, H, n int32
	var I, J, o, K, L, as, at, N, O, P, au, av, Q, R, aw, p int32
	var ax, q, ay, S, r, az, x, e, T, U, V, W, y, X, Y, Z int32
	var z, aa, ab, aA, g, h, i, aB, aC, ac, s, ad, ae, t, af, ag int32
	var u, ah, ai, v, aj, ak, w, al, am, aD, aE, an, ao, ap, aq int32
	var c int64
	_, _, _ = ar, av, aB
	b = Fn2363(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto q
	}
	ar = Fn4137(m)
	a = m.M
r:
	if b == 0 {
		aq = 0
		goto m
	}
	f = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto s
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if B == 0 {
		goto t
	}
	Fn2365(m, B)
	a = m.M
t:
	j = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if j == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if l == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if o == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	as = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if as != 0 {
		goto u
	}
	at = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if at == 0 {
		goto n
	}
u:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto n
	}
	Fn2365(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if O == 0 {
		goto v
	}
	Fn2365(m, O)
	a = m.M
v:
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P == 0 {
		goto w
	}
	Fn2365(m, P)
	a = m.M
w:
	Fn2365(m, b)
	a = m.M
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn1132(m, au)
	a = m.M
	return 0
m:
	return aq
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = d
	*(*int32)(unsafe.Add(a, uint32(b+480))) = d
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(b+460))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+456))) = l2
	Q = 36
	*(*int32)(unsafe.Add(a, uint32(b+Q))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	if l2|l3 != 0 {
		goto x
	}
	R = 37
y:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = R
	if l1 == 0 {
		goto o
	}
	if l1&3 == 0 {
		e = l1
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aw != 0 {
		goto z
	}
	h = l1 - l1
A:
	i = Fn2362(m, h+1)
	a = m.M
	if i != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aB = Fn4137(m)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = i
	if i != 0 {
		goto D
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ac == 0 {
		goto E
	}
	Fn2365(m, ac)
	a = m.M
E:
	s = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if s == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ad {
		goto h
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ae
	if ae != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if t == 0 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto i
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if u == 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ah {
		goto j
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ai
	if ai != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if v == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ak
	if ak != 0 {
		goto k
	}
	Fn2144(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if w == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = am
	if am != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	aD = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aD != 0 {
		goto F
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aE == 0 {
		goto p
	}
F:
	an = *(*int32)(unsafe.Add(a, uint32(b)))
	if an == 0 {
		goto p
	}
	Fn2365(m, an)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if ao == 0 {
		goto G
	}
	Fn2365(m, ao)
	a = m.M
G:
	ap = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ap == 0 {
		goto H
	}
	Fn2365(m, ap)
	a = m.M
H:
	Fn2365(m, b)
	a = m.M
	return 0
x:
	R = Q
	goto y
o:
	aq = b
	goto m
b:
	h = g - l1
	goto A
a:
	T = e + -5
	U = e + -4
I:
	V = 4
	W = T + V
	y = U + V
	X = *(*int32)(unsafe.Add(a, uint32(y)))
	Y = -2139062144
	if (16843008-X|X)&Y == Y {
		T = W
		U = y
		goto I
	}
	Z = W
	z = y
J:
	aa = 1
	ab = Z + aa
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aA != 0 {
		Z = ab
		z = z + aa
		goto J
	}
	g = ab
	goto b
z:
	p = l1 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ax == 0 {
		g = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		g = q
		goto b
	}
	S = 3
	r = l1 + S
	if r&S == 0 {
		e = r
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		g = r
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
	goto a
B:
	if h == 0 {
		goto K
	}
	base.MemoryCopy(m, i, l1, h)
K:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(i+h))) = uint8(aC)
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	goto o
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, aq, d, A, f, B, j, C, D, k, E, F, l, G, H, n int32
	var I, J, o, K, L, ar, as, N, O, P, at, au, Q, av, p, aw int32
	var q, ax, R, r, ay, x, e, S, T, U, V, y, W, X, Y, z int32
	var Z, aa, az, g, h, i, aA, aB, ab, s, ac, ad, t, ae, af, u int32
	var ag, ah, v, ai, aj, w, ak, al, aC, aD, am, an, ao, ap int32
	var c int64
	_, _, _ = aq, au, aA
	b = Fn2363(m, 1, 12376)
	a = m.M
	if b != 0 {
		goto p
	}
	aq = Fn4137(m)
	a = m.M
q:
	if b == 0 {
		return 0
	}
	f = Fn2362(m, 1024)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto r
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if B == 0 {
		goto s
	}
	Fn2365(m, B)
	a = m.M
s:
	j = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if j == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if k == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if l == 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, l)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if n == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	o = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if o == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, o)
	a = m.M
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if ar != 0 {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if as == 0 {
		goto m
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto m
	}
	Fn2365(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if O == 0 {
		goto u
	}
	Fn2365(m, O)
	a = m.M
u:
	P = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if P == 0 {
		goto v
	}
	Fn2365(m, P)
	a = m.M
v:
	Fn2365(m, b)
	a = m.M
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	au = Fn1132(m, at)
	a = m.M
	return 0
p:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+2736))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 10
	*(*int64)(unsafe.Add(a, uint32(b+452))) = c
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b+448))) = A
	*(*int32)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = 8
	*(*int64)(unsafe.Add(a, uint32(b+460))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2292))) = d
	*(*int32)(unsafe.Add(a, uint32(b+480))) = d
	*(*int64)(unsafe.Add(a, uint32(b+472))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2284))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2740))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2700))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2692))) = c
	*(*int32)(unsafe.Add(a, uint32(b+2732))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2724))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2716))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = d
	*(*int32)(unsafe.Add(a, uint32(b+2752))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = d
	*(*int64)(unsafe.Add(a, uint32(b+2812))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2804))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2796))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2788))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2780))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2772))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2764))) = c
	*(*int64)(unsafe.Add(a, uint32(b+2756))) = c
	goto q
r:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = Q
	*(*int32)(unsafe.Add(a, uint32(b+24))) = f + 1024
	*(*int32)(unsafe.Add(a, uint32(b+4))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	if l1 == Q {
		goto n
	}
	if l1&3 == 0 {
		e = l1
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if av != 0 {
		goto w
	}
	h = l1 - l1
x:
	i = Fn2362(m, h+1)
	a = m.M
	if i != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 15
	aA = Fn4137(m)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b+2700))) = i
	if i != 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b+2700)))
	if ab == 0 {
		goto A
	}
	Fn2365(m, ab)
	a = m.M
A:
	s = *(*int32)(unsafe.Add(a, uint32(b+2716)))
	if s == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto h
	}
	Fn2144(m, s)
	a = m.M
h:
	t = *(*int32)(unsafe.Add(a, uint32(b+2720)))
	if t == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto i
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto i
	}
	Fn2144(m, t)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if u == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		goto j
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ah
	if ah != 0 {
		goto j
	}
	Fn2144(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b+2284)))
	if v == 0 {
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto k
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto k
	}
	Fn2144(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b+2288)))
	if w == 0 {
		goto l
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto l
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto l
	}
	Fn2144(m, w)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(b+2724)))
	if aC != 0 {
		goto B
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aD == 0 {
		goto o
	}
B:
	am = *(*int32)(unsafe.Add(a, uint32(b)))
	if am == 0 {
		goto o
	}
	Fn2365(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b+2736)))
	if an == 0 {
		goto C
	}
	Fn2365(m, an)
	a = m.M
C:
	ao = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ao == 0 {
		goto D
	}
	Fn2365(m, ao)
	a = m.M
D:
	Fn2365(m, b)
	a = m.M
	return 0
n:
	*(*int32)(unsafe.Add(a, uint32(b+2748))) = 42
	*(*int32)(unsafe.Add(a, uint32(b+2692))) = 2
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < ap {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = ap + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b+2724))) = l0
	return b
b:
	h = g - l1
	goto x
a:
	S = e + -5
	T = e + -4
F:
	U = 4
	V = S + U
	y = T + U
	W = *(*int32)(unsafe.Add(a, uint32(y)))
	X = -2139062144
	if (16843008-W|W)&X == X {
		S = V
		T = y
		goto F
	}
	Y = V
	z = y
G:
	Z = 1
	aa = Y + Z
	az = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if az != 0 {
		Y = aa
		z = z + Z
		goto G
	}
	g = aa
	goto b
w:
	p = l1 + 1
	if p&3 == 0 {
		e = p
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aw == 0 {
		g = p
		goto b
	}
	q = l1 + 2
	if q&3 == 0 {
		e = q
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ax == 0 {
		g = q
		goto b
	}
	R = 3
	r = l1 + R
	if r&R == 0 {
		e = r
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if ay == 0 {
		g = r
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		g = x
		goto b
	}
	e = x
	goto a
y:
	if h == 0 {
		goto H
	}
	base.MemoryCopy(m, i, l1, h)
H:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(i+h))) = uint8(aB)
	goto z
}
func Fn640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, b, q, r, s, t, c, f, u, g, h, i, d, j, k int32
	var l, e, n, v int32
	if !(-1 < l1) {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, p, 16907705)
		a = m.M
		return o
	}
	b = Fn2147(m, 20152128)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 0
	if -1 < l1 {
		goto c
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, r, 16907759)
	a = m.M
	d = q
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = d
	if d != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto e
	}
	return 0
c:
	if l1 == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(l1) < 2147483631) {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, t, 16928966)
		a = m.M
		d = s
		goto a
	}
	c = Fn2372(m, l1+17)
	a = m.M
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	f = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < f {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = f + 1
g:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(c+l1+16))) = uint8(u)
	h = c
h:
	i = h
i:
	d = i
	goto a
f:
	g = Fn4137(m)
	a = m.M
	if g != 0 {
		h = g
		goto h
	}
	i = 0
	goto i
d:
	l = 16
	e = d + l
	*(*int32)(unsafe.Add(a, uint32(b+20))) = e
	*(*int32)(unsafe.Add(a, uint32(b+l))) = e
	n = 8
	v = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = v
	*(*int32)(unsafe.Add(a, uint32(b+n))) = l1
	if l0 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	base.MemoryCopy(m, e, l0, l1)
b:
	return b
e:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2144(m, b)
	a = m.M
	return 0
}
func Fn650(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, e, f, n, o, p, g, q, H, r, h, i, I, J, s int32
	var c, K, L, N, t, u, j, v, w, O, P, x, y, b, z, Q int32
	var A, B, C, D, E, k, F, R, G, S int32
	_, _ = I, N
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20152128 {
		goto d
	}
	l = 20152128
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto e
	}
	f = d
f:
	if f != l {
		goto g
	}
	i = 1
b:
	if i == 0 {
		I = 0
		J = m.G0
		s = 16
		c = J - s
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16960549
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3185
		K = *(*int32)(unsafe.Add(a, _consts[4]))
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		N = Fn4108(m, K, L, 16879944, c)
		a = m.M
		m.G0 = c + s
		return 0
	}
d:
	t = 20152416
	u = 0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	if j&4 == u {
		y = v
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	O = *(*int32)(unsafe.Add(a, uint32(w+16)))
	P = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = O + P
	y = v + x<<2 + (x+3)&-4 + 4
h:
	b = Fn4221(m, y, (int32(uint32(j)>>14)&1+base.B2i32(j&24 != u))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = z + 1
i:
	Fn2197(m, b)
	a = m.M
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if Q&4 == 0 {
		goto c
	}
	Fn1893(m, b, t)
	a = m.M
c:
	if b != 0 {
		goto j
	}
	return 0
a:
	i = h
	goto b
e:
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if p < 1 {
		h = o
		goto a
	}
	g = e + 16
	q = p
k:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if H == l {
		goto l
	}
	r = q + -1
	if r == 0 {
		h = o
		goto a
	}
	g = g + 4
	q = r
	goto k
m:
	h = 0
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if n != 0 {
		f = n
		goto f
	}
	goto m
l:
	i = 1
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A + 1
n:
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = k
	F = b + -4
	R = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | R&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
	G = B + 3824
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = k
	return b
}
func Fn742(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, f, A, g, B, n, h, C, i, c, o, p, q, r, j, s int32
	var t, u, k, v, w, D, e, d, E, F, G, b, H, I, x, y int32
	var l int32
	if l0&3 == 0 {
		c = l0
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto d
	}
	d = l0 - l0
e:
	if !(uint32(d) < 2147483631) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, F, 16900434)
		a = m.M
		return E
	}
	switch d {
	case 0:
		l = 20268832
		goto c
	case 1:
		goto f
	default:
	}
	b = Fn2372(m, d+17)
	a = m.M
	if b != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn1132(m, H)
	a = m.M
	return I
b:
	d = e - l0
	goto e
a:
	o = c + -5
	p = c + -4
h:
	q = 4
	r = o + q
	j = p + q
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	t = -2139062144
	if (16843008-s|s)&t == t {
		o = r
		p = j
		goto h
	}
	u = r
	k = j
i:
	v = 1
	w = u + v
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if D != 0 {
		u = w
		k = k + v
		goto i
	}
	e = w
	goto b
d:
	f = l0 + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		e = f
		goto b
	}
	g = l0 + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		e = g
		goto b
	}
	n = 3
	h = l0 + n
	if h&n == 0 {
		c = h
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if C == 0 {
		e = h
		goto b
	}
	i = l0 + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
	goto a
c:
	return l
f:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	return G*24 + 20268852
g:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = x + 1
j:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	y = d + 1
	if y == 0 {
		l = b
		goto c
	}
	base.MemoryCopy(m, b+16, l0, y)
	l = b
	goto c
}
func Fn860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, l, O, P, q, Q, r, R, b, s, S, d, t, T, U, V int32
	var W, X, Y, n, u, v, w, x, i, y, z, A, B, Z, aa, ab int32
	var ac, C, D, ad, c, ae, j, af, ag, ah, ai, aj, E, ak, F, al int32
	var am, G, an, g, H, ao, e, k, ap, o, I, aq, ar, as, J, K int32
	var p, L, at, au, f, N int32
	_, _, _, _, _, _, _, _ = Y, ac, aj, an, aq, ar, at, au
	h = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l+85))))
	if O&8 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+28)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+P)))
	if q != 0 {
		Q = Fn858(m, l0, q, l1, l2, l3)
		a = m.M
		m.G0 = h
		return Q
	}
i:
	r = *(*int32)(unsafe.Add(a, uint32(l+64)))
	if r != 0 {
		goto j
	}
	R = m.G0
	b = R - 32
	m.G0 = b
	s = l1 + 4
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	if S != 20198044 {
		goto b
	}
	d = Fn2097(m, l1)
	a = m.M
	if d != 0 {
		goto k
	}
	Fn4109(m, l0)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = Fn4108(m, l0, ab, 16927641, b)
	a = m.M
c:
	m.G0 = b + 32
	m.G0 = h
	return 0
j:
	C = *(*int32)(unsafe.Add(a, uint32(l0+788)))
	if uint32(C) <= uint32(h) {
		goto e
	}
	if uint32(h) < uint32(C+-16384) {
		goto e
	}
	D = 16799795
	ad = m.G0
	c = ad - 112
	m.G0 = c
	ae = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(c) < uint32(ae) {
		goto l
	}
	j = l0 + 44
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af != 0 {
		F = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = D
	ah = base.I32_div_s(ag-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ah
	ai = *(*int32)(unsafe.Add(a, _consts[17]))
	aj = Fn4108(m, l0, ai, 16857192, c+16)
	a = m.M
	E = -1
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + E
	F = E
m:
	m.G0 = c + 112
	if F != 0 {
		N = 0
		goto n
	}
e:
	g = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l3)
	a = m.M
	H = 0
	ao = m.G0
	e = ao - 64
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if g != 0 {
		goto o
	}
	if k == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if ap != 0 {
		f = 0
		goto a
	}
p:
	o = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	aq = Fn4108(m, l0, I, 16878702, e+16)
	a = m.M
	f = o
a:
	m.G0 = e + 64
	N = f
n:
	m.G0 = h
	return N
k:
	t = Fn2158(m, l1, d, b+28)
	a = m.M
	if -1 < t {
		goto r
	}
	Fn4109(m, l0)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
r:
	if t == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	U = Fn2184(m, T)
	a = m.M
	if U == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	X = *(*int32)(unsafe.Add(a, _consts[0]))
	Y = Fn4108(m, l0, X, 16996700, b+16)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = v
	if v != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0+784)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	am = base.I32_div_s(al-c, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	G = c + 32
	an = Fn12657(m, G, 80, 16857148, c)
	a = m.M
	Fn4734(m, 16893317, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if k == 0 {
		f = g
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if as == 0 {
		f = g
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < J {
		goto h
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	if K != 0 {
		goto h
	}
	Fn2144(m, g)
	a = m.M
h:
	p = 0
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == p {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = l1
	at = Fn4133(m, l0, L, 16797469, e+48)
	a = m.M
	f = p
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	ar = Fn4108(m, l0, I, 16878656, e)
	a = m.M
	f = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = H
	au = Fn4133(m, l0, L, 16797426, e+32)
	a = m.M
	f = p
	goto a
}
func Fn881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, b, n, c, d, e, f, g, o, h, p int32
	if l0 == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20155396 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, k, 16800355)
	a = m.M
	return -1
b:
	if l1 == 0 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, l, 16897259)
	a = m.M
	return -1
d:
	b = l0 + -8
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	d = *(*int32)(unsafe.Add(a, uint32(c+3836)))
	e = d + 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	g = l0 + -4
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f | o&3
	h = c + 3824
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
e:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = l1
	return 0
}
func Fn976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, i, d, e, j, k, l, f, n, u, o, g, h, b, p, q int32
	var r, v, s, w, t int32
	var x, y int64
	var z, A, B float64
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20158236 {
		goto d
	}
	i = 20158236
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto e
	}
	e = c
f:
	if e != i {
		goto g
	}
	h = 1
b:
	if h == 0 {
		goto h
	}
d:
	x = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
h:
	b = Fn974(m, l1)
	a = m.M
	if b == 0 {
		goto i
	}
	z = *(*float64)(unsafe.Add(a, uint32(b+16)))
	A = *(*float64)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*float64)(unsafe.Add(a, uint32(l0))) = A
	return
a:
	h = g
	goto b
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
j:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if u == i {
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
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto l
k:
	h = 1
	goto b
i:
	r = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if s == r {
		t = r
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = w
m:
	if t != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = -4616189618054758400
		return
	}
	B = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	return
}
func Fn1007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, d, c, e, f, k, l, n, g, o, v, p, h, i, q int32
	var w, j, x, y, r, z, s, A, B, C, D, E, F, t int32
	_ = D
	u = m.G0
	b = u - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	q = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j == q {
		r = q
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	y = *(*int32)(unsafe.Add(a, uint32(x+84)))
	r = y << 3 >> 31 & j
g:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = 12
	A = *(*int32)(unsafe.Add(a, uint32(z+s)))
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+s)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	D = Fn4103(m, w, 16801503, b)
	a = m.M
	t = -1
h:
	m.G0 = b + 16
	return t
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = Fn4957(m, l1, E, l2)
	a = m.M
	t = F
	goto h
a:
	i = h
	goto c
d:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if n < 1 {
		h = l
		goto a
	}
	g = e + 16
	o = n
i:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v == c {
		goto j
	}
	p = o + -1
	if p == 0 {
		h = l
		goto a
	}
	g = g + 4
	o = p
	goto i
k:
	h = base.B2i32(c == 20217688)
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if k != 0 {
		f = k
		goto e
	}
	goto k
j:
	i = 1
	goto c
}
func Fn1024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, x, h, c, b, y, i, j, k, l, f, n, z, o, A int32
	var p, q, B, C, d, r, D, E, F, s, g, t, u, e int32
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if v&8 != 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[10]))
		Fn4116(m, x, 16972142)
		a = m.M
		return w
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = 0
	b = Fn2624(m, 20159212, c)
	a = m.M
	if b == c {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if y&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | z&3
	o = i + 3824
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
b:
	if b == 0 {
		e = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = Fn12685(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, C, 16900328)
	a = m.M
	g = B
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	if g != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3050(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[16]))
	F = Fn3053(m, E, r, D)
	a = m.M
	s = F
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, g, c, h, d, i, k, l, n, o, p, q, r, s int32
	var t, u, v, w, e int32
	_ = u
	j = m.G0
	b = j - 16
	m.G0 = b
	f = 12
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = 20
	d = *(*int32)(unsafe.Add(a, uint32(c+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+f)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+h))))
	if k&1 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+24)))
	n = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l, l2)
	a = m.M
	e = n
a:
	m.G0 = b + 16
	return e
c:
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if q == 0 {
		goto b
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn4103(m, t, 16806965, b)
	a = m.M
	e = s
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(c+24)))
	w = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, g, l1, v)
	a = m.M
	e = w
	goto a
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, e, x, f, y, z, A, g, B, C, h, D, i, E, j int32
	var F, G, k, H, l, I, J, K, n, o, L, N, c, O, P, p int32
	var b, q, r, s, t, u, v int32
	if l1 != 0 {
		goto c
	}
	d = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if e == d {
		f = d
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = x
d:
	if f == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[20]))
		A = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4107(m, A, z, y)
		a = m.M
	}
	g = 0
	B = *(*int32)(unsafe.Add(a, _consts[20]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if h == g {
		i = g
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = D
e:
	E = Fn4118(m, i, B)
	a = m.M
	if E != 0 {
		goto f
	}
	j = 0
	F = *(*int32)(unsafe.Add(a, _consts[21]))
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if k == j {
		l = j
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = H
g:
	I = Fn4118(m, l, F)
	a = m.M
	if I == 0 {
		goto a
	}
f:
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(J)
a:
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+34))) = uint8(u)
	v = u
h:
	return v
c:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K != 20181508 {
		v = l1
		goto h
	}
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o != 0 {
		goto i
	}
	L = Fn849(m, n)
	a = m.M
	c = L
j:
	if c == 0 {
		goto b
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	p = P + 88
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c
	if b == O {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, l1)
	a = m.M
	goto a
i:
	N = Fn862(m, n, o)
	a = m.M
	c = N
	goto j
}
func Fn1323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, u, v, w, x, j, b, f, y, z, A, d, g, B, C, D int32
	var e, E, F, h, k, G, l, i, H, n, I, J, o, p, c, q int32
	var r, s int32
	_, _, _ = v, x, G
	if l3 != 0 {
		t = 0
		*(*int32)(unsafe.Add(a, _consts[22])) = 60
		return t
	}
	u = Fn12643(m, l2)
	a = m.M
	if u == 0 {
		goto d
	}
	v = Fn12614(m, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	if w == 20541328 {
		goto e
	}
	x = Fn12480(m, 20541328)
	a = m.M
e:
	Fn12642(m, l2, 20541328)
	a = m.M
d:
	if l1+-1 < 1 {
		c = l0
		goto a
	}
	j = l1
	b = l0
f:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f == y {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = f + 1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	d = z
h:
	switch d + 1 {
	case 0:
		c = b
		goto a
	default:
	case 14:
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(d)
	if d == 10 {
		goto j
	}
	o = b + 1
	p = j + -1
	if p < 2 {
		c = o
		goto a
	}
	j = p
	b = o
	goto f
a:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	if q != 1 {
		goto k
	}
	Fn12641(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = 0
	Fn12615(m, l2)
	a = m.M
l:
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	if c == l0 {
		s = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = c - l0
	s = l0
m:
	return s
j:
	c = b + 1
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g == B {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = g + 1
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	e = C
o:
	if e == 10 {
		goto c
	}
	if e == -1 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)+68))
	if 0 <= E {
		goto p
	}
	h = 1
q:
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if k != 0 {
		i = k
		goto r
	}
	G = Fn12622(m, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if l == 0 {
		goto s
	}
	i = l
r:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	if uint32(H+-8) < uint32(i) {
		goto t
	}
s:
	if h != 0 {
		goto b
	}
	Fn12615(m, l2)
	a = m.M
c:
	J = 10
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(J)
	c = b + 1
	goto a
g:
	A = Fn12623(m, l2)
	a = m.M
	d = A
	goto h
n:
	D = Fn12623(m, l2)
	a = m.M
	e = D
	goto o
b:
	goto c
p:
	F = Fn12614(m, l2)
	a = m.M
	h = base.B2i32(F == 0)
	goto q
t:
	n = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = n
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(e)
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = I & -17
	if h != 0 {
		goto u
	}
	Fn12615(m, l2)
	a = m.M
u:
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = q + -1
	goto l
}
func Fn1366(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20182860 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = l + -1
	b = e
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1132(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20182860
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g + 1
	b = d
	goto b
}
func Fn1373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20182860 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = l + -1
	b = e
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1132(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20182860
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g + 1
	b = d
	goto b
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20182860 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = l + -1
	b = e
b:
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = p
	h = b
	goto a
d:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[4]))
		o = Fn1132(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20182860
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = g + 1
	b = d
	goto b
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n+38))))
	if o != 2 {
		b = 0
		goto a
	}
	p = Fn4186(m, n, l1, l2)
	a = m.M
	b = p
a:
	return b
}
func Fn1524(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[16]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2375(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn1527(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[16]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2375(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn1609(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, y, h, i, j, k, z, A, l, B, C, b, n, o int32
	var c, p, D, E, q, r, e, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	f = 0
	g = -4
	d = l0 + g
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	l = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if 9 < uint32(p) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = *(*int32)(unsafe.Add(a, uint32(E+84)))
		r = l0 + -8
		e = *(*int32)(unsafe.Add(a, uint32(r)))
		if e == 0 {
		} else {
			s = -4
			F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
			t = F & s
			*(*int32)(unsafe.Add(a, uint32(t))) = e
			G = 0
			*(*int32)(unsafe.Add(a, uint32(r))) = G
			u = e + 4
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
			I = *(*int32)(unsafe.Add(a, _consts[16]))
			v = I + 3824
			J = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
		}
		K = *(*int32)(unsafe.Add(a, _consts[16]))
		w = K + 3752
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		if x < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
		}
		Fn2375(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
		a = m.M
		return
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = l0
	return
}
func Fn1634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, o, f, d, c, p, b, g, h, i, j, k, q, l, n, r int32
	var s, t int32
	e = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < 1 {
		goto a
	}
	f = 0
	d = f
	c = f
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(p+d)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	h = Fn2162(m, b, l1, 2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	if h < 1 {
		goto e
	}
	k = 0
	q = Fn1574(m, l0, c, c+1, k)
	a = m.M
	if q != 0 {
		goto f
	}
	l = 20198636
g:
	return l
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, t, 16788236)
	a = m.M
	return s
e:
	if h == 0 {
		goto h
	}
	return 0
f:
	l = k
	goto g
h:
	n = c + 1
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if n < r {
		d = d + 4
		c = n
		goto c
	}
	goto a
	goto a
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, f, p, c, a, g, j, h, k, l, q, n, d, e, r, i int32
	o = m.G0
	f = o - 16
	m.G0 = f
	if l3 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3+8)))
	c = p + l2
b:
	a = 0
	g = Fn4244(m, l1, l2, a, l3, 20188484, a, a, a, a, f+8)
	b = m.M
	if g == a {
		i = a
		goto c
	}
	j = 0
	if c != 0 {
		goto e
	}
	d = 20198636
	e = j
a:
	r = Fn1586(m, l0, d, e)
	b = m.M
	i = r
c:
	m.G0 = f + 16
	return i
d:
	if l1 == 0 {
		c = l2
		goto b
	}
	if l2 != 0 {
		c = l2
		goto b
	}
	d = 20198636
	e = 0
	goto a
e:
	h = *(*int32)(unsafe.Add(b, uint32(g)))
	if h != 0 {
		goto f
	}
	k = 20198636
g:
	l = 0
	q = *(*int32)(unsafe.Add(b, uint32(g+4)))
	n = Fn2163(m, q)
	b = m.M
	if n < l {
		i = l
		goto c
	}
	d = k
	e = n
	goto a
f:
	if c == 1 {
		d = h
		e = j
		goto a
	}
	k = h
	goto g
}
func Fn1718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var p, e, a, q, d, f, g, b, j, h, i, r, k, l, s, n int32
	var t, o int32
	p = m.G0
	e = p - 16
	m.G0 = e
	a = *(*int32)(unsafe.Add(c, uint32(l1+8)))
	if l2 == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(c, uint32(l2+8)))
	f = l1 + 16
	g = q + a
a:
	b = 0
	j = Fn4244(m, f, a, l2, b, 20189684, b, 2, b, b, e+8)
	c = m.M
	if j == b {
		o = b
		goto c
	}
	h = j
	i = g
d:
	if 1 <= a {
		goto e
	}
	k = 0
	l = i
f:
	if l == 0 {
		n = 0
		goto g
	}
	s = *(*int32)(unsafe.Add(c, uint32(h+4)))
	n = s
g:
	t = Fn1719(m, l0, k, n)
	c = m.M
	o = t
c:
	m.G0 = e + 16
	return o
b:
	d = l1 + 16
	if d == 0 {
		f = d
		g = a
		goto a
	}
	if uint32(a) < 3 {
		h = d
		i = a
		goto d
	}
	f = d
	g = a
	goto a
e:
	r = *(*int32)(unsafe.Add(c, uint32(h)))
	k = r
	l = i + -1
	goto f
}
func Fn1756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, e, q, r, s, t, f, g, h, i, j, k, l, u, v int32
	var n, w, x, d, y, z, o, b int32
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 20199428
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 == 0 {
		b = e
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 == 0 {
		b = e
		goto a
	}
	f = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g&-8 != f {
		goto b
	}
	h = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if i&-8 != h {
		goto b
	}
	j = 12
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if (i^g)&3 != 0 {
		goto c
	}
	u = base.I32_div_s(l, k)
	v = Fn1648(m, u)
	a = m.M
	b = v
a:
	m.G0 = c + 16
	return b
b:
	d = 0
	y = Fn1742(m, l0, l1, c+12, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if y < d {
		goto d
	}
	o = z
e:
	b = o
	goto a
c:
	n = -1
	w = base.I32_div_s(l+n, k)
	x = Fn1648(m, w^n)
	a = m.M
	b = x
	goto a
d:
	o = d
	goto e
}
func Fn1763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, t, c, u, I, J, K, L, k, v, l, w, N, x, O int32
	var f, g, P, Q, d, R, y, h, n, z, A, o, i, p, e int32
	var B, q, C, D, E, b, F, G, r, H int64
	_ = R
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = int32(uint32(s) >> 3)
	if j == 0 {
		return base.I32_wrap_i64(int64(0))<<4 + 20252432
	}
	t = j & 3
	if 32 <= uint32(s) {
		goto b
	}
	v = 0
	C = 0
c:
	l = v<<2 + l0 + 12
	w = t
	D = C
d:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	E = D + base.I64_extend_i32_u(base.I32_popcnt(N))
	x = w + -1
	if x != 0 {
		l = l + 4
		w = x
		D = E
		goto d
	}
	b = E
e:
	if 1029 < uint64(b+5) {
		goto f
	}
	e = base.I32_wrap_i64(b)<<4 + 20252432
a:
	return e
b:
	c = l0 + 24
	u = 0
	B = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	J = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	K = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	q = B + base.I64_extend_i32_u(base.I32_popcnt(I)) + base.I64_extend_i32_u(base.I32_popcnt(J)) + base.I64_extend_i32_u(base.I32_popcnt(K)) + base.I64_extend_i32_u(base.I32_popcnt(L))
	k = u + 4
	if j&536870908 != k {
		c = c + 16
		u = k
		B = q
		goto g
	}
	if t == 0 {
		b = q
		goto e
	}
	v = k
	C = q
	goto c
f:
	if 2147483646 < uint64(b+1073741823) {
		goto h
	}
	O = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	if g == O {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = Q + -1
	Fn2197(m, g)
	a = m.M
	h = g
j:
	n = base.I32_wrap_i64(b)
	z = n >> 31
	*(*int32)(unsafe.Add(a, uint32(h+12))) = n ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(h+A))) = int32(uint32(n)>>30)&2 | A
	e = h
	goto a
h:
	F = b >> 63
	G = b ^ F - F
	if uint64(G) < 1152921504606846976 {
		goto k
	}
	o = 3
l:
	i = Fn1646(m, o)
	a = m.M
	if i != 0 {
		goto m
	}
	e = 0
	goto a
i:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		R = Fn4137(m)
		a = m.M
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	y = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < y {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = y + 1
n:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	h = d
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(i+8))) = o<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	p = i + 12
	r = G
o:
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_wrap_i64(r) & 1073741823
	H = int64(uint64(r) >> 30)
	if H != 0 {
		p = p + 4
		r = H
		goto o
	}
	e = i
	goto a
k:
	o = 2
	goto l
}
func Fn1766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, q, f, O, r, s, t, u, b, P, Q, R, S, h, i, T int32
	var U, v, g, V, w, n, e, x, y, c, z, W, j, k, X, Y int32
	var A, B, C, o, D, E, d, Z, aa, ab, ac, F, G, H, I, p int32
	var J, ad, K, ae, l, L int32
	_, _ = R, V
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 20189268 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		c = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = q + 1
	c = l0
b:
	z = 20252448
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if k == W {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = Y + -1
	Fn2197(m, k)
	a = m.M
	d = k
i:
	*(*int32)(unsafe.Add(a, uint32(d+20))) = z
	*(*int32)(unsafe.Add(a, uint32(d+16))) = c
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+85))))
	if aa&64 != 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, _consts[34]))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+85))))
	if ac&64 == 0 {
		l = d
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = *(*int32)(unsafe.Add(a, uint32(F+3836)))
	H = G + 4
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(I))) = p
	J = d + -4
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = I | ad&3
	K = F + 3824
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	L = d
k:
	return L
g:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(f) {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = f & 3
	s = O * (1 - r)
	if uint32(s+-1025) < 4294966266 {
		u = r
		goto c
	}
	t = s<<4 + 20252432
	if t != 0 {
		c = t
		goto b
	}
	return 0
c:
	b = int32(uint32(f) >> 3)
	if b < 536870909 {
		goto m
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Q, 16870112)
	a = m.M
	e = P
d:
	if e != 0 {
		goto n
	}
	return 0
l:
	u = f & 3
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = u | f&-8
	x = b << 2
	if x == 0 {
		goto o
	}
	y = 12
	base.MemoryCopy(m, e+y, l0+y, x)
o:
	c = e
	goto b
m:
	R = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto e
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if i == S {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = U + -1
	Fn2197(m, i)
	a = m.M
	n = i
p:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = b<<3 | base.B2i32(b == 0)
	e = n
	goto d
e:
	if 1 < uint32(b) {
		goto q
	}
	v = 1
r:
	g = Fn2372(m, v<<2+12)
	a = m.M
	if g == 0 {
		V = Fn4137(m)
		a = m.M
		e = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < w {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = w + 1
s:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto p
q:
	v = b
	goto r
a:
	L = l
	goto k
h:
	A = Fn4222(m, 20216096, 2)
	a = m.M
	if A != 0 {
		d = A
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[35]))
	if 1073741823 < D {
		l = o
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[35])) = E
	if E != 0 {
		l = o
		goto a
	}
	Fn2144(m, z)
	a = m.M
	l = o
	goto a
}
func Fn1872(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, b, n, o int32
	var c, p, q, E, r, s, e, t, F, u, G, v, H, I, w, J int32
	var K, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[16]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = q
			if q != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+84)))
	s = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	if e == 0 {
	} else {
		t = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = F & t
		*(*int32)(unsafe.Add(a, uint32(u))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = G
		v = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = H&3 | u
		I = *(*int32)(unsafe.Add(a, _consts[16]))
		w = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	x = K + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2375(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	return
}
func Fn1889(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, w, x, j, k, b, l, y, n, o, p int32
	var q, r, e, s, z, t, u, v, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		f = 20190512
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[36]))
		h = *(*int32)(unsafe.Add(a, _consts[37]))
		if d&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[38]))
			w = *(*int32)(unsafe.Add(a, uint32(i+16)))
			x = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = w + x
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4221(m, k, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[39]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[39])) = l + 1
			}
			Fn2197(m, b)
			a = m.M
			y = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
			if y&4 == 0 {
			} else {
				Fn1893(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
			}
			o = *(*int32)(unsafe.Add(a, _consts[16]))
			p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
			q = p + 4
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			s = b + -4
			z = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
			t = 8
			*(*int32)(unsafe.Add(a, uint32(b+t))) = c
			*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c+t)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = u
			*(*int32)(unsafe.Add(a, uint32(b+12))) = u
			v = o + 3824
			A = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			*(*int32)(unsafe.Add(a, uint32(q))) = e
			return b
		}
		return 0
	}
	return 20198636
}
func Fn1891(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, g, d, h, i, w, x, j, k, b, l, y, n, o, p int32
	var q, r, e, s, z, t, u, v, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		f = 20190724
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[40]))
		h = *(*int32)(unsafe.Add(a, _consts[41]))
		if d&4 == g {
			k = h
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[42]))
			w = *(*int32)(unsafe.Add(a, uint32(i+16)))
			x = *(*int32)(unsafe.Add(a, uint32(i+12)))
			j = w + x
			k = h + j<<2 + (j+3)&-4 + 4
		}
		b = Fn4221(m, k, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != g))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = f
			l = *(*int32)(unsafe.Add(a, _consts[43]))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, _consts[43])) = l + 1
			}
			Fn2197(m, b)
			a = m.M
			y = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
			if y&4 == 0 {
			} else {
				Fn1893(m, b, f)
				a = m.M
			}
		}
		if b != 0 {
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
			}
			o = *(*int32)(unsafe.Add(a, _consts[16]))
			p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
			q = p + 4
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			s = b + -4
			z = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
			t = 8
			*(*int32)(unsafe.Add(a, uint32(b+t))) = c
			*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c+t)))
			*(*int32)(unsafe.Add(a, uint32(b+24))) = u
			*(*int32)(unsafe.Add(a, uint32(b+12))) = u
			v = o + 3824
			A = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = A + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			*(*int32)(unsafe.Add(a, uint32(q))) = e
			return b
		}
		return 0
	}
	return 20198636
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, d, l, e, b, n, o, p, g, q, r, c, h, i, s int32
	var t, u, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+16)))
	d = l0 + k
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d+3))))
	if l != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+-12)))
	if e != 0 {
		goto c
	}
	b = Fn1899(m, l0, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	return -1
a:
	return f
b:
	u = Fn1900(m, l0, d, l1, l2)
	a = m.M
	f = u
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(e+28)))
	if s == d {
		goto b
	}
	t = Fn1897(m, e, l1, l2)
	a = m.M
	return t
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+28)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+16)))
	g = l0 + p
	if n != g {
		goto e
	}
	q = Fn1900(m, l0, g, l1, l2)
	a = m.M
	c = q
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		f = c
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return c
e:
	r = Fn1897(m, b, l1, l2)
	a = m.M
	c = r
	goto f
}
func Fn1953(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, q, h, i, j, c, k, d, l, n, o, r int32
	var p int64
	e = l0 + 56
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	Fn1819(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn2365(m, q)
	a = m.M
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = p
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = p
	h = l0 + 32
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if i == j {
	} else {
		c = i
		for {
			k = *(*int32)(unsafe.Add(a, uint32(c+8)))
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = n
				if n != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
			Fn2365(m, c)
			a = m.M
			if k != 0 {
				c = k
				continue
			}
			break
			break
		}
	}
	o = l0 + 52
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
	return 0
}
func Fn1968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, e, q, f, g, r, s, t, h, u, I, v, i, c, w, x int32
	var J, y, z, d, K, A, j, k, B, C, D, l, E, L, F, n int32
	var o, b, N, G, H int32
	p = 20193912
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == p {
		y = p
		z = l1
		goto g
	}
	q = 20193912
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto h
	}
	g = e
i:
	if g != q {
		goto j
	}
	c = 1
e:
	if c != 0 {
		goto k
	}
	w = l0
l:
	if c != 0 {
		goto m
	}
	x = l1
n:
	J = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = J
	z = w
g:
	d = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if d == 20193232 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(d+84)))
	if K&536870912 != 0 {
		goto b
	}
	A = 20193232
	j = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if j != 0 {
		goto o
	}
	k = d
p:
	if k != A {
		goto q
	}
	o = 1
f:
	if o != 0 {
		goto b
	}
	return 20199428
c:
	c = i
	goto e
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if t < 1 {
		i = s
		goto c
	}
	h = f + 16
	u = t
r:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == q {
		goto s
	}
	v = u + -1
	if v == 0 {
		i = s
		goto c
	}
	h = h + 4
	u = v
	goto r
t:
	i = 0
	goto c
j:
	r = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if r != 0 {
		g = r
		goto i
	}
	goto t
s:
	c = 1
	goto e
k:
	w = l1
	goto l
m:
	x = l0
	goto n
b:
	b = Fn862(m, y, l0)
	a = m.M
	if b == 0 {
		goto a
	}
	N = Fn1969(m, b, l1)
	a = m.M
	if N <= -1 {
		goto u
	}
	return b
d:
	o = n
	goto f
o:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if D < 1 {
		n = C
		goto d
	}
	l = j + 16
	E = D
v:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == A {
		goto w
	}
	F = E + -1
	if F == 0 {
		n = C
		goto d
	}
	l = l + 4
	E = F
	goto v
x:
	n = 0
	goto d
q:
	B = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if B != 0 {
		k = B
		goto p
	}
	goto x
w:
	o = 1
	goto f
a:
	return 0
u:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn1995(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, c, g, h, A, B, i, j, b, k, C, l, n, o, p int32
	var q, d, r, D, s, E, t, u, F, v, w, x, G, y, z int32
	e = 0
	f = 20195516
	c = *(*int32)(unsafe.Add(a, _consts[44]))
	g = *(*int32)(unsafe.Add(a, _consts[45]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[46]))
		A = *(*int32)(unsafe.Add(a, uint32(h+16)))
		B = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = A + B
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4221(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[47]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[47])) = k + 1
		}
		Fn2197(m, b)
		a = m.M
		C = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
		if C&4 == 0 {
		} else {
			Fn1893(m, b, f)
			a = m.M
		}
	}
	if b != 0 {
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[16]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		r = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | D&3
		*(*int32)(unsafe.Add(a, uint32(b+20))) = l
		*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
		s = n + 3824
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = d
		t = b + 16
		u = base.B2i32(l2 != 512)
		if t != 0 {
			if u != 1 {
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(t))) = l0
			*(*int32)(unsafe.Add(a, uint32(b+32))) = u
			v = b + 24
			*(*int32)(unsafe.Add(a, uint32(v))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+20))) = l
			w = b + 28
			x = 1
			*(*int32)(unsafe.Add(a, uint32(w))) = x
			*(*int64)(unsafe.Add(a, uint32(b+52))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+36))) = x
			*(*int32)(unsafe.Add(a, uint32(b+40))) = 16993976
			*(*int32)(unsafe.Add(a, uint32(b+48))) = w
			*(*int32)(unsafe.Add(a, uint32(b+44))) = -1 & v
		} else {
			F = *(*int32)(unsafe.Add(a, _consts[48]))
			Fn4116(m, F, 16913812)
			a = m.M
		}
		G = Fn1996(m, b, 0)
		a = m.M
		y = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			if z != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return G
	}
	return 0
}
func Fn2073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, d, c, g, r, s, i, j, k, t, b, u, e, v, w, x int32
	var y, z, l, A, n, B, C, o, D, E, f, p, F, G, q, H int32
	_, _ = z, D
	h = 0
	d = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	if r&2 == h {
		i = h
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	i = s
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(j) <= uint32(d) {
		f = g
		goto a
	}
	if uint32(d) < uint32(j+-16384) {
		f = g
		goto a
	}
	k = 16799795
	t = m.G0
	b = t - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(u) {
		goto c
	}
	e = c + 44
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != 0 {
		n = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	w = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	x = base.I32_div_s(w-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, _consts[17]))
	z = Fn4108(m, c, y, 16857192, b+16)
	a = m.M
	l = -1
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A + l
	n = l
d:
	m.G0 = b + 112
	if n == 0 {
		goto e
	}
	m.G0 = d
	return 0
a:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if p != 0 {
		goto f
	}
	m.G0 = d
	return 0
e:
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	C = base.I32_div_s(B-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	o = b + 32
	D = Fn12657(m, o, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f+8))))
	if F&32 != 0 {
		q = 0
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = G
g:
	H = m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, q, i, l1, l2&2147483647, l3)
	a = m.M
	m.G0 = d
	return H
}
func Fn2092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, F, f, G, H, I, q, r, J, g, K, d, h, L, N, O int32
	var s, t, P, i, Q, R, j, S, T, U, u, v, V, k, W, X int32
	var l, Y, Z, aa, w, x, ab, n, ac, ad, o, ae, af, ag, y, z int32
	var ah, p, A, ai, B, e, C, D, E, b int32
	c = -1
	F = 20280032
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if G&32 != 0 {
		goto h
	}
	if f == 20193232 {
		goto i
	}
	H = Fn2627(m, f, 20193232)
	a = m.M
	if H == 0 {
		goto j
	}
i:
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, I, 16792923)
	a = m.M
	g = -1
c:
	if g != 0 {
		b = c
		goto a
	}
	K = 20278032
	if l3 != 0 {
		goto k
	}
	d = 20198636
l:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if L&32 != 0 {
		goto m
	}
	if h == 20193232 {
		goto n
	}
	N = Fn2627(m, h, 20193232)
	a = m.M
	if N == 0 {
		goto o
	}
n:
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, O, 16792923)
	a = m.M
	i = -1
d:
	if i != 0 {
		b = c
		goto a
	}
	Q = 20280376
	R = 20198636
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if S&32 != 0 {
		goto p
	}
	if j == 20193232 {
		goto q
	}
	T = Fn2627(m, j, 20193232)
	a = m.M
	if T == 0 {
		goto r
	}
q:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, U, 16792923)
	a = m.M
	k = -1
e:
	if k != 0 {
		b = c
		goto a
	}
	W = 20279684
	X = 20198636
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if Y&32 != 0 {
		goto s
	}
	if l == 20193232 {
		goto t
	}
	Z = Fn2627(m, l, 20193232)
	a = m.M
	if Z == 0 {
		goto u
	}
t:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aa, 16792923)
	a = m.M
	n = -1
f:
	if n != 0 {
		b = c
		goto a
	}
	ac = 20281556
	ad = 20198636
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if ae&32 != 0 {
		goto v
	}
	if o == 20193232 {
		goto w
	}
	af = Fn2627(m, o, 20193232)
	a = m.M
	if af == 0 {
		goto x
	}
w:
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ag, 16792923)
	a = m.M
	p = -1
g:
	if p != 0 {
		b = c
		goto a
	}
	A = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ai != 20225472 {
		b = A
		goto a
	}
	B = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < C {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = C + 1
y:
	*(*int32)(unsafe.Add(a, uint32(B))) = l2
	if e == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	b = A
a:
	return b
h:
	q = *(*int32)(unsafe.Add(a, _consts[49]))
	if 1073741823 < q {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[49])) = q + 1
z:
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < r {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 1
A:
	J = Fn1792(m, l1, F, l2)
	a = m.M
	g = J
	goto c
j:
	Fn4147(m, 16960634, 2799)
	a = m.M
	g = -1
	goto c
k:
	d = l3
	goto l
m:
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	if 1073741823 < s {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = s + 1
B:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
C:
	P = Fn1792(m, l1, K, d)
	a = m.M
	i = P
	goto d
o:
	Fn4147(m, 16960634, 2799)
	a = m.M
	i = -1
	goto d
p:
	u = *(*int32)(unsafe.Add(a, _consts[51]))
	if 1073741823 < u {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[51])) = u + 1
D:
	v = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < v {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = v + 1
E:
	V = Fn1792(m, l1, Q, R)
	a = m.M
	k = V
	goto e
r:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto e
s:
	w = *(*int32)(unsafe.Add(a, _consts[53]))
	if 1073741823 < w {
		goto F
	}
	*(*int32)(unsafe.Add(a, _consts[53])) = w + 1
F:
	x = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < x {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = x + 1
G:
	ab = Fn1792(m, l1, W, X)
	a = m.M
	n = ab
	goto f
u:
	Fn4147(m, 16960634, 2799)
	a = m.M
	n = -1
	goto f
v:
	y = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < y {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = y + 1
H:
	z = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < z {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = z + 1
I:
	ah = Fn1792(m, l1, ac, ad)
	a = m.M
	p = ah
	goto g
x:
	Fn4147(m, 16960634, 2799)
	a = m.M
	p = -1
	goto g
}
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, n, o, f, g, b, p, q, d, h, i, j, k, r, e int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l == 0 {
		goto b
	}
	c = l2
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c+8))))
	if n&48 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, o, 16993218)
	a = m.M
	return -1
a:
	return e
b:
	e = 0
	goto a
e:
	f = -1
	g = 0
	b = Fn2068(m, c, l0, l1, g)
	a = m.M
	if b == g {
		e = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	q = Fn2170(m, l0, p, b)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto f
	}
	if 1073741823 < d {
		e = f
		goto a
	}
	h = -1
	i = d + h
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		e = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return -1
f:
	if 1073741823 < d {
		goto c
	}
	j = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	k = c + 16
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if r != 0 {
		c = k
		goto d
	}
	goto b
	goto b
}
func Fn2255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, f, g, d, l, n, o int32
	var p, q, h, e, r, b, c, i, s int64
	_, _, _ = l, n, o
	if l2 == 0 {
		goto b
	}
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
b:
	k = 0
	p = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, _consts[55])) = p + 1
	if l0 == k {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if f != 0 {
		goto c
	}
	g = 4096
d:
	if f != 0 {
		goto e
	}
	d = -4096
f:
	if (l0+l1+g+-1)&d-d&l0 < 1 {
		goto a
	}
	l = 0
	q = *(*int64)(unsafe.Add(a, _consts[57]))
	h = base.I64_extend_i32_u(l1)
	e = q + h
	*(*int64)(unsafe.Add(a, _consts[57])) = e
	r = *(*int64)(unsafe.Add(a, _consts[58]))
	b = r
g:
	if e <= b {
		goto h
	}
	n = 0
	c = *(*int64)(unsafe.Add(a, _consts[58]))
	if c == b {
		goto i
	}
	i = c
j:
	*(*int64)(unsafe.Add(a, _consts[58])) = i
	if c != b {
		b = c
		goto g
	}
h:
	o = 0
	s = *(*int64)(unsafe.Add(a, _consts[59]))
	*(*int64)(unsafe.Add(a, _consts[59])) = s + h
a:
	return 1
c:
	g = 65536
	goto d
e:
	d = -65536
	goto f
i:
	i = e
	goto j
}
func Fn2304(m *base.Module, l0 int32) int32 {
	a := m.M
	var C, k, b, l, D, e, E, n, o, p, F, G, H, I, q, c int32
	var J, K, L, r, g, h, f, i, j, s, t, u, v, d, w, x int32
	var y, z, A, N, O, P, Q, R, B int64
	_, _ = H, J
	C = m.G0
	k = 16
	b = C - k
	m.G0 = b
	l = l0 ^ 990
	D = m.G0
	e = D - k
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, _consts[60]))
	n = Fn12342(m, E, 1, e+8)
	a = m.M
	if n == 0 {
		o = 0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
		y = *(*int64)(unsafe.Add(a, uint32(e)+8))
		z = 1000000000
		A = base.I64_div_u_s(y, z)
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		N = y - A*z
		*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(N)
		p = o
	} else {
		*(*int32)(unsafe.Add(a, _consts[22])) = n
		p = -1
	}
	m.G0 = e + 16
	if p != 0 {
		H = 0
		I = m.G0
		q = 16
		c = I - q
		m.G0 = c
		J = Fn12324(m, 20130272, c)
		a = m.M
		P = *(*int64)(unsafe.Add(a, _consts[61]))
		Q = *(*int64)(unsafe.Add(a, uint32(c)))
		K = *(*int32)(unsafe.Add(a, _consts[62]))
		L = *(*int32)(unsafe.Add(a, uint32(c)+8))
		m.G0 = c + q
		R = base.I64_div_s(base.I64_trunc_sat_f64_s(base.F64_add(base.F64_sub(base.F64_mul(base.F64_convert_i64_s(Q-P), float64(1e+09)), base.F64_convert_i32_s(K)), base.F64_convert_i32_s(L))), int64(1000000))
		B = R
	} else {
		O = *(*int64)(unsafe.Add(a, uint32(b)))
		F = *(*int32)(unsafe.Add(a, uint32(b)+8))
		G = base.I32_div_s(F, int32(1000000))
		B = O*1000 + base.I64_extend_i32_u(G)
	}
	r = base.I32_wrap_i64(B)
	g = l ^ r
	h = base.B2i32(l == r)
	f = 1
	i = g
	for {
		if h&1 != 0 {
			j = 17
		} else {
			j = i
		}
		s = 16
		t = (int32(uint32(j)>>(uint(s)%32)) ^ j) * 2146121005
		u = (int32(uint32(t)>>15) ^ t) * -2073254261
		v = 1
		d = int32(uint32(u)>>(uint(s)%32)) ^ u + v
		w = base.B2i32(d == 0)
		x = f + v
		if uint32(f) <= uint32((int32(uint32(g)>>17)^g)&15) {
			h = w
			f = x
			i = d
			continue
		}
		if d == 0 {
			h = w
			f = x
			i = d
			continue
		}
		break
		break
	}
	m.G0 = b + 16
	return d
}
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, p, b, j, g, q, f, k, r, s, t, u, v, w, l, h int32
	var x, c, e, y, z, n, o, d int32
	var A int64
	i = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	A = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	j = 16
	g = b + j
	q = m.G0
	f = q - j
	m.G0 = f
	if l1 == i {
		goto a
	}
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&k == 0 {
		goto a
	}
	if l2 == 0 {
		goto c
	}
	if g == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if u&536870912 == 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	w = Fn4235(m, l1+16, v, l2, 0, 16871510, g, f+12)
	a = m.M
	l = w
e:
	m.G0 = f + 16
	if l == 0 {
		d = i
		goto b
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	c = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, h)
	a = m.M
	if c == h {
		d = h
		goto b
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(c+52))) = e
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	z = Fn516(m, y, c+8, 284)
	a = m.M
	if z <= -1 {
		goto f
	}
	d = c
b:
	m.G0 = b + 32
	return d
a:
	Fn4147(m, 16961155, 1435)
	a = m.M
	l = 0
	goto e
c:
	if g != 0 {
		goto d
	}
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		d = e
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = e
		goto b
	}
	Fn2144(m, c)
	a = m.M
	d = e
	goto b
}
func Fn2408(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, z, A, B, d, k, f, l, C, c, n, D, o, p, E int32
	var q, F, G, H, I, J, g, r, s, h, t, i, j, u, v, w int32
	var x, b int32
	_ = J
	e = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = Fn2162(m, y, 20252432, 4)
	a = m.M
	if z != 1 {
		b = e
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = Fn531(m, A, B)
	a = m.M
	if d == 0 {
		b = e
		goto a
	}
	k = 16
	f = l0 + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G0
	c = C - k
	m.G0 = c
	n = Fn524(m, l, 20252448, 4)
	a = m.M
	if n != 20199428 {
		g = n
		goto d
	}
	D = 0
	o = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, 20199428)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, _consts[34]))
	q = 12
	F = *(*int32)(unsafe.Add(a, uint32(E+q)))
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+q)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = Fn4103(m, I, 17045799, c)
	a = m.M
	g = D
d:
	m.G0 = c + 16
	if g != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		b = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	h = 0
	if s == h {
		w = h
		x = d
		goto c
	}
	b = h
a:
	return b
c:
	Fn2144(m, x)
	a = m.M
	b = w
	goto a
e:
	t = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = g
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		b = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		b = i
		goto a
	}
	w = i
	x = j
	goto c
}
func Fn2420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, b, ab, o, p, ac, ad, i, ae, A, q, B, C, e, af, D int32
	var E, s, t, F, j, G, ag, H, ah, ai, aj, ak, al, am, an, ao int32
	var u, v, w, x, ap, k, aq, f, ar, l, I, J, K, L, c, N int32
	var O, as, g, P, at, Q, R, S, au, T, av, aw, ax, ay, az, d int32
	var y, aA, h, U, aB, V, W, X, aC, Y, aD, aE, aF, aG, aH, r int32
	var Z, aa, aI, aJ, n int32
	_, _, _, _ = ae, af, az, aH
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if z == 20189268 {
		goto d
	}
	if z == 20150792 {
		goto d
	}
	b = Fn575(m, l0, l1, 2)
	a = m.M
	if b != -1 {
		goto h
	}
	return 0
d:
	G = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = Fn2162(m, ag, 20252432, 4)
	a = m.M
	switch H + 1 {
	case 0:
		c = H
		goto a
	default:
	case 2:
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = Fn2162(m, l1, al, 1)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ao = Fn2162(m, an, l1, 0)
	a = m.M
	u = am
	v = ao
j:
	w = -1
	if u == w {
		c = w
		goto a
	}
	if v == -1 {
		c = w
		goto a
	}
	x = 0
	if u == x {
		c = x
		goto a
	}
	if v == 0 {
		c = x
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = Fn529(m, l1, ap)
	a = m.M
	if k != 0 {
		goto k
	}
	N = -1
l:
	switch N + 1 {
	case 0:
		n = G
		goto b
	case 1:
		goto m
	default:
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	as = m.G0
	g = as - 16
	m.G0 = g
	P = Fn524(m, l1, O, 4)
	a = m.M
	if P != 20199428 {
		d = P
		goto n
	}
	at = 0
	Q = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, 20199428)
	a = m.M
e:
	S = 4
	au = *(*int32)(unsafe.Add(a, uint32(O+S)))
	T = 12
	av = *(*int32)(unsafe.Add(a, uint32(au+T)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+T)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 17022560
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ax
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	az = Fn4103(m, ay, 17045799, g)
	a = m.M
	d = at
n:
	m.G0 = g + 16
	if d == 0 {
		n = G
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if y != 20252448 {
		goto o
	}
	return d
h:
	if 1029 < uint32(b+5) {
		goto p
	}
	j = b<<4 + 20252432
c:
	return j
p:
	if 2147483646 < uint32(b+1073741823) {
		goto q
	}
	ab = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if p == ab {
		goto r
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[30]))) = ad + -1
	Fn2197(m, p)
	a = m.M
	q = p
s:
	B = b >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = b ^ B - B
	C = 8
	*(*int32)(unsafe.Add(a, uint32(q+C))) = int32(uint32(b)>>30)&2 | C
	j = q
	goto c
q:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto t
	}
	af = Fn4137(m)
	a = m.M
	j = 0
	goto c
r:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		ae = Fn4137(m)
		a = m.M
		j = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < A {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = A + 1
u:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	q = i
	goto s
t:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = E + 1
v:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	s = e + 12
	t = b ^ D - D
w:
	*(*int32)(unsafe.Add(a, uint32(s))) = t & 1073741823
	F = int32(uint32(t) >> 30)
	if F != 0 {
		s = s + 4
		t = F
		goto w
	}
	j = e
	goto c
b:
	return n
m:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aJ, 16929203)
	a = m.M
	n = aI
	goto b
a:
	N = c
	goto l
i:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = Fn2162(m, ah, l1, 1)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ak = Fn2162(m, l1, aj, 0)
	a = m.M
	u = ai
	v = ak
	goto j
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = Fn536(m, k, aq)
	a = m.M
	if f != 0 {
		goto x
	}
	l = -1
y:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, k)
	a = m.M
f:
	if f == 0 {
		c = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		c = l
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		c = l
		goto a
	}
	Fn2144(m, f)
	a = m.M
	c = l
	goto a
x:
	ar = Fn2162(m, f, 20252432, 2)
	a = m.M
	l = ar
	goto y
o:
	aA = m.G0
	h = aA - 16
	m.G0 = h
	U = Fn524(m, d, y, 116)
	a = m.M
	if U != 20199428 {
		r = U
		goto z
	}
	aB = 0
	V = *(*int32)(unsafe.Add(a, _consts[64]))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, _consts[64])) = W
	if W != 0 {
		goto g
	}
	Fn2144(m, 20199428)
	a = m.M
g:
	X = 4
	aC = *(*int32)(unsafe.Add(a, uint32(y+X)))
	Y = 12
	aD = *(*int32)(unsafe.Add(a, uint32(aC+Y)))
	aE = *(*int32)(unsafe.Add(a, uint32(d+X)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+Y)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aD
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = Fn4103(m, aG, 17045799, h)
	a = m.M
	r = aB
z:
	m.G0 = h + 16
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Z {
		n = r
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aa
	if aa != 0 {
		n = r
		goto b
	}
	Fn2144(m, d)
	a = m.M
	return r
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, t, f, g, u, v, w, h, x, K, y, i, j, z, A, k int32
	var l, B, C, D, n, E, L, F, o, p, N, O, G, b, P, Q int32
	var R, d, H, S, e, q, r, s, I, J, T int32
	_, _ = N, R
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20213584 {
		goto a
	}
	if c == 20214160 {
		goto a
	}
	t = 20213584
	f = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if f != 0 {
		goto f
	}
	g = c
g:
	if g != t {
		goto h
	}
	j = 1
d:
	if j != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = 20214160
	k = *(*int32)(unsafe.Add(a, uint32(z+172)))
	if k != 0 {
		goto i
	}
	l = z
j:
	if l != A {
		goto k
	}
	p = 1
e:
	if p == 0 {
		N = 0
		O = m.G0
		G = 16
		b = O - G
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960608
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3131
		P = *(*int32)(unsafe.Add(a, _consts[4]))
		Q = *(*int32)(unsafe.Add(a, _consts[10]))
		R = Fn4108(m, P, Q, 16879944, b)
		a = m.M
		m.G0 = b + G
		return -1
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if H < d {
		I = d
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = S + d<<3
	q = d
m:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if r == 0 {
		goto n
	}
	if r != 20214372 {
		goto o
	}
n:
	s = q + 1
	if s <= H {
		e = e + 8
		q = s
		goto m
	}
	I = s
l:
	*(*int32)(unsafe.Add(a, uint32(l1))) = I + 1
	return 0
b:
	j = i
	goto d
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if w < 1 {
		i = v
		goto b
	}
	h = f + 16
	x = w
p:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == t {
		goto q
	}
	y = x + -1
	if y == 0 {
		i = v
		goto b
	}
	h = h + 4
	x = y
	goto p
r:
	i = 0
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if u != 0 {
		g = u
		goto g
	}
	goto r
q:
	j = 1
	goto d
c:
	p = o
	goto e
i:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if D < 1 {
		o = C
		goto c
	}
	n = k + 16
	E = D
s:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == A {
		goto t
	}
	F = E + -1
	if F == 0 {
		o = C
		goto c
	}
	n = n + 4
	E = F
	goto s
u:
	o = 0
	goto c
k:
	B = *(*int32)(unsafe.Add(a, uint32(l+128)))
	if B != 0 {
		l = B
		goto j
	}
	goto u
t:
	p = 1
	goto e
o:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + J
	*(*int32)(unsafe.Add(a, uint32(l2))) = r
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = T
	return J
}
func Fn2502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, s, g, h, t, u, i, c, v, j, w, x, k, e, l int32
	var n, y, o, f, p, q, z, d int32
	_ = y
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if s != 20225472 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if g != -1 {
		q = g
		goto c
	}
d:
	h = Fn2165(m, l1)
	a = m.M
	if h != -1 {
		q = h
		goto c
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	i = u + 88
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if v == j {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	k = x + 88
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = c
	if e == w {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	z = Fn2442(m, l0, l1, q, b+12)
	a = m.M
	d = z
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	y = Fn4103(m, j, 17037031, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		d = -1
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		d = f
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = f
	goto a
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, g, p, d, F, h, q, r, s, e, t, G, u, i, j, b int32
	var k, H, v, w, x, y, z, A, l, B, I, C, J, f, n, c int32
	var D, E int32
	if l2 == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
g:
	if l2 < 1 {
		c = l0
		goto b
	}
	g = l1
	p = l2
	d = l0
h:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Fn2484(m, d, F)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	if h == 0 {
		goto i
	}
	s = p + -1
	if s == 0 {
		c = h
		goto b
	}
	g = g + 4
	p = s
	d = h
	goto h
b:
	Fn2492(m, l0, c)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	return 20198636
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20213584 {
		i = e
		goto e
	}
	if e == 20214160 {
		i = e
		goto e
	}
	t = 20213584
	G = Fn2627(m, e, t)
	a = m.M
	if G != 0 {
		goto j
	}
	u = 20214160
k:
	i = u
e:
	j = 0
	b = Fn2624(m, i, j)
	a = m.M
	if b == j {
		f = j
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = k
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	H = Fn2476(m, b, l0)
	a = m.M
	if -1 < H {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		f = k
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		f = k
		goto a
	}
	Fn2144(m, b)
	a = m.M
	n = 0
m:
	if n != 0 {
		c = n
		goto b
	}
	return 0
i:
	return 0
j:
	u = t
	goto k
a:
	n = f
	goto m
l:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	B = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | I&3
	C = x + 3824
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	f = b
	goto a
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, i, c, f, g, b, d, j, k int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < e {
		goto c
	}
	h = e + l0
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if -1 < h {
		goto a
	}
	i = l3 >> 31
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
a:
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if -1 < c {
		goto e
	}
	f = c + l0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if -1 < f {
		b = f
		goto b
	}
	g = l3 >> 31
f:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	b = g
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if -1 < l3 {
		goto g
	}
	if b < d {
		goto h
	}
	return 0
c:
	if e < l0 {
		goto a
	}
	i = l3>>31 + l0
	goto d
e:
	if c < l0 {
		b = c
		goto b
	}
	g = l3>>31 + l0
	goto f
g:
	if d < b {
		goto i
	}
	return 0
h:
	j = base.I32_div_s(d+(b^-1), 0-l3)
	return j + 1
i:
	k = base.I32_div_s(b+(d^-1), l3)
	return k + 1
}
func Fn2530(m *base.Module, l0 int32) {
	a := m.M
	var i, c, j, d, C, k, l, D, E, F, n, G, H, e, o, p int32
	var f, q, r, g, s, t, b, I, J, K, u, v, h, w, L, x int32
	var N, y, O, P, z, Q, R, A, B int32
	i = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
	} else {
		j = -4
		d = l0 + j
		C = *(*int32)(unsafe.Add(a, uint32(d)))
		k = C & j
		*(*int32)(unsafe.Add(a, uint32(k))) = c
		l = c + 4
		D = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = D&3 | k
		E = 0
		*(*int32)(unsafe.Add(a, uint32(i))) = E
		F = *(*int32)(unsafe.Add(a, _consts[16]))
		n = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = G + -1
		H = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = H & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		if p != 0 {
		} else {
			Fn2144(m, e)
			a = m.M
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = r
		if r != 0 {
		} else {
			Fn2144(m, f)
			a = m.M
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
	} else {
		t = s + -1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		if t != 0 {
		} else {
			Fn2144(m, g)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	I = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	if I != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		u = *(*int32)(unsafe.Add(a, uint32(K+84)))
		v = l0 + -8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if h == 0 {
		} else {
			w = -4
			L = *(*int32)(unsafe.Add(a, uint32(l0+w)))
			x = L & w
			*(*int32)(unsafe.Add(a, uint32(x))) = h
			N = 0
			*(*int32)(unsafe.Add(a, uint32(v))) = N
			y = h + 4
			O = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = O&3 | x
			P = *(*int32)(unsafe.Add(a, _consts[16]))
			z = P + 3824
			Q = *(*int32)(unsafe.Add(a, uint32(z)))
			*(*int32)(unsafe.Add(a, uint32(z))) = Q + -1
		}
		R = *(*int32)(unsafe.Add(a, _consts[16]))
		A = R + 3752
		B = *(*int32)(unsafe.Add(a, uint32(A)))
		if B < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
		}
		Fn2375(m, l0+(u<<17>>31-base.B2i32(u&24 != 0))<<3)
		a = m.M
		return
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = J
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[66]))) = l0
	return
}
func Fn2592(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, y, h, i, j, k, z, A, l, B, C, b, n, o int32
	var c, p, D, E, q, r, e, s, F, t, G, u, H, I, v, J int32
	var K, w, x int32
	f = 0
	g = -4
	d = l0 + g
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = y & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	l = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = C & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	if 9 < uint32(p) {
		E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		q = *(*int32)(unsafe.Add(a, uint32(E+84)))
		r = l0 + -8
		e = *(*int32)(unsafe.Add(a, uint32(r)))
		if e == 0 {
		} else {
			s = -4
			F = *(*int32)(unsafe.Add(a, uint32(l0+s)))
			t = F & s
			*(*int32)(unsafe.Add(a, uint32(t))) = e
			G = 0
			*(*int32)(unsafe.Add(a, uint32(r))) = G
			u = e + 4
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = H&3 | t
			I = *(*int32)(unsafe.Add(a, _consts[16]))
			v = I + 3824
			J = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = J + -1
		}
		K = *(*int32)(unsafe.Add(a, _consts[16]))
		w = K + 3752
		x = *(*int32)(unsafe.Add(a, uint32(w)))
		if x < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
		}
		Fn2375(m, l0+(q<<17>>31-base.B2i32(q&24 != 0))<<3)
		a = m.M
		return
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = l0
	return
}
func Fn2628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, j, g, q, k, r, c, d, B, C, h, s, n, D, E, F int32
	var G, H, e, I, J, K, L, o, t, u, v, i, l, w, b, N int32
	var x, O, p, y, z, f int32
	_ = G
	A = m.G0
	j = A - 16
	m.G0 = j
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 12
	k = j + q
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	c = *(*int32)(unsafe.Add(a, uint32(g+192)))
	d = r + (c^int32(uint32(l1)>>3))&4095*q
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if B != c {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if C != l1 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if h != 0 {
		goto h
	}
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(k))) = n
f:
	i = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if i != 1 {
		goto i
	}
	f = 0
a:
	m.G0 = j + 16
	return f
d:
	if c != 0 {
		e = c
		goto c
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g+206))))
	if 999 < uint32(D) {
		e = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if E != 20225472 {
		e = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < F {
		e = c
		goto c
	}
	G = Fn2617(m, r, g)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(g+192)))
	e = H
c:
	I = Fn2632(m, g, l1, k)
	a = m.M
	if -1 < I {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto f
h:
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(s < 1073741824) {
		n = h | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = s + 1
	n = h
	goto e
j:
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 20225472 {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < K {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70]))) = L & -2
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = l1
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, o)
	a = m.M
b:
	goto f
i:
	if i&1 == 0 {
		goto l
	}
	l = i & -2
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		b = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	b = l
g:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = *(*int32)(unsafe.Add(a, uint32(N+136)))
	if x != 0 {
		goto m
	}
	f = b
	goto a
l:
	if i != 0 {
		b = i
		goto g
	}
	f = 0
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, O)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		f = p
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		f = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = p
	goto a
}
func Fn2645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, d, g, h, i, j, e, k, l, n, o, p, q, c int32
	_, _ = j, q
	f = m.G0
	b = f - 32
	m.G0 = b
	if l0 != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if g == 19 {
			e = -1
			k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			switch k + e {
			case 0:
				l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(l2))) = l
				c = 0
			default:
				o = *(*int32)(unsafe.Add(a, uint32(l0)))
				*(*int32)(unsafe.Add(a, uint32(b))) = o
				p = *(*int32)(unsafe.Add(a, _consts[10]))
				q = Fn4103(m, p, 17036840, b)
				a = m.M
				c = e
			case 8:
				n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(l2))) = n + l1
				c = 0
			}
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
			i = *(*int32)(unsafe.Add(a, _consts[10]))
			j = Fn4103(m, i, 16972109, b+16)
			a = m.M
			c = -1
		}
	} else {
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = d
		c = d
	}
	m.G0 = b + 32
	return c
}
func Fn2663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, o, g, h, d, i, j, p, e, q, k, r, s int32
	var t, u, f int32
	_ = u
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if n&2 == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if c == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+44)))
	if o == l1 {
		f = c
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	h = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if h < 2 {
		goto a
	}
	d = g + 20
	i = h + -1
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(j+85))))
	if p&2 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+448)))
	if e == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(e+44)))
	if q == l1 {
		f = e
		goto b
	}
c:
	k = i + -1
	if k != 0 {
		d = d + 4
		i = k
		goto e
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Fn4103(m, t, 16923199, b)
	a = m.M
	f = s
b:
	m.G0 = b + 16
	return f
}
func Fn2762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, d, H, I, J, K, L, N, o, i, p, q, O, r, s, j int32
	var f, k, P, b, l, Q, R, S, t, u, c, T, v, w, U, x int32
	var V, y, z, W, A, B, C, X, e, D, E, F, g, h, n, Y int32
	var Z, aa, ab int32
	_, _, _ = H, W, Y
	G = m.G0
	d = G - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	if l0 != 20217284 {
		goto g
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[75]))
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, J, I, 20276660)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	m.G0 = d + 16
	return ab
g:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if K&2 == 0 {
		goto h
	}
	L = *(*int32)(unsafe.Add(a, _consts[16]))
	N = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	o = N + -1
	i = L + o*28
	p = i + 91548
	if 10 < uint32(o) {
		goto i
	}
	q = i + 97240
j:
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[72])))
	if O == l0 {
		goto k
	}
	r = q
l:
	s = r + 16
m:
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	f = 20276660
	k = d + 12
	P = m.G0
	b = P - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if l == 20193232 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if Q&536870912 != 0 {
		goto a
	}
	R = Fn2627(m, l, 20193232)
	a = m.M
	if R != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
e:
	m.G0 = b + 16
	if n != 0 {
		goto d
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	aa = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, aa, Z, f)
	a = m.M
	goto d
h:
	s = l0 + 132
	goto m
i:
	q = p
	goto j
k:
	r = p
	goto l
a:
	S = *(*int32)(unsafe.Add(a, _consts[73]))
	if S != 20225472 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, _consts[74]))
	if t != -1 {
		C = t
		goto f
	}
n:
	u = Fn2165(m, f)
	a = m.M
	if u != -1 {
		C = u
		goto f
	}
	c = Fn4125(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c+4)))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if T == v {
		goto o
	}
	Fn4105(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto e
f:
	X = Fn1781(m, j, f, C, b+12)
	a = m.M
	if X != -3 {
		goto p
	}
	g = 0
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	n = h
	goto e
o:
	w = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if w != 20193232 {
		goto q
	}
	y = 17036955
	z = v
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	W = Fn4103(m, z, y, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
q:
	U = Fn2627(m, w, 20193232)
	a = m.M
	if U != 0 {
		goto s
	}
	x = 17036996
t:
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	y = x
	z = V
	goto r
s:
	x = 17036955
	goto t
p:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		D = 0
		g = D
		h = D
		goto c
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		g = e
		h = E
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = F + 1
	g = e
	h = E
	goto c
}
func Fn2874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, x, y, z, i, A, B, C, D, j, k, l, E, f, c int32
	var n, F, h, o, p, G, H, I, J, q, K, L, N, d, r, s int32
	var e, t, O, u, P, v, Q, g int32
	_, _ = C, N
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if x == 20216096 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, z, 16924280)
	a = m.M
	g = y
b:
	m.G0 = b + 16
	return g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if i != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		C = Fn4103(m, B, 16937850, b)
		a = m.M
		g = A
		goto b
	}
	D = 0
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	l = *(*int32)(unsafe.Add(a, _consts[11]))
	E = m.G0
	f = E - j
	m.G0 = f
	c = Fn507(m, k)
	a = m.M
	if c != 0 {
		goto f
	}
	e = -1
c:
	m.G0 = f + 16
	if e != -1 {
		goto g
	}
	t = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
h:
	if v != 0 {
		g = D
		goto b
	}
g:
	Q = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	g = Q
	goto b
f:
	n = Fn1656(m, c)
	a = m.M
	if n != -1 {
		d = n
		goto d
	}
	F = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if o == F {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = Fn4118(m, p, H)
	a = m.M
	if I == G {
		goto a
	}
	Fn4109(m, h)
	a = m.M
	if l != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if J&3 == 2 {
		goto j
	}
	q = 2147483647
k:
	d = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		e = d
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		e = d
		goto c
	}
	Fn2144(m, c)
	a = m.M
	e = d
	goto c
a:
	d = -1
	goto d
i:
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	N = Fn4108(m, h, l, 16871016, f)
	a = m.M
	goto a
j:
	q = -2147483648
	goto k
}
func Fn2877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, o, A, h, i, B, C, e, D, p, j, q, r, d, E int32
	var s, t, k, l, u, b, F, G, f, v, w, n, x, y, g int32
	_, _ = D, E
	z = m.G0
	c = z - 16
	m.G0 = c
	o = -1
	if 1029 < uint32(l1+5) {
		goto d
	}
	b = l1<<4 + 20252432
a:
	if b == 0 {
		g = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	if l2 != 0 {
		goto e
	}
	F = Fn2720(m, 20277872, c+4, 2)
	a = m.M
	f = F
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	if f == 0 {
		g = o
		goto b
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		g = n
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		g = n
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = n
b:
	m.G0 = c + 16
	return g
d:
	if 2147483646 < uint32(l1+1073741823) {
		goto g
	}
	A = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if i == A {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = C + -1
	Fn2197(m, i)
	a = m.M
	j = i
i:
	q = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = l1 ^ q - q
	r = 8
	*(*int32)(unsafe.Add(a, uint32(j+r))) = int32(uint32(l1)>>30)&2 | r
	b = j
	goto a
g:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto j
	}
	E = Fn4137(m)
	a = m.M
	b = 0
	goto a
h:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		D = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	p = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = p + 1
k:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto i
j:
	s = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = t + 1
l:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(l1)>>30)&2 | 16
	k = d + 12
	l = l1 ^ s - s
m:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	u = int32(uint32(l) >> 30)
	if u != 0 {
		k = k + 4
		l = u
		goto m
	}
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	G = Fn2720(m, 20281388, c+4, 3)
	a = m.M
	f = G
	goto f
}
func Fn2891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	b = 0
a:
	return b
}
func Fn2900(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, l, e, n, f, o, g, p, h, q, i, r, j, k, s int32
	var b int32
	d = 0
	c = -1
	l = Fn2642(m, d, 20222012, d, d, d)
	a = m.M
	if l == 0 {
		b = c
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76]))) = l
		e = 0
		n = Fn2642(m, e, 20222032, e, e, e)
		a = m.M
		if n == 0 {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77]))) = n
			f = 0
			o = Fn2642(m, f, 20222052, f, f, f)
			a = m.M
			if o == 0 {
				b = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78]))) = o
				g = 0
				p = Fn2642(m, g, 20222072, g, g, g)
				a = m.M
				if p == 0 {
					b = c
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = p
					h = 0
					q = Fn2642(m, h, 20222092, h, h, h)
					a = m.M
					if q == 0 {
						b = c
					} else {
						*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = q
						i = 0
						r = Fn2642(m, i, 20222112, i, i, i)
						a = m.M
						if r == 0 {
							b = c
						} else {
							*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = r
							j = 0
							k = Fn2642(m, j, 20222132, j, j, j)
							a = m.M
							if k == 0 {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = k
							}
							if k != 0 {
								s = 0
							} else {
								s = -1
							}
							b = s
						}
					}
				}
			}
		}
	}
	return b
}
func Fn2909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, k, e, f, y, c, g, l, n, z, A, o, p, b, q int32
	var B, r, s, t, u, v, h, w, C, x, D, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	k = 24
	e = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	f = 0
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		p = l
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+444)))
	z = *(*int32)(unsafe.Add(a, uint32(n+16)))
	A = *(*int32)(unsafe.Add(a, uint32(n+12)))
	o = z + A
	p = l + o<<2 + (o+3)&-4 + 4
d:
	b = Fn4221(m, p, (int32(uint32(g)>>14)&1+base.B2i32(g&k != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
e:
	Fn2197(m, b)
	a = m.M
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if B&4 == 0 {
		goto b
	}
	Fn1893(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
f:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	w = b + -4
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | C&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	x = s + 3824
	D = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = D + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	i = b
	goto a
}
func Fn2969(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, s, g, h, i, j, k, t, u, l, v, w, n, d int32
	var b, o, p, x, y, q, r int32
	e = 0
	f = -4
	c = l0 + f
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = 4
	k = i + j
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	u = *(*int32)(unsafe.Add(a, _consts[16]))
	l = u + 3824
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + -1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w & 1
	n = l0 + j
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == e {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(x+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = r
		if r != 0 {
		} else {
			Fn2144(m, d)
			a = m.M
		}
	}
	return
}
func Fn2999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	var c, d, e, f, g, h, i, j, k, q, l, n, r, o, p int32
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	c = l1 + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d&64 != 0 {
		i = 127
	} else {
		e = 2
		f = int32(uint32(d)>>(uint(e)%32)) & 7
		if f == e {
			g = 65535
		} else {
			g = 1114111
		}
		if f == 1 {
			h = 255
		} else {
			h = g
		}
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j&32 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1+28)))
		l = q
	} else {
		if j&64 != 0 {
			k = 20
		} else {
			k = 28
		}
		l = l1 + k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l
	n = 16
	r = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+n))) = p
	*(*int32)(unsafe.Add(a, uint32(l0+o))) = int32(uint32(r)>>2) & 7
	return
}
func Fn3002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, h, i, f, j, k, c, d, l, n, e int32
	b = l1
	if !(uint32(b) < 1114112) {
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, g, 17038760)
		a = m.M
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(h) < uint32(b) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < i-f {
		c = f
		goto a
	}
c:
	j = Fn2996(m, l0, 1, b)
	a = m.M
	if 0 <= j {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch l + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+c<<2))) = b
	e = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = k
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+c<<1))) = uint16(b)
	e = c
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+c))) = uint8(b)
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = n
	goto b
}
func Fn3075(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, x, y, n, o, p, k, q, r, s, l, f, h, i, j, e int32
	var z, b, A, t, u, B, C, D, E, F, G, c, g, v, H, w int32
	var I int32
	d = l0
	if !(uint32(d) < 1114112) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, y, 17038727)
		a = m.M
		return x
	}
	if 255 < uint32(d) {
		goto c
	}
	if uint32(d) < 128 {
		goto d
	}
	n = d<<5 + 20301252
e:
	return n
c:
	o = 1
	if 128 <= uint32(d) {
		goto f
	}
	p = 1
	f = 20
	h = p
	i = 0
	j = 64
	e = p
b:
	if uint32(o) < uint32(int32(uint32(f^2147483647)>>(uint(base.I32_ctz(e))%32))) {
		goto g
	}
	z = Fn4137(m)
	a = m.M
	c = z
a:
	if c != 0 {
		goto h
	}
	return 0
d:
	n = d*24 + 20302276
	goto e
h:
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&28 != 8 {
		goto i
	}
	if g&32 == 0 {
		goto j
	}
	if g&64 != 0 {
		goto k
	}
	v = 28
l:
	*(*uint16)(unsafe.Add(a, uint32(c+v))) = uint16(d)
	return c
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, G, 16786321)
	a = m.M
	c = F
	goto a
f:
	k = 28
	if !(256 <= uint32(d)) {
		q = 1
		r = 0
		f = k
		h = q
		i = r
		j = r
		e = q
		goto b
	}
	if !(65536 <= uint32(d)) {
		s = 0
		f = k
		h = s
		i = 1
		j = s
		e = 2
		goto b
	}
	if 1114112 <= uint32(d) {
		goto m
	}
	l = 0
	f = k
	h = l
	i = l
	j = l
	e = 4
	goto b
g:
	b = Fn2372(m, f+e*2)
	a = m.M
	if b == 0 {
		A = Fn4137(m)
		a = m.M
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20225472
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	if 1073741823 < t {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = t + 1
n:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = o
	u = b + 16
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B&-256 | e<<2 | j | 32
	if !(127 < uint32(d)) {
		C = 0
		*(*uint8)(unsafe.Add(a, uint32(b+21))) = uint8(C)
		c = b
		goto a
	}
	if h != 0 {
		D = 0
		*(*uint8)(unsafe.Add(a, uint32(b+29))) = uint8(D)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if i != 0 {
		E = 0
		*(*uint16)(unsafe.Add(a, uint32(b+30))) = uint16(E)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 0
	c = b
	goto a
i:
	if g&32 == 0 {
		goto o
	}
	if g&64 != 0 {
		goto p
	}
	w = 28
q:
	*(*int32)(unsafe.Add(a, uint32(c+w))) = d
	return c
j:
	H = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(d)
	return c
k:
	v = 20
	goto l
o:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	*(*int32)(unsafe.Add(a, uint32(I))) = d
	return c
p:
	w = 20
	goto q
}
func Fn3124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, x, T, U, V, W, b, X, l, Y, Z, g, h, f, y, z int32
	var A, B, n, d, C, o, i, D, E, F, G, p, q, aa, H, I int32
	var J, j, r, s, ab, K, L, t, c, u, ac, N, ad, O, ae, P int32
	var af, Q, e, k, ag, R, S, ah, v int32
	if l2 != 0 {
		goto g
	}
	w = 0
	if l5 == w {
		v = w
		goto b
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l5))) = x
	return x
b:
	return v
g:
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(T) < 127 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l2 <= U-V {
		goto i
	}
h:
	W = Fn2996(m, l0, l2, 127)
	a = m.M
	if !(0 <= W) {
		return -1
	}
i:
	b = l1 + l2
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if X != 1 {
		S = l1
		goto d
	}
	l = l0 + 20
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	g = Y + Z
	if (g|l1)&3 != 0 {
		goto j
	}
	if uint32(l1+4) <= uint32(b) {
		goto k
	}
	n = g
	d = l1
e:
	if uint32(b) <= uint32(d) {
		p = d
		goto f
	}
	C = b - d
	o = n
	i = d
	D = C
l:
	E = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	if E < 0 {
		p = i
		goto f
	}
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(E)
	F = 1
	G = D + -1
	if G != 0 {
		o = o + F
		i = i + F
		D = G
		goto l
	}
	p = d + C
f:
	k = p - l1
m:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k + ag
	if k != l2 {
		goto n
	}
	R = 0
	if l5 == R {
		v = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = l2
	return 0
d:
	ah = Fn3109(m, l0, l1, S, b, l3, l4, l5)
	a = m.M
	v = ah
	goto b
j:
	q = b - l1
	if q < 4 {
		c = l1
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = aa & -2139062144
	if H == 0 {
		goto o
	}
	e = int32(uint32(base.I32_ctz(H)+-7) >> 3)
a:
	if e == 0 {
		goto p
	}
	base.MemoryCopy(m, g, l1, e)
p:
	k = e
	goto m
k:
	h = g
	f = l1
q:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y&-2139062144 == 0 {
		goto r
	}
	n = h
	d = f
	goto e
s:
	n = A
	d = B
	goto e
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = 4
	A = h + z
	B = f + z
	if uint32(f+8) <= uint32(b) {
		h = A
		f = B
		goto q
	}
	goto s
c:
	u = 0
	switch b - c {
	case 0:
		e = q
		goto a
	case 1:
		P = u
		goto t
	case 2:
		O = u
		goto u
	case 3:
		N = u
		goto v
	default:
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	N = ac << 24
v:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	O = ad<<16 | N
u:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	P = ae<<8 | O
t:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Q = (P | af) & -2139062144
	if Q == 0 {
		e = q
		goto a
	}
	e = c - l1 + int32(uint32(base.I32_ctz(Q)+-7)>>3)
	goto a
o:
	I = -4
	J = b + I
	j = (l1 + 4) & I
	if uint32(J) < uint32(j) {
		c = j
		goto c
	}
	r = j
	s = j - l1
w:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	K = ab & -2139062144
	if K == 0 {
		goto x
	}
	e = int32(uint32(base.I32_ctz(K)+-7)>>3) + s
	goto a
y:
	c = t
	goto c
x:
	L = 4
	t = r + L
	if uint32(t) <= uint32(J) {
		r = t
		s = s + L
		goto w
	}
	goto y
n:
	S = l1 + k
	goto d
}
func Fn3199(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, x, y, z, g, d, A, B, C, D, h, c, i, e, j, k int32
	var E, F, l, n, b, o, G, p, q, r, s, t, f, u, H, v int32
	var I int32
	_, _ = y, C
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&16 != 0 {
		D = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		h = 96
		if D&h == h {
			c = 20225972
		} else {
			c = 20225760
		}
		i = 0
		e = *(*int32)(unsafe.Add(a, uint32(c+84)))
		j = *(*int32)(unsafe.Add(a, uint32(c+16)))
		if e&4 == i {
			n = j
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(c+444)))
			E = *(*int32)(unsafe.Add(a, uint32(k+16)))
			F = *(*int32)(unsafe.Add(a, uint32(k+12)))
			l = E + F
			n = j + l<<2 + (l+3)&-4 + 4
		}
		b = Fn4221(m, n, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != i))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = c
			o = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
			}
			Fn2197(m, b)
			a = m.M
			G = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
			if G&4 == 0 {
			} else {
				Fn1893(m, b, c)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
			p = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
			}
			q = *(*int32)(unsafe.Add(a, _consts[16]))
			r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
			s = r + 4
			t = *(*int32)(unsafe.Add(a, uint32(s)))
			f = b + -8
			*(*int32)(unsafe.Add(a, uint32(t))) = f
			u = b + -4
			H = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = t | H&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
			v = q + 3824
			I = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
			*(*int32)(unsafe.Add(a, uint32(f))) = r
			*(*int32)(unsafe.Add(a, uint32(s))) = f
			return b
		}
		return 0
	}
	y = 0
	z = m.G0
	g = 16
	d = z - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960939
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 14789
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn4108(m, A, B, 16879944, d)
	a = m.M
	m.G0 = d + g
	return 0
}
func Fn3220(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, d, c, e, o, b, f, g, h, p, i, q int32
	var j int64
	k = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	Fn2361(m, k)
	a = m.M
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[84]))) = j
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	Fn2361(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[85]))) = j
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
	if n < 1 {
	} else {
		d = 0
		c = d
		e = d
		for {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
			b = *(*int32)(unsafe.Add(a, uint32(o+c)))
			if b == 0 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < f {
				} else {
					g = f + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = g
					if g != 0 {
					} else {
						Fn2144(m, b)
						a = m.M
					}
				}
			}
			h = e + 1
			p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87])))
			if h < p {
				c = c + 4
				e = h
				continue
			}
			break
			break
		}
	}
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))) = i
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	Fn2365(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = i
	return
}
func Fn3315(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, ap, b, H, aq, ar, c, d, as, r, s, at, au, o, av, I int32
	var t, J, K, h, aw, L, N, B, C, O, p, f, g, u, v, ax int32
	var D, ay, az, P, q, w, aA, Q, R, S, T, U, i, V, W, aB int32
	var X, Y, Z, aC, aa, aD, x, j, E, ab, ac, k, aE, y, z, aF int32
	var aG, ad, ae, af, F, ag, ah, e, aH, aI, aJ, aK, ai, aj, ak, al int32
	var G, am, aL, an, aM, A, ao, l int32
	_, _ = av, aw
	n = 0
	ap = m.G0
	b = ap - 32
	m.G0 = b
	H = 12
	aq = Fn3311(m, l0+H, b+28, b+24, b+H)
	a = m.M
	if uint32(aq) < 2 {
		l = n
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar != 0 {
		goto i
	}
	c = 20150632
j:
	if c == 0 {
		l = n
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == -1 {
		goto k
	}
	if 1029 < uint32(d+5) {
		goto l
	}
	p = d<<4 + 20252432
c:
	E = p
m:
	if E != 0 {
		k = E
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		l = n
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		l = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	l = n
a:
	m.G0 = b + 32
	return l
i:
	c = 20150616
	goto j
f:
	aE = 0
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	if z == aE {
		goto n
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32]))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33]))) = aG + -1
	Fn2197(m, z)
	a = m.M
	e = z
o:
	*(*int32)(unsafe.Add(a, uint32(e+20))) = k
	*(*int32)(unsafe.Add(a, uint32(e+16))) = c
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	aH = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH+85))))
	if aI&64 != 0 {
		goto p
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+85))))
	if aK&64 == 0 {
		A = e
		goto d
	}
p:
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+3836)))
	ak = aj + 4
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	G = e + -8
	*(*int32)(unsafe.Add(a, uint32(al))) = G
	am = e + -4
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = al | aL&3
	an = ai + 3824
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	*(*int32)(unsafe.Add(a, uint32(ak))) = G
	ao = e
q:
	l = ao
	goto a
k:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 0 {
		goto r
	}
	k = 20198636
	goto f
l:
	if 2147483646 < uint32(d+1073741823) {
		goto s
	}
	as = 0
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	if s == as {
		goto t
	}
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[29]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[30]))) = au + -1
	Fn2197(m, s)
	a = m.M
	t = s
u:
	J = d >> 31
	*(*int32)(unsafe.Add(a, uint32(t+12))) = d ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(t+K))) = int32(uint32(d)>>30)&2 | K
	p = t
	goto c
s:
	h = Fn2372(m, 20)
	a = m.M
	if h != 0 {
		goto v
	}
	aw = Fn4137(m)
	a = m.M
	p = 0
	goto c
t:
	o = Fn2372(m, 16)
	a = m.M
	if o == 0 {
		av = Fn4137(m)
		a = m.M
		p = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = I + 1
w:
	Fn2197(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o+8))) = 1
	t = o
	goto u
v:
	L = d >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = N + 1
x:
	Fn2197(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(d)>>30)&2 | 16
	B = h + 12
	C = d ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(B))) = C & 1073741823
	O = int32(uint32(C) >> 30)
	if O != 0 {
		B = B + 4
		C = O
		goto y
	}
	p = h
	goto c
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	v = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if g != 0 {
		goto g
	}
	if u < v {
		goto g
	}
	ax = Fn3182(m, f)
	a = m.M
	j = ax
b:
	E = j
	goto m
g:
	if g < 0 {
		goto z
	}
	if u < v {
		goto A
	}
	D = v
B:
	if -1 < D {
		goto C
	}
z:
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn4116(m, az, 16929449)
	a = m.M
	j = ay
	goto b
C:
	P = 20275416
	if u < g {
		x = P
		goto e
	}
	if v <= g {
		x = P
		goto e
	}
	q = D - g
	w = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if w&64 == 0 {
		goto D
	}
	if w&32 == 0 {
		goto E
	}
	Q = f + 20
F:
	R = Q + g
	if q != 1 {
		goto G
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	T = S & 255
	if S < 0 {
		goto H
	}
	U = T*24 + 20302276
I:
	j = U
	goto b
A:
	D = u
	goto B
e:
	j = x
	goto b
D:
	Y = f + 28
	Z = int32(uint32(w)>>2) & 7
	if w&32 != 0 {
		aa = Y
		goto J
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = aC
J:
	aD = Fn3056(m, Z, aa+Z*g, q)
	a = m.M
	x = aD
	goto e
E:
	aA = *(*int32)(unsafe.Add(a, uint32(f+28)))
	Q = aA
	goto F
G:
	i = Fn3042(m, q, 127)
	a = m.M
	if i != 0 {
		goto K
	}
	j = 0
	goto b
H:
	U = T<<5 + 20301252
	goto I
K:
	V = *(*int32)(unsafe.Add(a, uint32(i+16)))
	if V&32 == 0 {
		goto L
	}
	if V&64 != 0 {
		goto M
	}
	W = 28
N:
	X = i + W
O:
	if q == 0 {
		x = i
		goto e
	}
	base.MemoryCopy(m, X, R, q)
	j = i
	goto b
L:
	aB = *(*int32)(unsafe.Add(a, uint32(i+28)))
	X = aB
	goto O
M:
	W = 20
	goto N
d:
	ao = A
	goto q
n:
	ad = Fn4222(m, 20216096, 2)
	a = m.M
	if ad != 0 {
		e = ad
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto h
	}
	Fn2144(m, c)
	a = m.M
h:
	F = 0
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		A = F
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		A = F
		goto d
	}
	Fn2144(m, k)
	a = m.M
	A = F
	goto d
}
func Fn3327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, A, an, B, j, C, D, E, F, o, G, k, l, ao, ap, H int32
	var d, I, J, K, L, p, N, aq, O, ar, n, q, P, as, f, Q int32
	var at, au, R, av, S, r, aw, ax, s, T, t, ay, g, u, az, aA int32
	var aB, aC, U, V, h, aD, W, aE, X, v, Y, Z, aF, e, aa, ab int32
	var b, ac, aG, aH, ad, aI, aJ, aK, aL, aM, ae, af, ag, ah, w, ai int32
	var aN, aj, aO, aP, x, i, aQ, aR, ak, aS, al, y, aT, aU, z, c int32
	_ = aE
	am = Fn2165(m, l1)
	a = m.M
	if am != -1 {
		goto o
	}
	A = 0
	an = *(*int32)(unsafe.Add(a, _consts[4]))
	B = an + 88
	j = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A
	if j == A {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, j)
	a = m.M
d:
	E = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		goto p
	}
	o = 0
	G = 0
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90])))
	if l == G {
		goto q
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[90]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[91]))) = ap + -1
	Fn2197(m, l)
	a = m.M
	d = l
r:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	I = *(*int32)(unsafe.Add(a, _consts[16]))
	J = *(*int32)(unsafe.Add(a, uint32(I+3836)))
	K = J + 4
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	p = d + -8
	*(*int32)(unsafe.Add(a, uint32(L))) = p
	N = d + -4
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = L | aq&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = o
	*(*int32)(unsafe.Add(a, uint32(d+8))) = o
	O = I + 3824
	ar = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ar + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = J
	*(*int32)(unsafe.Add(a, uint32(K))) = p
	n = d
s:
	*(*int32)(unsafe.Add(a, uint32(E))) = n
	if n != 0 {
		f = n
		goto f
	}
	c = o
a:
	return c
g:
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l1 == 0 {
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ+84)))
	if aR&33554432 == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ak {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ak + 1
t:
	aS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	al = i + 8
	y = *(*int32)(unsafe.Add(a, uint32(al)))
	if aS <= y {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = y + 1
	aT = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(aT+y<<2))) = l1
	z = 0
i:
	c = base.B2i32(z == 0)
	goto a
o:
	T = 4
	t = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	ay = m.G0
	g = ay - 16
	m.G0 = g
	u = *(*int32)(unsafe.Add(a, uint32(t+T)))
	if u == 20213584 {
		goto c
	}
	if u == 20214160 {
		goto c
	}
	az = Fn2627(m, u, 20213584)
	a = m.M
	if az != 0 {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aB = Fn2627(m, aA, 20214160)
	a = m.M
	if aB != 0 {
		goto c
	}
	Fn4147(m, 16960608, 3069)
	a = m.M
	e = -1
b:
	m.G0 = g + 16
	if e < 0 {
		c = 0
		goto a
	}
	aa = 1
	if e == aa {
		c = aa
		goto a
	}
	ab = 4
	b = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	ac = *(*int32)(unsafe.Add(a, uint32(b+ab)))
	if ac == 20213584 {
		goto v
	}
	aG = Fn2627(m, ac, 20213584)
	a = m.M
	if aG == 0 {
		goto w
	}
v:
	aH = Fn2470(m, b, l1)
	a = m.M
	x = aH
j:
	if x < 0 {
		c = 0
		goto a
	}
	goto g
f:
	Q = 0
	if l1 == Q {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if au&33554432 == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = R + 1
x:
	av = *(*int32)(unsafe.Add(a, uint32(f+16)))
	S = f + 8
	r = *(*int32)(unsafe.Add(a, uint32(S)))
	if av <= r {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = r + 1
	aw = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(aw+r<<2))) = l1
	s = 0
l:
	if 0 <= s {
		goto g
	}
	c = Q
	goto a
p:
	q = Fn577(m, F, l1)
	a = m.M
	P = base.B2i32(-1 < q)
	if q < 0 {
		c = P
		goto a
	}
	if q == 1 {
		c = P
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = as
	goto f
z:
	n = G
	goto s
q:
	H = Fn4220(m, 20187664)
	a = m.M
	if H == 0 {
		goto z
	}
	d = H
	goto r
k:
	Fn4147(m, 16960581, 569)
	a = m.M
	s = -1
	goto l
y:
	ax = Fn1566(m, f, l1)
	a = m.M
	s = ax
	goto l
c:
	aC = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aC != 20225472 {
		goto A
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if U != -1 {
		Z = U
		goto m
	}
A:
	V = Fn2165(m, l1)
	a = m.M
	if V != -1 {
		Z = V
		goto m
	}
	h = Fn4125(m)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(h+4)))
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if aD == W {
		goto B
	}
	Fn4105(m, h)
	a = m.M
	e = -1
	goto b
m:
	aF = Fn2442(m, t, l1, Z, g+12)
	a = m.M
	e = aF
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = h
	aE = Fn4103(m, W, 17037031, g)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		e = -1
		goto b
	}
	v = -1
	Y = X + v
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		e = v
		goto b
	}
	Fn2144(m, h)
	a = m.M
	e = v
	goto b
w:
	ad = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ad == 20214160 {
		goto C
	}
	aI = Fn2627(m, ad, 20214160)
	a = m.M
	if aI == 0 {
		goto n
	}
C:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aJ != 1 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aK != 20214160 {
		goto e
	}
	aL = Fn4225(m, b)
	a = m.M
	if aL != 0 {
		goto e
	}
	aM = Fn4225(m, l1)
	a = m.M
	if aM == 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, _consts[16]))
	af = *(*int32)(unsafe.Add(a, uint32(ae+3836)))
	ag = af + 4
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	w = b + -8
	*(*int32)(unsafe.Add(a, uint32(ah))) = w
	ai = b + -4
	aN = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah | aN&3
	aj = ae + 3824
	aO = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = aO + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	*(*int32)(unsafe.Add(a, uint32(ag))) = w
e:
	aP = Fn2470(m, b, l1)
	a = m.M
	x = aP
	goto j
n:
	Fn4147(m, 16960608, 3121)
	a = m.M
	x = -1
	goto j
h:
	Fn4147(m, 16960581, 569)
	a = m.M
	z = -1
	goto i
u:
	aU = Fn1566(m, i, l1)
	a = m.M
	z = aU
	goto i
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var am, o, G, i, an, ao, H, ap, aq, c, p, ar, as, q, I, j int32
	var at, r, s, au, av, aw, t, u, J, K, ax, ay, az, L, v, aA int32
	var aB, aC, d, N, w, x, O, P, aD, Q, aE, R, S, k, aF, y int32
	var z, aG, aH, aI, A, B, T, U, aJ, aK, aL, V, C, aM, aN, aO int32
	var e, W, X, Y, aP, Z, aQ, aa, ab, l, aR, aS, ac, aT, aU, f int32
	var D, aV, aW, E, ad, b, ae, af, ag, ah, ai, g, F, aj, ak, n int32
	var al, h int32
	var aX float64
	am = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if am != 20216096 {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	G = -1
	i = 40
	an = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(an) < uint32(i) {
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ao-H {
		c = H
		goto h
	}
r:
	ap = Fn2996(m, l0, 1, i)
	a = m.M
	if 0 <= ap {
		goto s
	}
	I = -1
t:
	if I == -1 {
		h = G
		goto a
	}
	if o < 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	at = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if at != 20216096 {
		goto u
	}
	r = *(*int32)(unsafe.Add(a, uint32(j+8)))
	s = -1
	au = Fn3002(m, l0, 40)
	a = m.M
	if au == s {
		d = s
		goto b
	}
	if r < 1 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(j+16)))
	aw = Fn3646(m, l0, av)
	a = m.M
	if aw < 0 {
		d = s
		goto b
	}
	if r == 1 {
		goto v
	}
	t = -1
	u = j + 20
	J = r + t
w:
	K = -1
	ax = Fn3010(m, l0, 17053331, K)
	a = m.M
	if ax == K {
		d = t
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	az = Fn3646(m, l0, ay)
	a = m.M
	if az < 0 {
		d = t
		goto b
	}
	L = J + -1
	if L == 0 {
		goto e
	}
	u = u + 4
	J = L
	goto w
a:
	return h
q:
	b = Fn2153(m, l1)
	a = m.M
	if b != 0 {
		goto x
	}
	al = -1
y:
	h = al
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch ar + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(p+c<<2))) = i
	q = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = q + 1
	I = 0
	goto t
s:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = aq
	goto h
A:
	*(*uint16)(unsafe.Add(a, uint32(p+c<<1))) = uint16(i)
	q = c
	goto i
z:
	*(*uint8)(unsafe.Add(a, uint32(p+c))) = uint8(i)
	as = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = as
	goto i
d:
	l = 41
	aR = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aR) < uint32(l) {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ac = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < aS-ac {
		f = ac
		goto j
	}
B:
	aT = Fn2996(m, l0, 1, l)
	a = m.M
	if 0 <= aT {
		goto C
	}
	ad = -1
D:
	return ad
k:
	if N < 0 {
		h = G
		goto a
	}
	if o == 1 {
		goto E
	}
	w = -1
	x = l1 + 20
	O = o + w
F:
	P = 17053331
	aD = Fn12685(m, P)
	a = m.M
	Q = l0 + 20
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = 0
	S = Fn3124(m, l0, P, aD, 1, R, R)
	a = m.M
	if -1 < S {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE
G:
	if S == -1 {
		h = w
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	aF = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if aF != 20216096 {
		goto H
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+8)))
	z = -1
	aG = Fn3002(m, l0, 40)
	a = m.M
	if aG == z {
		e = z
		goto c
	}
	if y < 1 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k+16)))
	aI = Fn3646(m, l0, aH)
	a = m.M
	if aI < 0 {
		e = z
		goto c
	}
	if y == 1 {
		goto I
	}
	A = -1
	B = k + 20
	T = y + A
J:
	U = -1
	aJ = Fn3010(m, l0, 17053331, U)
	a = m.M
	if aJ == U {
		e = A
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	aL = Fn3646(m, l0, aK)
	a = m.M
	if aL < 0 {
		e = A
		goto c
	}
	V = T + -1
	if V == 0 {
		goto f
	}
	B = B + 4
	T = V
	goto J
b:
	N = d
	goto k
u:
	aC = Fn3648(m, l0, j)
	a = m.M
	d = aC
	goto b
e:
	aB = Fn3002(m, l0, 41)
	a = m.M
	N = aB
	goto k
v:
	v = -1
	aA = Fn3010(m, l0, 17022562, v)
	a = m.M
	if aA == v {
		d = v
		goto b
	}
	goto e
E:
	Y = 17022562
	aP = Fn12685(m, Y)
	a = m.M
	Z = l0 + 20
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = 0
	ab = Fn3124(m, l0, Y, aP, 1, aa, aa)
	a = m.M
	if -1 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
K:
	if ab == -1 {
		h = -1
		goto a
	}
	goto d
l:
	if W < 0 {
		h = w
		goto a
	}
	X = O + -1
	if X == 0 {
		goto d
	}
	x = x + 4
	O = X
	goto F
c:
	W = e
	goto l
H:
	aO = Fn3648(m, l0, k)
	a = m.M
	e = aO
	goto c
f:
	aN = Fn3002(m, l0, 41)
	a = m.M
	W = aN
	goto l
I:
	C = -1
	aM = Fn3010(m, l0, 17022562, C)
	a = m.M
	if aM == C {
		e = C
		goto c
	}
	goto f
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aV + -1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+f<<2))) = l
	E = f
m:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = E + 1
	ad = 0
	goto D
C:
	aU = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = aU
	goto j
M:
	*(*uint16)(unsafe.Add(a, uint32(D+f<<1))) = uint16(l)
	E = f
	goto m
L:
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(l)
	aW = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = aW
	goto m
x:
	ae = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ae != 20182860 {
		goto N
	}
	aX = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	if base.F64_eq(base.F64_abs(aX), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	g = b
o:
	F = Fn3004(m, l0, g)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		n = F
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		n = F
		goto g
	}
	Fn2144(m, g)
	a = m.M
	n = F
g:
	al = n
	goto y
n:
	af = -1
	ag = Fn3184(m, b, 20291696, 20275676, af)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	if ai != 0 {
		goto p
	}
	Fn2144(m, b)
	a = m.M
p:
	if ag == 0 {
		n = af
		goto g
	}
	g = ag
	goto o
N:
	if ae == 20158236 {
		goto n
	}
	g = b
	goto o
}
func Fn3723(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, v, w, x, h, y, i, j, z, f, k, e, l int32
	var n, c, o, p, q, A, r, B, C, D, s, g, E, F, G int32
	_ = E
	t = m.G0
	b = t - 112
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if uint32(b) < uint32(u) {
		B = *(*int32)(unsafe.Add(a, uint32(l0+784)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		C = base.I32_div_s(B-b, int32(1024))
		*(*int32)(unsafe.Add(a, uint32(b))) = C
		D = m.G0
		s = 16
		g = D - s
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
		E = Fn12661(m, b+32, 80, 16857148, b)
		a = m.M
		m.G0 = g + s
		F = *(*int32)(unsafe.Add(a, _consts[92]))
		G = Fn12625(m, F)
		a = m.M
		Fn4723(m, G, 1, 16893317, b+32, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = l0 + 44
		v = *(*int32)(unsafe.Add(a, uint32(d)))
		if v != 0 {
			r = 0
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = 1
			w = *(*int32)(unsafe.Add(a, uint32(l0+784)))
			*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
			x = base.I32_div_s(w-b, int32(1024))
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
			h = 0
			y = *(*int32)(unsafe.Add(a, _consts[17]))
			i = 16
			j = b + i
			z = m.G0
			f = z - i
			m.G0 = f
			k = l0 + 88
			e = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = h
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
			if e == h {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = n
					if n != 0 {
					} else {
						Fn2144(m, e)
						a = m.M
					}
				}
			}
			c = Fn3064(m, 16857192, j)
			a = m.M
			if c == 0 {
			} else {
				Fn4107(m, l0, y, c)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = p
					if p != 0 {
					} else {
						Fn2144(m, c)
						a = m.M
					}
				}
			}
			m.G0 = f + 16
			q = -1
			A = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = A + q
			r = q
		}
		m.G0 = b + 112
		return r
	}
}
func Fn3757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, y, O, q, P, g, r, A, b, B, C, h, Q, R, S, s int32
	var T, i, t, D, c, E, F, j, z, U, u, V, k, v, G, d int32
	var H, I, l, W, X, Y, w, Z, n, x, J, e, K, L, o, N int32
	var aa, ab, f, ac, ad int32
	_, _, _, _ = P, T, V, Z
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	switch l1 {
	case 0, 1:
		goto o
	case 2, 3:
		goto p
	default:
	}
	ac = *(*int32)(unsafe.Add(a, _consts[92]))
	ad = Fn12625(m, ac)
	a = m.M
	Fn4723(m, ad, 1, 16788754, 16943250, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return f
g:
	aa = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+136)))
	f = base.B2i32(ab != 0)
	goto a
p:
	z = 0
	U = m.G0
	u = U - 16
	m.G0 = u
	V = Fn2629(m, p, 20278060, u+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if k == 1 {
		goto h
	}
	if k&1 == 0 {
		goto q
	}
	v = k & -2
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < G {
		d = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	d = v
i:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		l = d
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		l = d
		goto b
	}
	Fn2144(m, d)
	a = m.M
	l = d
b:
	m.G0 = u + 16
	if l == 0 {
		f = z
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+136)))
	if X == 0 {
		f = z
		goto a
	}
	Y = m.G0
	w = Y - 16
	m.G0 = w
	Z = Fn2629(m, p, 20278120, w+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if n == 1 {
		goto c
	}
	if n&1 == 0 {
		goto r
	}
	x = n & -2
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < J {
		e = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	e = x
j:
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		o = e
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	if L != 0 {
		o = e
		goto d
	}
	Fn2144(m, e)
	a = m.M
	o = e
d:
	m.G0 = w + 16
	if o == 0 {
		f = z
		goto a
	}
	N = o
	goto g
o:
	y = 0
	O = m.G0
	q = O - 16
	m.G0 = q
	P = Fn2629(m, p, 20276728, q+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if g == 1 {
		goto k
	}
	if g&1 == 0 {
		goto s
	}
	r = g & -2
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		b = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
	b = r
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		h = b
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		h = b
		goto e
	}
	Fn2144(m, b)
	a = m.M
	h = b
e:
	m.G0 = q + 16
	if h == 0 {
		f = y
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+136)))
	if R == 0 {
		f = y
		goto a
	}
	S = m.G0
	s = S - 16
	m.G0 = s
	T = Fn2629(m, p, 20276760, s+12)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if i == 1 {
		goto m
	}
	if i&1 == 0 {
		goto t
	}
	t = i & -2
	D = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < D {
		c = t
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = D + 1
	c = t
n:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		j = c
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		j = c
		goto f
	}
	Fn2144(m, c)
	a = m.M
	j = c
f:
	m.G0 = s + 16
	if j != 0 {
		N = j
		goto g
	}
	f = y
	goto a
k:
	h = 0
	goto e
s:
	if g != 0 {
		b = g
		goto l
	}
	goto k
m:
	j = 0
	goto f
t:
	if i != 0 {
		c = i
		goto n
	}
	goto m
h:
	l = 0
	goto b
q:
	if k != 0 {
		d = k
		goto i
	}
	goto h
c:
	o = 0
	goto d
r:
	if n != 0 {
		e = n
		goto j
	}
	goto c
	goto c
}
func Fn3759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, e, f, r, g, s, t, u, v, h, b, w, i, c, x, y int32
	var z, j, d, k, l, n, o, p, A, B, C, D int32
	_ = B
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q & -2
	f = *(*int32)(unsafe.Add(a, uint32(e+112)))
	if f == 0 {
		goto c
	}
	g = f + 16
d:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g+15))))
	if s == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e+27))))
	if t&2 != 0 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = v + 88
	b = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	w = m.G0
	i = 16
	c = w - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	x = Fn4500(m, l2, l0, 15, l1, l2, 3, c)
	a = m.M
	m.G0 = c + i
	if x != 0 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	j = z + 88
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	if d == y {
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
	Fn2144(m, d)
	a = m.M
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = r + 114036
	goto d
a:
	return
e:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[93]))
	if p == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[94]))
	B = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, A)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+24)))
	m.T0[D].(func(*base.Module, int32))(m, b)
	a = m.M
	goto a
}
func Fn3780(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, F, G, H, d, n, I, f, J, o, p, q, K, L, r, b int32
	var N, O, P, s, g, Q, t, j, u, h, k, v, w, x, y, z int32
	var R, S, i, A, B, C, D, E, T, U, l, V, W, c int32
	_, _, _, _ = J, O, Q, U
	e = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = *(*int32)(unsafe.Add(a, uint32(F+3704)))
	if base.B2i32(G != e) == 0 {
		c = e
		goto a
	}
	H = m.G0
	d = H - 16
	m.G0 = d
	n = 20198636
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = Fn4346(m, I)
	a = m.M
	if f == n {
		b = n
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	J = Fn508(m, f, 20279776, d+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if q != 0 {
		b = q
		goto c
	}
	K = Fn4117(m)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if K != 0 {
		goto i
	}
	r = 20198636
j:
	b = r
c:
	m.G0 = d + 16
	if b == 0 {
		goto k
	}
	if b != 20198636 {
		goto l
	}
k:
	N = Fn4117(m)
	a = m.M
	if N != 0 {
		h = -1
		goto b
	}
	O = Fn4146(m, 20279776)
	a = m.M
	k = -1
e:
	if -1 < k {
		goto m
	}
	if b == 0 {
		c = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[93]))
	if y != 0 {
		D = x
		E = y
		goto f
	}
	l = x
g:
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+24)))
	m.T0[W].(func(*base.Module, int32))(m, b)
	a = m.M
	c = l
a:
	return c
f:
	T = *(*int32)(unsafe.Add(a, _consts[94]))
	U = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, T)
	a = m.M
	l = D
	goto g
m:
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z == 20198044 {
		goto h
	}
	R = Fn2627(m, z, 20198044)
	a = m.M
	if R != 0 {
		goto h
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	i = 0
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = i
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		c = i
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[93]))
	if C == 0 {
		l = i
		goto g
	}
	D = i
	E = C
	goto f
i:
	r = L
	goto j
b:
	k = h
	goto e
l:
	P = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if P == 20198044 {
		k = 0
		goto e
	}
	s = -1
	g = Fn3052(m, 16923571)
	a = m.M
	if g == 0 {
		h = s
		goto b
	}
	Q = Fn4145(m, g, 20279776, 0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = s
		goto b
	}
	j = -1
	u = t + j
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		h = j
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = j
	goto b
h:
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	i = S
	goto n
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, f, t, b, j, u, g, c, v, k, l, w, x, y, d, n int32
	var o, p, z, e, q, r, A, s, h int32
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	if t != 1 {
		h = i
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j < 1 {
		h = i
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = u
	c = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if v != l0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
g:
	l = c + 1
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&2 != 0 {
		goto h
	}
	Fn4147(m, 16960581, 1095)
	a = m.M
	e = -1
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, l0)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	Fn1819(m, A)
	a = m.M
	return e
b:
	return h
i:
	h = 0
	goto b
f:
	s = c + 1
	if j != s {
		g = g + 4
		c = s
		goto e
	}
	goto i
h:
	if b != 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	d = Fn1569(m, b, 0, y)
	a = m.M
	if d != 0 {
		goto k
	}
	e = -1
	goto a
d:
	e = n
	goto a
j:
	z = Fn1574(m, b, c, l, 0)
	a = m.M
	e = z
	goto a
k:
	n = Fn1574(m, b, c, l, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	e = n
	goto a
}
func Fn3828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, i, j, k, r, l, s, t, b, n, h, o, u, c, v, w int32
	var p, d, q, e, f, x, y int32
	_, _, _ = t, w, y
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l1 < i {
		goto c
	}
	j = l1
d:
	k = j + i
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = Fn2363(m, k, r)
	a = m.M
	if l != 0 {
		e = l
		f = k
		goto a
	}
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	t = Fn1132(m, s)
	a = m.M
	return -1
e:
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = Fn1132(m, x)
	a = m.M
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = f
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l1 < b {
		e = g
		f = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = n * b
	o = b << 1
	if l1 < o {
		c = o
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = u + l1
f:
	if -1 < h {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = Fn1132(m, v)
	a = m.M
	return -1
c:
	j = 0
	goto d
g:
	p = c * n
	d = Fn2364(m, g, p)
	a = m.M
	if d == 0 {
		goto e
	}
	q = p - h
	if q == 0 {
		e = d
		f = c
		goto a
	}
	base.MemoryFill(m, d+h, int32(0), q)
	e = d
	f = c
	goto a
}
func Fn3840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, x, b, T, U, V, y, W, l, f, z, X, A, c, B, n int32
	var Y, Z, C, aa, D, E, g, o, ab, p, h, q, F, ac, d, G int32
	var r, ad, ae, H, af, I, J, i, s, ag, t, j, K, ah, L, e int32
	var N, u, ai, aj, O, ak, P, Q, k, v, R, w int32
	var al, am, an, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	S = m.G0
	x = 48
	b = S - x
	m.G0 = b
	T = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+52))))
	y = 3
	if V&y != y {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(W+28)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	f = -1
	z = b + 32
	X = m.G0
	A = 16
	c = X - A
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	B = l + 8
	an = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	n = l + A
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = Fn3828(m, c, Y+1)
	a = m.M
	if Z == f {
		o = f
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(l+12))) = aa
	D = *(*int32)(unsafe.Add(a, uint32(n)))
	E = D + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if E == 0 {
		o = f
		goto a
	}
	g = C + D*44
	*(*int32)(unsafe.Add(a, uint32(g))) = 51
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 4
	ao = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(g+8))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(g+16))) = ap
	o = 0
a:
	m.G0 = c + 16
	if o == -1 {
		w = f
		goto b
	}
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	p = *(*int32)(unsafe.Add(a, uint32(ab+28)))
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	h = -1
	q = 16
	F = b + q
	ac = m.G0
	d = ac - q
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	G = p + 8
	as = *(*int64)(unsafe.Add(a, uint32(G)))
	*(*int64)(unsafe.Add(a, uint32(d))) = as
	r = p + q
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	ae = Fn3828(m, d, ad+1)
	a = m.M
	if ae == h {
		s = h
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(p+12))) = af
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = I + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = J
	if J == 0 {
		s = h
		goto c
	}
	i = H + I*44
	*(*int32)(unsafe.Add(a, uint32(i))) = 119
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
	at = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = at
	au = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = au
	s = 0
c:
	m.G0 = d + 16
	if s == -1 {
		w = h
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	t = *(*int32)(unsafe.Add(a, uint32(ag+28)))
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	j = -1
	K = 1
	ah = m.G0
	L = 16
	e = ah - L
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	N = t + 8
	ax = *(*int64)(unsafe.Add(a, uint32(N)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ax
	u = t + L
	ai = *(*int32)(unsafe.Add(a, uint32(u)))
	aj = Fn3828(m, e, ai+K)
	a = m.M
	if aj == j {
		v = j
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(t+12))) = ak
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = P + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	if Q == 0 {
		v = j
		goto d
	}
	k = O + P*44
	*(*int32)(unsafe.Add(a, uint32(k))) = 128
	*(*int32)(unsafe.Add(a, uint32(k+4))) = K
	ay = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(k+8))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(k+16))) = az
	v = 0
d:
	m.G0 = e + 16
	if v == -1 {
		goto f
	}
	R = 0
g:
	w = R
b:
	m.G0 = b + 48
	return w
f:
	R = j
	goto g
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, n, g, h, o, d, x, y, z, p, A, B, i, e, C int32
	var q, c, r, j, D, E, s, F, t, u, f, k, v, l int32
	var G, H, I, J, K int64
	w = m.G0
	b = w - 32
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	n = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g+-1 < n {
		l = n
		goto a
	}
	h = g<<2 + l1 + 4
	o = g
d:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	y = *(*int32)(unsafe.Add(a, uint32(d+32)))
	z = *(*int32)(unsafe.Add(a, uint32(d+20)))
	p = 28
	A = *(*int32)(unsafe.Add(a, uint32(d+p)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(B+p)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	e = -1
	C = m.G0
	q = 16
	c = C - q
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	r = i + 8
	I = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	j = i + q
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	E = Fn3828(m, c, D+1)
	a = m.M
	if E == e {
		k = e
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = F
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u == 0 {
		k = e
		goto b
	}
	f = s + t*44
	*(*int32)(unsafe.Add(a, uint32(f))) = 50
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 0
	J = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = K
	k = 0
b:
	m.G0 = c + 16
	if k == -1 {
		l = e
		goto a
	}
	v = o + -1
	if 1 <= v {
		h = h + -4
		o = v
		goto d
	}
c:
	l = 0
a:
	m.G0 = b + 32
	return l
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, b, H, j, I, k, g, t, l, u, J, c, v, n, K, L int32
	var w, N, x, y, h, o, p, z, q, A, O, P, Q, R, S, T int32
	var U, i, V, W, r, X, d, e, B, C, D, Y, Z, E, s, F int32
	var f int32
	var aa, ab, ac, ad, ae, af, ag, ah, ai int64
	G = m.G0
	b = G - 32
	m.G0 = b
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(H+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	k = *(*int32)(unsafe.Add(a, uint32(I+28)))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	g = -1
	t = 1
	l = 16
	u = b + l
	J = m.G0
	c = J - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	v = k + 8
	ac = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ac
	n = k + l
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	L = Fn3828(m, c, K+t)
	a = m.M
	if L == g {
		o = g
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(k+12))) = N
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = x + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	if y == 0 {
		o = g
		goto b
	}
	h = w + x*44
	*(*int32)(unsafe.Add(a, uint32(h))) = 116
	*(*int32)(unsafe.Add(a, uint32(h+4))) = j + t
	ad = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h+8))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h+16))) = ae
	o = 0
b:
	m.G0 = c + 16
	if o == -1 {
		f = g
		goto a
	}
	if 0 <= j+-1 {
		goto f
	}
	f = 0
a:
	m.G0 = b + 32
	return f
f:
	p = j
g:
	z = -1
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	A = p + z
	O = *(*int32)(unsafe.Add(a, uint32(q+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&2 != 0 {
		goto h
	}
	Fn4147(m, 16960581, 415)
	a = m.M
	i = 0
c:
	if i == 0 {
		f = z
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	W = *(*int32)(unsafe.Add(a, uint32(V+736)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	r = -1
	X = m.G0
	d = X - 16
	m.G0 = d
	e = Fn3940(m, l0, i)
	a = m.M
	if e == 0 {
		s = r
		goto d
	}
	B = Fn3914(m, W, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	if B < 0 {
		s = r
		goto d
	}
	Y = Fn3941(m, l0)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ai
	Z = Fn4542(m, Y, 266, B<<0|0, d)
	a = m.M
	if Z == -1 {
		goto i
	}
	E = 0
j:
	s = E
d:
	m.G0 = d + 16
	if s == -1 {
		f = r
		goto a
	}
	F = p + -1
	if 1 <= F {
		p = F
		goto g
	}
	f = 0
	goto a
h:
	Q = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if !(uint32(A) < uint32(Q)) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[89]))
		Fn4111(m, S, 20275600)
		a = m.M
		i = R
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+12)))
	U = *(*int32)(unsafe.Add(a, uint32(T+A<<2)))
	i = U
	goto c
i:
	E = -1
	goto j
}
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var r, b, i, j, e, f, s, g, d, t, u, v, k, w, x, l int32
	var n, o, c, p, q, y, h int32
	var z, A, B, C int64
	r = m.G0
	b = r - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	j = i + 36
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e < 21 {
		*(*int32)(unsafe.Add(a, uint32(j))) = e + 1
		o = 5
		c = i + e<<(uint(o)%32)
		*(*int32)(unsafe.Add(a, uint32(c+52))) = l3
		*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
		B = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(c+56))) = B
		C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(c+64))) = C
		*(*int32)(unsafe.Add(a, uint32(c+76))) = l5
		*(*int32)(unsafe.Add(a, uint32(c+72))) = l4
		p = 0
		if l2 != o {
			h = p
		} else {
			q = l0 + 60
			y = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
			h = p
		}
	} else {
		z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		f = 0
		s = m.G0
		g = s - 16
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
		d = Fn3064(m, 16838014, f)
		a = m.M
		if d == f {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(l0)))
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			v = *(*int32)(unsafe.Add(a, uint32(b)+8))
			k = 1
			w = *(*int32)(unsafe.Add(a, uint32(b)+4))
			x = *(*int32)(unsafe.Add(a, uint32(b)+12))
			Fn4161(m, d, t, u, v+k, w, x+k)
			a = m.M
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = n
				if n != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
		m.G0 = g + 16
		h = -1
	}
	m.G0 = b + 16
	return h
}
func Fn3955(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, d, l, f, g, B, C, n, c, o, p, q, D, r, s int32
	var t, u, v, j, w, E, x, F, e, G, H, I, h, J, K, L int32
	var k, N, y, i, z, O, P int32
	A = m.G0
	b = A - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < d {
		goto e
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	e = 0
a:
	if e == 0 {
		goto b
	}
	G = Fn1785(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if G == 0 {
		goto b
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = m.G0
	h = I - 16
	m.G0 = h
	J = Fn1653(m, H, h+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, L, 16900847)
	a = m.M
g:
	m.G0 = h + 16
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if N != 20216096 {
		i = k
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	i = y
h:
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(O+J<<2))) = i
	P = Fn1785(m, l0, b+4, b+12, b+8, 0)
	a = m.M
	if P != 0 {
		goto f
	}
b:
	m.G0 = b + 16
	return e
e:
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	if g == l {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = C + -1
	Fn2197(m, g)
	a = m.M
	c = g
k:
	if d != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
m:
	s = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = c + -4
	E = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | E&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = d
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d
	x = s + 3824
	F = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	e = c
	goto a
c:
	e = r
	goto a
j:
	n = Fn4220(m, 20187664)
	a = m.M
	if n == 0 {
		r = l
		goto c
	}
	c = n
	goto k
l:
	o = Fn2363(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = o
	if o != 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto d
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	D = Fn4137(m)
	a = m.M
	r = D
	goto c
}
func Fn3980(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, d, J, g, K, L, N, h, t, O, P, w, Q, c, x, R int32
	var i, y, z, j, S, T, U, b, V, k, W, X, Y, e, Z, A int32
	var B, l, aa, ab, n, ac, ad, ae, f, af, C, D, o, ag, u, E int32
	var ah, F, ai, p, aj, ak, q, G, H, r, al, am, v int32
	var s int64
	I = m.G0
	d = I - 16
	m.G0 = d
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if J != 0 {
		goto l
	}
	g = 43
m:
	if -1 < g {
		goto n
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, L, 16908126)
	a = m.M
	b = K
b:
	if b != 0 {
		goto o
	}
	v = 0
g:
	m.G0 = d + 16
	return v
o:
	V = Fn3006(m, b, 16999232, 17)
	a = m.M
	if V < 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k != 0 {
		goto p
	}
	W = Fn3006(m, b, 16998968, 6)
	a = m.M
	l = W
c:
	if l < 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa == 0 {
		goto q
	}
	ab = Fn3006(m, b, 16999216, 9)
	a = m.M
	if ab < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != 0 {
		goto r
	}
	ac = Fn3006(m, b, 16998968, 6)
	a = m.M
	o = ac
d:
	if o < 0 {
		goto a
	}
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	ag = m.G0
	u = ag - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	E = b + 20
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	F = Fn3065(m, b, 16998128, d)
	a = m.M
	if -1 < F {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah
s:
	m.G0 = u + 16
	if F < 0 {
		goto a
	}
	ai = Fn3011(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	if aj != 0 {
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98]))) = b
u:
	v = ai
	goto g
l:
	g = 53
	goto m
n:
	N = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
	if t == N {
		goto v
	}
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99]))) = P + -1
	c = t
w:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if g == x {
		goto h
	}
	R = Fn2996(m, c, g, 127)
	a = m.M
	if -1 < R {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, i)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if S != 0 {
		goto x
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98]))) = c
	b = 0
	goto b
v:
	w = Fn2362(m, 36)
	a = m.M
	if w != 0 {
		c = w
		goto w
	}
	Q = Fn4137(m)
	a = m.M
	b = Q
	goto b
h:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(U)
	b = c
	goto b
x:
	Fn2365(m, c)
	a = m.M
	b = 0
	goto b
a:
	if b == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, q)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99])))
	if al != 0 {
		goto y
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98]))) = b
z:
	v = 0
	goto g
p:
	X = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if X == 20189268 {
		Y = Fn1684(m, b, k, 10, 0)
		a = m.M
		l = Y
		goto c
	}
	e = Fn2153(m, k)
	a = m.M
	if e == 0 {
		l = -1
		goto c
	}
	Z = Fn3003(m, b, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto j
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto j
	}
	Fn2144(m, e)
	a = m.M
j:
	l = Z
	goto c
r:
	ad = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ad == 20189268 {
		ae = Fn1684(m, b, n, 10, 0)
		a = m.M
		o = ae
		goto d
	}
	f = Fn2153(m, n)
	a = m.M
	if f == 0 {
		o = -1
		goto d
	}
	af = Fn3003(m, b, f)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto k
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto k
	}
	Fn2144(m, f)
	a = m.M
k:
	o = af
	goto d
t:
	Fn2365(m, b)
	a = m.M
	goto u
i:
	goto z
y:
	Fn2365(m, b)
	a = m.M
	goto i
}
func Fn3985(m *base.Module, l0 int32) {
	a := m.M
	var g, e, h, f, v, i, j, w, x, y, k, z, A, l, b, n int32
	var o, p, c, q, r, s, d, t, u, B, C int32
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		v = *(*int32)(unsafe.Add(a, uint32(f)))
		i = v & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		w = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = w&3 | i
		x = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = x
		y = *(*int32)(unsafe.Add(a, _consts[16]))
		k = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = A & 1
	}
	l = l0 + 8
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+160)))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn4221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, O, P, Q, R, b, c, p, S, T, U, q, r, s, t, g int32
	var u, V, v, W, w, x, h, i, X, Y, Z, aa, d, e, y, ab int32
	var ac, ad, z, A, B, C, j, D, ae, E, af, F, G, k, H, l int32
	var f, I, ag, J, K, ah, ai, L, aj, n, ak, al int32
	var N int64
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(l0) <= uint32(l1^2147483647) {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if Q == O {
		goto e
	}
	R = 0
	b = *(*int32)(unsafe.Add(a, _consts[16]))
	c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100])))
	if c == R {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 20309452
	p = c + 8
	S = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = S
	T = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = T
	U = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = U + -1
	Fn2197(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[16]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	u = c + -4
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | V&3
	v = q + 3824
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	h = c
b:
	Fn4100(m, o, h)
	a = m.M
	return 0
d:
	i = Fn2372(m, l1+l0)
	a = m.M
	if i != 0 {
		goto g
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	if Z == X {
		goto h
	}
	aa = 0
	d = *(*int32)(unsafe.Add(a, _consts[16]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100])))
	if e == aa {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 20309452
	y = e + 8
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = ab
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101]))) = ad + -1
	Fn2197(m, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	D = e + -4
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | ae&3
	E = z + 3824
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	k = e
c:
	Fn4100(m, o, k)
	a = m.M
	return 0
e:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = b + 114812
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if 1073741823 < x {
		h = w
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = x + 1
	h = w
	goto b
g:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = N
	H = i + l1
	*(*int64)(unsafe.Add(a, uint32(H+-8))) = N
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(l+8)))
	I = f + 3752
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ag + 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	K = *(*int32)(unsafe.Add(a, uint32(f+3748)))
	if J <= K {
		goto a
	}
	if K == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+3732)))
	if ah == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f+3808)))
	if ai != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if L == 0 {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L+4)))
	if aj != 0 {
		goto a
	}
j:
	n = l + 12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ak&16 != 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = al | 16
a:
	return H
h:
	Fn4734(m, 16782654, 16796668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	F = d + 114812
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if 1073741823 < G {
		k = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102]))) = G + 1
	k = F
	goto c
}
func Fn4227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, h, q, b, c, d, e, i, j, r, f, k, s, l, n int32
	var t, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g+85))))
	if p&64 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+164)))
	if h == 0 {
		goto b
	}
	q = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if q == 0 {
		goto a
	}
b:
	b = l0 + -4
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&2 == 0 {
		goto a
	}
	d = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e&1 == 0 {
		goto c
	}
	i = 4
	j = e&-2 + i
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	f = 3
	k = c & -4
	*(*int32)(unsafe.Add(a, uint32(j))) = r&f | k
	*(*int32)(unsafe.Add(a, uint32(k))) = e
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	l = l1 + i
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s&f | n
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	o = t & f
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = o | 4
a:
	return 0
c:
	if 3 < uint32(c) {
		goto a
	}
	o = c
	goto d
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, ad, ae, k, v, af, ag, ah, ai, b, aj, l, w, ak, al, am int32
	var an, c, ao, n, ap, o, aq, D, p, ar, x, e, E, F, G, H int32
	var y, I, J, K, z, L, N, as, g, h, at, q, au, r, av, O int32
	var s, aw, A, f, P, Q, R, S, B, T, U, V, C, W, X, ax int32
	var i, t, Y, d, ay, az, Z, aA, aa, ab, aB, ac, u int32
	_ = az
	j = 0
	ad = *(*int32)(unsafe.Add(a, _consts[103]))
	if ad == j {
		u = j
		goto e
	}
	ae = m.G0
	k = ae - 16
	m.G0 = k
	v = Fn3114(m, l0, k+12)
	a = m.M
	if v != 0 {
		goto h
	}
	b = 0
f:
	m.G0 = k + 16
	aj = m.G0
	l = aj - 16
	m.G0 = l
	w = Fn3114(m, l1, l+12)
	a = m.M
	if w != 0 {
		goto i
	}
	c = 0
g:
	m.G0 = l + 16
	if b == 0 {
		u = j
		goto e
	}
	if c == 0 {
		u = j
		goto e
	}
	if b&3 == 0 {
		e = b
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ao != 0 {
		goto j
	}
	h = b - b
k:
	if c&3 == 0 {
		f = c
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if at != 0 {
		goto l
	}
	t = c - c
m:
	Y = h + t
	d = Fn2358(m, Y+2)
	a = m.M
	if d != 0 {
		goto n
	}
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	az = Fn1132(m, ay)
	a = m.M
	return 0
e:
	return u
h:
	af = Fn12685(m, v)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if af == ag {
		b = v
		goto f
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ai, 16867040)
	a = m.M
	b = ah
	goto f
i:
	ak = Fn12685(m, w)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ak == al {
		c = w
		goto g
	}
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, an, 16867040)
	a = m.M
	c = am
	goto g
n:
	if h == 0 {
		goto o
	}
	base.MemoryCopy(m, d, b, h)
o:
	Z = d + h
	aA = 58
	*(*uint8)(unsafe.Add(a, uint32(Z))) = uint8(aA)
	if t == 0 {
		goto p
	}
	base.MemoryCopy(m, Z+1, c, t)
p:
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(d+(Y+1)))) = uint8(aa)
	ab = *(*int32)(unsafe.Add(a, _consts[103]))
	aB = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	ac = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, ab, d)
	a = m.M
	if l2 == aa {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return ac
c:
	h = g - b
	goto k
a:
	E = e + -5
	F = e + -4
r:
	G = 4
	H = E + G
	y = F + G
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	J = -2139062144
	if (16843008-I|I)&J == J {
		E = H
		F = y
		goto r
	}
	K = H
	z = y
s:
	L = 1
	N = K + L
	as = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if as != 0 {
		K = N
		z = z + L
		goto s
	}
	g = N
	goto c
j:
	n = b + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ap == 0 {
		g = n
		goto c
	}
	o = b + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aq == 0 {
		g = o
		goto c
	}
	D = 3
	p = b + D
	if p&D == 0 {
		e = p
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ar == 0 {
		g = p
		goto c
	}
	x = b + 4
	if x&3 != 0 {
		g = x
		goto c
	}
	e = x
	goto a
d:
	t = i - c
	goto m
b:
	P = f + -5
	Q = f + -4
t:
	R = 4
	S = P + R
	B = Q + R
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	U = -2139062144
	if (16843008-T|T)&U == U {
		P = S
		Q = B
		goto t
	}
	V = S
	C = B
u:
	W = 1
	X = V + W
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if ax != 0 {
		V = X
		C = C + W
		goto u
	}
	i = X
	goto d
l:
	q = c + 1
	if q&3 == 0 {
		f = q
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if au == 0 {
		i = q
		goto d
	}
	r = c + 2
	if r&3 == 0 {
		f = r
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if av == 0 {
		i = r
		goto d
	}
	O = 3
	s = c + O
	if s&O == 0 {
		f = s
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aw == 0 {
		i = s
		goto d
	}
	A = c + 4
	if A&3 != 0 {
		i = A
		goto d
	}
	f = A
	goto b
q:
	Fn2361(m, d)
	a = m.M
	u = ac
	goto e
}
func Fn4382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, R, d, S, k, T, U, V, l, u, W, f, v, w, n, X int32
	var h, x, y, b, z, Y, Z, c, A, o, aa, ab, ac, p, ad, B int32
	var C, e, D, ae, af, E, ag, F, ah, ai, aj, i, q, ak, al, am int32
	var G, H, an, r, I, J, ao, j, ap, aq, ar, as, at, au, K, L int32
	var s, N, O, P, Q, g int32
	_ = aq
	t = 0
	R = m.G0
	d = R - 16
	m.G0 = d
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(S+3848)))
	if k != 0 {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[104]))
	Fn4115(m, l0, U, 16844668)
	a = m.M
	b = T
a:
	m.G0 = d + 16
	if b == 0 {
		g = t
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z == 20198044 {
		goto f
	}
	Y = Fn2627(m, z, 20198044)
	a = m.M
	if Y != 0 {
		goto f
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	c = 0
l:
	A = 20277264
	o = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if o == 20193232 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if aa&536870912 != 0 {
		goto e
	}
	ab = Fn2627(m, o, 20193232)
	a = m.M
	if ab != 0 {
		goto e
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	p = -1
m:
	if p != 0 {
		I = p
		goto n
	}
	ad = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if C == ad {
		goto o
	}
	e = C
p:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < D {
		goto q
	}
	if D == 1 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e+28)))
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	E = af & -2
	ag = *(*int32)(unsafe.Add(a, uint32(E+120)))
	if uint32(E+ag<<1+128) <= uint32(ae) {
		goto g
	}
q:
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if F != 0 {
		e = F
		goto p
	}
o:
	ah = *(*int32)(unsafe.Add(a, uint32(B+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+3844)))
	i = ai
r:
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ak&32 != 0 {
		goto s
	}
	if q == 20193232 {
		goto t
	}
	al = Fn2627(m, q, 20193232)
	a = m.M
	if al == 0 {
		goto u
	}
t:
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, am, 16792923)
	a = m.M
	r = -1
h:
	I = r
n:
	if -1 < I {
		goto v
	}
	J = Fn4110(m, l0)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(ao+3848)))
	if j == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if ap != 20190240 {
		goto x
	}
	aq = Fn1822(m, j, l1, 0)
	a = m.M
	Fn4131(m, J)
	a = m.M
y:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		g = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	s = 0
	if L == s {
		Q = s
		goto i
	}
	g = s
b:
	return g
k:
	V = Fn508(m, k, l1, d+12)
	a = m.M
	if V < 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if u == 20198044 {
		b = l
		goto a
	}
	W = Fn2627(m, u, 20198044)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if W != 0 {
		b = f
		goto a
	}
	if f == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	n = Fn2091(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n == 0 {
		goto c
	}
	X = Fn510(m, k, l1, n)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		b = h
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	b = 0
	goto a
f:
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = Z
	goto l
e:
	ac = Fn1831(m, c, A)
	a = m.M
	p = ac
	goto m
g:
	aj = *(*int32)(unsafe.Add(a, uint32(e+16)))
	i = aj
	goto r
s:
	G = *(*int32)(unsafe.Add(a, _consts[105]))
	if 1073741823 < G {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = G + 1
z:
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = H + 1
A:
	an = Fn1792(m, c, A, i)
	a = m.M
	r = an
	goto h
u:
	Fn4147(m, 16960634, 2799)
	a = m.M
	r = -1
	goto h
i:
	Fn2144(m, b)
	a = m.M
	g = Q
	goto b
v:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
B:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if O <= 1073741823 {
		goto C
	}
	return c
w:
	Fn4734(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ar = Fn512(m, j, l1)
	a = m.M
	if -1 < ar {
		goto j
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[106]))
	au = Fn4121(m, l0, at)
	a = m.M
	if au == as {
		goto j
	}
	Fn4109(m, l0)
	a = m.M
j:
	Fn4131(m, J)
	a = m.M
	goto y
C:
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = c
		goto b
	}
	Q = c
	goto i
}
func Fn4459(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, w, x, h, d, i, j, k int32
	var e, l, f, g, y, z, A, n, o, B, C int32
	_, _, _, _, _ = t, x, z, B, C
	p = m.G0
	b = p - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 1 {
		goto c
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	t = Fn4103(m, s, 16862535, r)
	a = m.M
a:
	m.G0 = b + 32
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if u != 0 {
		goto e
	}
d:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = Fn4103(m, w, 16930169, v)
	a = m.M
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, _consts[107])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if d == 0 {
		f = h
		g = d
		goto b
	}
	if d != h&255 {
		f = h
		g = d
		goto b
	}
	i = c + 1
	j = 16952823
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if e == 0 {
		f = k
		g = e
		goto b
	}
	l = 1
	if e == k&255 {
		i = i + l
		j = j + l
		goto f
	}
	f = k
	g = e
b:
	if g-f&255 == 0 {
		y = *(*int32)(unsafe.Add(a, _consts[4]))
		z = Fn1132(m, y)
		a = m.M
		goto a
	}
	A = 0
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if o != A {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
		B = Fn4103(m, n, 16859251, b+16)
		a = m.M
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	C = Fn4103(m, n, 16859377, b)
	a = m.M
	goto a
}
func Fn4522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, f, n, o, p, d, q, r, s, t, e, g, h, u int32
	var i, v, j, w, x, y, c int32
	_, _ = s, y
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G0
	f = l - 16
	m.G0 = f
	n = Fn1653(m, l1, f+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if o == 0 {
		d = n
	} else {
		p = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, p, 16791302)
		a = m.M
		d = -1
	}
	m.G0 = f + 16
	if d == -1 {
		h = 0
		u = *(*int32)(unsafe.Add(a, _consts[4]))
		i = *(*int32)(unsafe.Add(a, uint32(u+88)))
		if i == h {
			j = h
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(i+4)))
			j = v
		}
		if j == 0 {
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			w = 0
			x = *(*int32)(unsafe.Add(a, _consts[1]))
			y = Fn4103(m, x, 17038325, b)
			a = m.M
			c = w
		} else {
			c = 0
		}
	} else {
		if uint32(d) < 6 {
			t = *(*int32)(unsafe.Add(a, _consts[16]))
			e = *(*int32)(unsafe.Add(a, uint32(t+d<<2)+uint32(_consts[108])))
			if e != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < g {
					c = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
					c = e
				}
			} else {
				c = 20198636
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
			q = 0
			r = *(*int32)(unsafe.Add(a, _consts[1]))
			s = Fn4103(m, r, 17038325, b+16)
			a = m.M
			c = q
		}
	}
	m.G0 = b + 32
	return c
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, e, f, o, p, q, c, r, G, H, I, s, t, u, v, g int32
	var h, J, K, w, b, x, y, z, A, k, B, L, C, N, i, d int32
	var O, P, D, Q, E, l, R, S, n, j int32
	_ = I
	F = m.G0
	e = F - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		q = l1
		goto e
	}
b:
	f = 0
	o = 1
	p = Fn4244(m, l1, l2, f, l3, 20238164, o, o, f, f, e+12)
	a = m.M
	if p == f {
		j = f
		goto a
	}
	q = p
e:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if r == 20237760 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn4103(m, H, 16976585, e)
	a = m.M
	j = G
a:
	m.G0 = e + 16
	return j
f:
	s = l0 + 32
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		d = t
		goto g
	}
	u = 0
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90])))
	if h == v {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[90]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[91]))) = K + -1
	Fn2197(m, h)
	a = m.M
	b = h
i:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | L&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = u
	*(*int32)(unsafe.Add(a, uint32(b+8))) = u
	C = x + 3824
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	i = b
j:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	if i == 0 {
		goto k
	}
	d = i
g:
	if c == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+4)))
	P = *(*int32)(unsafe.Add(a, uint32(O+84)))
	if P&33554432 == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d+16)))
	E = d + 8
	l = *(*int32)(unsafe.Add(a, uint32(E)))
	if Q <= l {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = l + 1
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(R+l<<2))) = c
	n = 0
d:
	if -1 < n {
		j = 20198636
		goto a
	}
k:
	j = 0
	goto a
n:
	i = v
	goto j
h:
	w = Fn4220(m, 20187664)
	a = m.M
	if w == 0 {
		goto n
	}
	b = w
	goto i
c:
	Fn4147(m, 16960581, 569)
	a = m.M
	n = -1
	goto d
m:
	S = Fn1566(m, d, c)
	a = m.M
	n = S
	goto d
}
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, f, i, s, j, k, t, u, v, l, w, N, x, n, o, O int32
	var y, z, P, A, Q, B, R, C, S, T, g, U, c, D, E, V int32
	var F, W, X, b, G, Y, p, Z, aa, ab, q, H, I, ac, d, r int32
	var J, K, h, e int32
	_ = W
	L = m.G0
	f = L - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20198044 {
		goto d
	}
	s = 20198044
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto i
	}
	k = i
j:
	if k != s {
		goto k
	}
	o = 1
e:
	if o != 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, O, 16923486)
	a = m.M
	e = -1
a:
	m.G0 = f + 16
	return e
d:
	if l2 != 0 {
		goto l
	}
	y = -1
	z = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if A == z {
		B = z
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = Q
m:
	if B != 0 {
		e = y
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, R, 16986391)
	a = m.M
	e = y
	goto a
b:
	o = n
	goto e
i:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if v < 1 {
		n = u
		goto b
	}
	l = j + 16
	w = v
n:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == s {
		goto o
	}
	x = w + -1
	if x == 0 {
		n = u
		goto b
	}
	l = l + 4
	w = x
	goto n
p:
	n = 0
	goto b
k:
	t = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if t != 0 {
		k = t
		goto j
	}
	goto p
o:
	o = 1
	goto e
l:
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 20198044 {
		goto f
	}
	S = Fn2627(m, C, 20198044)
	a = m.M
	if S != 0 {
		goto f
	}
	Fn4147(m, 16960855, 833)
	a = m.M
	g = 0
q:
	if g != 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	c = Fn2097(m, l0)
	a = m.M
	if c != 0 {
		goto s
	}
	F = 0
t:
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	W = Fn4103(m, U, 16964383, f)
	a = m.M
	e = -1
	goto a
r:
	X = m.G0
	b = X - 16
	m.G0 = b
	G = Fn3052(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	if G != 0 {
		goto u
	}
	h = -1
c:
	m.G0 = b + 16
	e = h
	goto a
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = T
	goto q
s:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	V = Fn3115(m, c)
	a = m.M
	F = V
	goto t
u:
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3054(m, Y, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if Z&32 != 0 {
		goto v
	}
	if p == 20193232 {
		goto w
	}
	aa = Fn2627(m, p, 20193232)
	a = m.M
	if aa == 0 {
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, ab, 16792923)
	a = m.M
	d = -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < J {
		h = d
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = K
	if K != 0 {
		h = d
		goto c
	}
	Fn2144(m, r)
	a = m.M
	h = d
	goto c
v:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < H {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 1
y:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = I + 1
z:
	ac = Fn1792(m, g, q, l2)
	a = m.M
	d = ac
	goto h
x:
	Fn4147(m, 16960634, 2799)
	a = m.M
	d = -1
	goto h
}
func Fn4661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, o, F, e, p, G, H, q, I, c, J, b, K, r, L, s int32
	var t, f, u, v, g, N, O, P, h, w, x, i, Q, R, y, S int32
	var z, j, A, B, k, T, U, d, l, V, W, X, Y, Z, C, D int32
	var n int64
	_ = X
	E = m.G0
	o = E - 16
	m.G0 = o
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	if p == F {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = H + -1
	c = p
j:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(J)
	b = c
k:
	if b == 0 {
		goto a
	}
	if l0 == 0 {
		goto e
	}
	K = Fn12685(m, l0)
	a = m.M
	r = b + 20
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	s = 0
	t = Fn3124(m, b, l0, K, 1, s, s)
	a = m.M
	if -1 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = L
l:
	if -1 < t {
		goto m
	}
	if b == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	if N != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98]))) = b
a:
	m.G0 = o + 16
	return
i:
	q = Fn2362(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto j
	}
	I = Fn4137(m)
	a = m.M
	b = I
	goto k
e:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l2
	y = b + 20
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn3065(m, b, l1, l2)
	a = m.M
	if -1 < z {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S
o:
	if -1 < z {
		goto p
	}
	if b == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[16]))
	T = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	if T != 0 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98]))) = b
r:
	goto a
m:
	P = Fn3006(m, b, 17053073, 2)
	a = m.M
	if -1 < P {
		goto e
	}
	if b == 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto d
	}
	Fn2144(m, h)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	if Q != 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = b
t:
	goto a
f:
	goto a
n:
	Fn2365(m, b)
	a = m.M
	goto f
h:
	goto t
s:
	Fn2365(m, b)
	a = m.M
	goto h
p:
	d = Fn3011(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	V = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99])))
	if V != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98]))) = b
v:
	if d == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[109]))
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, Z, Y, d)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
	goto a
g:
	goto r
q:
	Fn2365(m, b)
	a = m.M
	goto g
u:
	Fn2365(m, b)
	a = m.M
	goto v
}
func Fn4689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, o, p, q, l, r int32
	var s, t, u, n int64
	b = 16
	c = l1 + b
	*(*int64)(unsafe.Add(a, uint32(c))) = -4294967295
	d = 24
	e = l1 + d
	*(*int64)(unsafe.Add(a, uint32(e))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = 2
	f = 32
	g = l1 + f
	*(*int64)(unsafe.Add(a, uint32(g))) = 4294967295
	h = 4
	i = l1 + h
	*(*int64)(unsafe.Add(a, uint32(i))) = 1
	j = 12
	k = l1 + j
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	s = *(*int64)(unsafe.Add(a, uint32(l2+b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2+d)))
	*(*int64)(unsafe.Add(a, uint32(e))) = t
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l2+j)))
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	u = *(*int64)(unsafe.Add(a, uint32(l2+h)))
	*(*int64)(unsafe.Add(a, uint32(i))) = u
	q = *(*int32)(unsafe.Add(a, uint32(l2+f)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	l = 36
	r = *(*int32)(unsafe.Add(a, uint32(l2+l)))
	*(*int32)(unsafe.Add(a, uint32(l1+l))) = r
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	return
}
func Fn4698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, u, v, l, e, b, n, f, g, o, p int32
	var q, r, s, w, x, y, t int32
	h = 4
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	i = *(*int32)(unsafe.Add(a, uint32(c+h)))
	j = l1 + 7
	d = j & -8
	k = i + d
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(u) < uint32(k) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+12)))
	o = c
	p = i
	q = k
	r = v
b:
	*(*int32)(unsafe.Add(a, uint32(o+4))) = q
	s = r + p
	if s != 0 {
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	x = Fn1132(m, w)
	a = m.M
	return x
c:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if t == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = t
e:
	return s
a:
	l = 8192
	if uint32(j) < uint32(l) {
		goto f
	}
	e = d
g:
	b = Fn2362(m, e+16)
	a = m.M
	if b == 0 {
		goto d
	}
	n = 8
	*(*int32)(unsafe.Add(a, uint32(b+n))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(c+n))) = b
	g = (b+23)&-8 - f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	o = b
	p = g
	q = g + d
	r = f
	goto b
f:
	e = l
	goto g
}
func Fn4871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, b, d, h, i int64
	var e, k, j int32
	f = 9223372036854775807
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	g = c + 9223372036
	if uint64(g) < 18446744073 {
		goto c
	}
	b = c>>63 ^ f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	d = base.I64_extend_i32_s(e)
	if e < 1 {
		goto e
	}
	if d^9223372036854775807 < b {
		i = f
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = b + d
	if uint64(g) < 18446744073 {
		j = 0
		goto f
	}
g:
	k = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, k, 16803517)
	a = m.M
	j = -1
f:
	return j
c:
	b = c * 1000000000
	goto d
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
e:
	if e == 0 {
		goto b
	}
	h = int64(-9223372036854775807 - 1)
	if h-d <= b {
		goto b
	}
	i = h
	goto a
}
func Fn5032(m *base.Module) int32 {
	a := m.M
	var l, D, e, c, n, o, p, q, g, r, E, s, F, b, f, t int32
	var u, G, H, v, I, h, w, x, i, y, J, z, j, K, k, A int32
	var B, C, d int32
	l = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	c = Fn4222(m, 20216096, 296)
	a = m.M
	if c != 0 {
		goto c
	}
	b = 0
d:
	if b == 0 {
		d = l
		goto a
	}
	f = 16
e:
	t = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	u = Fn12685(m, t)
	a = m.M
	if -1 < u {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, H, 16900328)
	a = m.M
	h = G
g:
	if h != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = l
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = 0
	if x == i {
		C = i
		goto b
	}
	d = i
a:
	m.G0 = e + 16
	return d
i:
	base.MemoryFill(m, c+16, int32(0), int32(1184))
	n = *(*int32)(unsafe.Add(a, _consts[16]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = c + -4
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | E&3
	s = n + 3824
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = F + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	b = c
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	goto i
b:
	Fn2144(m, b)
	a = m.M
	d = C
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	J = m.G0
	z = 16
	j = J - z
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = e
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	k = Fn868(m, K, 20214160, 17037674, e)
	a = m.M
	m.G0 = j + z
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = k
		goto a
	}
	C = k
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = h
	y = f + 4
	if y != 1200 {
		f = y
		goto e
	}
	goto j
f:
	v = 0
	I = Fn3050(m, t, u, 1, v, v)
	a = m.M
	h = I
	goto g
}
func Fn5060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, I, s, b, p, J, i, t, K, L, N, O, P, Q, u, R int32
	var c, v, S, T, U, w, x, V, W, X, y, z, A, j, B, C int32
	var k, D, Y, l, n, Z, aa, f, ab, E, o, F, d, ac, G, q int32
	var r, H, g, e int32
	_, _ = ab, ac
	h = 0
	I = m.G0
	s = 16
	b = I - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	J = m.G0
	i = J - s
	m.G0 = i
	if l1 == h {
		goto c
	}
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&t == 0 {
		goto c
	}
	if l2 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+84)))
	if O&536870912 == 0 {
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4235(m, l1+16, P, l2, 0, 16905765, 20427952, i+12)
	a = m.M
	u = Q
g:
	m.G0 = i + 16
	if u == 0 {
		e = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = Fn5021(m, R)
	a = m.M
	if c != -1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if S == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if T == 0 {
		e = h
		goto a
	}
	U = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if x != 0 {
		goto h
	}
	V = Fn4118(m, 0, w)
	a = m.M
	y = V
i:
	if y == 0 {
		e = U
		goto a
	}
	z = 0
	A = p + 88
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z
	if j == z {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto e
	}
	Fn2144(m, j)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		e = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = D + 1
	e = k
a:
	m.G0 = b + 16
	return e
c:
	Fn4147(m, 16961155, 1435)
	a = m.M
	u = 0
	goto g
d:
	if 1024 < uint32(c) {
		goto j
	}
	g = c<<4 + 20252432
b:
	e = g
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(x+4)))
	X = Fn4118(m, W, w)
	a = m.M
	y = X
	goto i
j:
	if 1073741823 < uint32(c) {
		goto k
	}
	Y = 0
	l = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	if n == Y {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30]))) = aa + -1
	Fn2197(m, n)
	a = m.M
	o = n
m:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = c
	F = 8
	*(*int32)(unsafe.Add(a, uint32(o+F))) = F
	g = o
	goto b
k:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	ac = Fn4137(m)
	a = m.M
	g = 0
	goto b
l:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		ab = Fn4137(m)
		a = m.M
		g = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < E {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = E + 1
o:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = G + 1
p:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 16
	q = c
	r = d + 12
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = q & 1073741823
	H = int32(uint32(q) >> 30)
	if H != 0 {
		q = H
		r = r + 4
		goto q
	}
	g = d
	goto b
}
func Fn5168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, q, r, e, f, s, t, u, v, g, h, i, j, w, d, x int32
	var k, l, n, c, b, y, o int32
	_, _, _, _, _ = r, s, w, x, y
	if l1 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[111]))
	q = Fn12481(m, p)
	a = m.M
	if q != 0 {
		goto a
	}
	r = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(f)
	if e == 0 {
		goto f
	}
	s = Fn4595(m, 20248784, -1, 0)
	a = m.M
f:
	t = *(*int32)(unsafe.Add(a, _consts[113]))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[114]))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v+84)))
	h = 0
	i = Fn4337(m, u, l0+(g<<17>>31-base.B2i32(g&24 != h))<<3)
	a = m.M
	if i == h {
		goto b
	}
	j = Fn5172(m)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = j
b:
	w = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	x = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	k = d
h:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(k)
	if d == 1 {
		goto a
	}
	l = 20248784
	n = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if n&1 == 0 {
		goto c
	}
	c = n
i:
	if c&2 == 0 {
		goto j
	}
	Fn4674(m, l, 1904, l)
	a = m.M
a:
	return 0
d:
	f = e
	goto e
g:
	k = 0
	goto h
c:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	y = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	o = b
m:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(o)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	o = 0
	goto m
}
func Fn5189(m *base.Module) int32 {
	a := m.M
	var u, c, v, i, k, w, x, f, y, l, z, A, n, o, p, e int32
	var d, B, q, r, s, t, j, C, b, g, D, E, F, h int32
	_, _, _, _, _ = v, w, x, y, B
	u = m.G0
	c = u - 16
	m.G0 = c
	v = 5744
	i = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if i != 0 {
		goto d
	}
	k = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(k)
	if i == 0 {
		goto f
	}
	w = Fn4595(m, 20248784, -1, 0)
	a = m.M
f:
	x = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	y = base.B2i32(f == 1)
	if f == 1 {
		goto g
	}
	l = f
h:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(l)
	z = *(*int32)(unsafe.Add(a, _consts[115]))
	A = *(*int32)(unsafe.Add(a, _consts[116]))
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	if f == 1 {
		goto b
	}
	o = 20248784
	p = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	if p&1 == 0 {
		goto c
	}
	e = p
i:
	if e&2 == 0 {
		goto j
	}
	Fn4674(m, o, 1904, o)
	a = m.M
b:
	if n != 0 {
		goto k
	}
	r = 0
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	if n != 0 {
		goto m
	}
	s = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 16888407
	j = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	g = Fn4648(m, t, j)
	a = m.M
	if g < j {
		h = j
		goto a
	}
	if g != 0 {
		goto o
	}
	h = 20198636
a:
	m.G0 = b + 16
	m.G0 = c + 16
	return h
d:
	k = i
	goto e
g:
	l = 0
	goto h
c:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto c
j:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[112])))
	B = base.B2i32(d == e&255)
	if d == e&255 {
		goto q
	}
	q = d
r:
	*(*uint8)(unsafe.Add(a, _consts[112])) = uint8(q)
	if d == e&255 {
		goto b
	}
	if d&1 != 0 {
		e = d
		goto i
	}
	goto p
q:
	q = 0
	goto r
k:
	r = z
	goto l
m:
	s = A
	goto n
o:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if g == 1 {
		E = Fn4649(m, b+8, b+4)
		a = m.M
		h = E
		goto a
	}
	F = Fn4650(m, b+8, b+4, 0, g)
	a = m.M
	h = F
	goto a
}
func Fn5211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, q, j, d, k, r, b, e, f, s, l, n, t, o, u int32
	var g, p, h int32
	i = l1 & 3
	if i == 0 {
		d = l0
		goto c
	}
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(i<<2)+uint32(_consts[117])))
	j = Fn5203(m, l0, q, c)
	a = m.M
	if j == c {
		h = c
		goto a
	}
	d = j
c:
	k = l1 >> 2
	if k != 0 {
		goto d
	}
	return d
a:
	return h
d:
	r = *(*int32)(unsafe.Add(a, _consts[16]))
	b = d
	e = k
	f = r + 6160
e:
	if e&1 != 0 {
		goto f
	}
	g = b
g:
	p = e >> 1
	if p != 0 {
		b = g
		e = p
		f = f + 4
		goto e
	}
	h = g
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	l = Fn5205(m, b, s)
	a = m.M
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n < 8 {
		goto h
	}
	Fn2365(m, b)
	a = m.M
b:
	if l != 0 {
		g = l
		goto g
	}
	h = 0
	goto a
h:
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	o = t + n<<2
	u = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118]))) = b
	goto b
}
func Fn5248(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, r, e, s, f, b, g, t, c, h, u, i, l, n, o, v int32
	var k, p, j, q int32
	d = 0
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	if r != 0 {
		d = d + 4
		goto d
	}
	e = 0
e:
	s = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	if s != 0 {
		e = e + 4
		goto e
	}
	f = (d+0)>>2 + (e+0)>>2 + 1
	b = Fn2358(m, f<<2+4)
	a = m.M
	if b == 0 {
		goto b
	}
	g = 0
f:
	t = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	if t != 0 {
		g = g + 4
		goto f
	}
	c = (g + 0) >> 2
	h = 0
g:
	u = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if u != 0 {
		h = h + 4
		goto g
	}
	if 4096 < uint32(f) {
		goto a
	}
	if uint32(f) <= uint32(c) {
		goto a
	}
	if uint32(f-c) <= uint32((h+0)>>2) {
		goto a
	}
	if c == 0 {
		p = b
		goto h
	}
	if l0 == b {
		goto i
	}
	i = 0
j:
	l = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(b+i))) = l
	if l != 0 {
		i = i + 4
		goto j
	}
i:
	n = 1
	if c == n {
		k = n
		goto c
	}
	o = c << 2
	v = *(*int32)(unsafe.Add(a, uint32(l0+o+-4)))
	if v != 47 {
		goto k
	}
	k = c
c:
	p = b + k<<2
h:
	j = 0
l:
	q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	*(*int32)(unsafe.Add(a, uint32(p+j))) = q
	if q != 0 {
		j = j + 4
		goto l
	}
	return b
b:
	return 0
a:
	Fn2361(m, b)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+o))) = 47
	k = c + 1
	goto c
}
func Fn5298(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, b, d, f, g, h, i, j, k, l, o, c int32
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+76))) = d
	*(*uint16)(unsafe.Add(a, uint32(b+72))) = uint16(d)
	f = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b+64))) = f
	if f != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		c = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return c
b:
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	*(*int32)(unsafe.Add(a, uint32(b+68))) = i
	if i != 0 {
		goto c
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = j
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
c:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(b+80))) = uint8(o)
	c = b
	goto a
}
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, p, H, I, q, h, t, r, u, v, J, w, e, s, j, K int32
	var b, L, x, i, N, O, y, z, P, A, B, Q, R, S, c, C int32
	var D, T, f, U, k, V, W, X, Y, d, Z, E, aa, l, ab, ac int32
	var g, ad, F, ae, n, af, o int32
	_, _, _, _ = P, Q, R, S
	G = m.G0
	p = G - 16
	m.G0 = p
	if l3 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	q = H + l2
d:
	h = 0
	t = 1
	r = Fn4244(m, l1, l2, h, l3, 20433584, t, t, h, h, p+8)
	a = m.M
	if r == h {
		o = h
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(r)))
	if q == 1 {
		e = u
		s = 0
		goto e
	}
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	w = Fn2163(m, J)
	a = m.M
	if w < v {
		o = v
		goto b
	}
	e = u
	s = w
e:
	j = 16906068
	K = m.G0
	b = K - 64
	m.G0 = b
	if e != 0 {
		goto h
	}
	L = Fn4784(m)
	a = m.M
	i = L
i:
	N = Fn4770(m, i)
	a = m.M
	if N == 0 {
		goto j
	}
	if s == 0 {
		c = i
		goto a
	}
	O = Fn4771(m, i)
	a = m.M
	if O == 5 {
		c = i
		goto a
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[120]))
	if e != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	P = Fn4103(m, z, 16865946, b)
	a = m.M
	c = y
a:
	m.G0 = b + 64
	if c != 0 {
		goto l
	}
	o = 0
b:
	m.G0 = p + 16
	return o
g:
	if l1 == 0 {
		q = l2
		goto d
	}
	if l2 != 1 {
		q = l2
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = I
	s = 0
	goto e
l:
	C = c + 3656
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
	if D != 1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+3660)))
	if T == 0 {
		goto c
	}
	f = Fn4780(m, c, 2)
	a = m.M
	if f == 0 {
		goto f
	}
	U = Fn5115(m)
	a = m.M
	k = f + 16
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = V | 2
	*(*int32)(unsafe.Add(a, uint32(f+108))) = U
	W = *(*int32)(unsafe.Add(a, _consts[121]))
	if W != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = f
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X | 8
f:
	Y = 0
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if Z == 0 {
		goto n
	}
	Fn4009(m, d)
	a = m.M
n:
	E = d + 16
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa & -17
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d+32))) = l
	*(*int32)(unsafe.Add(a, _consts[16])) = l
	*(*int32)(unsafe.Add(a, _consts[4])) = l
	ab = *(*int32)(unsafe.Add(a, uint32(d+8)))
	Fn4269(m, ab, d, l)
	a = m.M
m:
	if f == 0 {
		goto o
	}
	Fn4781(m, f)
	a = m.M
o:
	Fn4733(m, f)
	a = m.M
	ac = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g == ac {
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g+120)))
	if ad == 0 {
		goto q
	}
	Fn4009(m, g)
	a = m.M
q:
	F = g + 16
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae & -17
	n = 0
	*(*int32)(unsafe.Add(a, uint32(g+32))) = n
	*(*int32)(unsafe.Add(a, _consts[16])) = n
	*(*int32)(unsafe.Add(a, _consts[4])) = n
	af = *(*int32)(unsafe.Add(a, uint32(g+8)))
	Fn4269(m, af, g, n)
	a = m.M
p:
	if d == 0 {
		goto c
	}
	Fn4781(m, d)
	a = m.M
c:
	o = 20198636
	goto b
h:
	x = Fn4786(m, e)
	a = m.M
	if x != 0 {
		i = x
		goto i
	}
	c = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	S = Fn4103(m, z, 16981939, b+16)
	a = m.M
	c = y
	goto a
j:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[120]))
	if e == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		Q = Fn4103(m, B, 17023206, b+32)
		a = m.M
		c = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = j
	R = Fn4103(m, B, 17023248, b+48)
	a = m.M
	c = A
	goto a
}
func Fn5371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, c, f, s, t, u, g, C, D, b, v, h, E, F, G, H int32
	var I, J, K, L, N, O, P, Q, R, i, w, S, T, x, j, y int32
	var U, e, V, W, X, o, Y, Z, aa, p, ab, z, q, ac, d, k int32
	var ad, ae, af, l, n int32
	var ag, ah, r, A, ai, aj, ak int64
	_, _, _, _, _ = J, L, R, T, Y
	B = m.G0
	c = B - 32
	m.G0 = c
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		u = l1
		goto h
	}
d:
	f = 0
	s = 1
	t = Fn4244(m, l1, l2, f, l3, 20434688, s, s, f, f, c+12)
	a = m.M
	if t == f {
		n = f
		goto a
	}
	u = t
h:
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	C = 0
	ag = *(*int64)(unsafe.Add(a, _consts[122]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = ah
	D = m.G0
	b = D - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if v != 0 {
		goto i
	}
	h = 16992139
j:
	E = Fn559(m, g)
	a = m.M
	if E == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	r = Fn1673(m, g, b+60)
	a = m.M
	if r != -1 {
		goto l
	}
	F = Fn4117(m)
	a = m.M
	if F != 0 {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G != 1 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn4103(m, I, 16981156, b+16)
	a = m.M
	i = H
b:
	m.G0 = b + 64
	if i == 0 {
		n = C
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	w = 0
	S = *(*int32)(unsafe.Add(a, _consts[124]))
	T = Fn5125(m, S, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if x == w {
		goto m
	}
	j = x
n:
	ai = *(*int64)(unsafe.Add(a, uint32(j+8)))
	if ai == A {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if y != 0 {
		j = y
		goto n
	}
m:
	U = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn5124(m, U)
	a = m.M
	p = -14
g:
	ab = Fn5359(m, p, l0, A)
	a = m.M
	if ab != 0 {
		n = w
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_rotl(ak, int64(32))
	z = 16898002
	q = 0
	ac = m.G0
	d = ac - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	k = Fn4648(m, z, q)
	a = m.M
	if k < q {
		l = q
		goto c
	}
	if k != 0 {
		goto p
	}
	l = 20198636
c:
	m.G0 = d + 16
	n = l
a:
	m.G0 = c + 32
	return n
i:
	h = v
	goto j
k:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = Fn4103(m, Q, 16855829, b)
	a = m.M
	i = P
	goto b
q:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = r
	i = 1
	goto b
e:
	i = 0
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = g
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	L = Fn4103(m, K, 16980872, b+48)
	a = m.M
	goto e
l:
	if -1 < r {
		goto q
	}
	goto f
o:
	e = *(*int32)(unsafe.Add(a, uint32(j+20)))
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = V + 1
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn5124(m, X)
	a = m.M
	aj = *(*int64)(unsafe.Add(a, uint32(e+28)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = aj
	o = *(*int32)(unsafe.Add(a, _consts[124]))
	if o != W {
		Y = Fn5125(m, o, 1)
		a = m.M
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = Z + -1
		Fn5124(m, o)
		a = m.M
		p = 0
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa + -1
	p = 0
	goto g
p:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	if k == 1 {
		ae = Fn4649(m, d+8, d+4)
		a = m.M
		l = ae
		goto c
	}
	af = Fn4650(m, d+8, d+4, 0, k)
	a = m.M
	l = af
	goto c
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, f, b, d, k, e, l, n, o, p, g, q, r, h, s int32
	var c int32
	i = 0
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 14
	d = -1
	k = m.G0
	e = k - f
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	l = Fn4230(m, l2, i, i, 16870929, e+12, 1)
	a = m.M
	m.G0 = e + f
	if l == 0 {
		c = d
		goto a
	}
	if l1 < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < o {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn4116(m, p, 16929287)
	a = m.M
	c = d
a:
	m.G0 = b + 16
	return c
b:
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+14)))
	if !(-129 < g) {
		q = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, q, 16891117)
		a = m.M
		c = d
		goto a
	}
	if !(g < 128) {
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, r, 16890933)
		a = m.M
		c = d
		goto a
	}
	h = 0
	if l1 < h {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*uint8)(unsafe.Add(a, uint32(s+l1))) = uint8(g)
	c = h
	goto a
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, u, v, w, x, d, g, h, i, j, k, b, y, z, A, B int32
	var C, D, E, l, F, n, o, p, G, q, e, r, H, s, I, c int32
	var t, J, K, L int32
	_ = I
	if l1 < 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < f {
		goto f
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	Fn4116(m, u, 16929287)
	a = m.M
	return -1
f:
	if l2 != 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if v < 1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4116(m, w, 16811542)
	a = m.M
	return -1
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	return L
h:
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = *(*int32)(unsafe.Add(a, uint32(x+4)))
	g = l1 + 1
	h = d * (f - g)
	if h == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	base.MemoryCopy(m, i+d*l1, i+d*g, h)
i:
	j = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = k + j
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y < 1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == z {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	Fn4116(m, A, 16811542)
	a = m.M
	c = -1
a:
	if c == -1 {
		goto j
	}
	t = 0
k:
	return t
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if B < b {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if k+15 <= C {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
		c = 0
		goto a
	}
c:
	if b == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, E)
		a = m.M
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = l
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		c = l
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = 4
	o = *(*int32)(unsafe.Add(a, uint32(F+n)))
	p = 7
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p < G {
		goto l
	}
	q = 3
m:
	e = b>>(uint(n)%32) + b + q
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(o)*base.I64_extend_i32_u(e))>>32)) != 0 {
		goto d
	}
	r = e * o
	if r < 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = Fn2364(m, H, r)
	a = m.M
	if s != 0 {
		goto n
	}
d:
	I = Fn4137(m)
	a = m.M
	c = -1
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = s
	c = 0
	goto a
l:
	q = p
	goto m
j:
	t = j
	goto k
}
func Fn5584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, s, H, as, e, o, t, u, v, I, w, J, K, at, L, N int32
	var O, P, p, Q, R, x, y, S, i, T, U, V, W, X, q, Y int32
	var Z, z, A, aa, B, ab, ac, au, ad, ae, af, ag, r, ah, ai, av int32
	var C, j, k, aw, ax, aj, ay, az, f, D, aA, aB, E, ak, aC, l int32
	var aD, aE, al, aF, aG, g, F, aH, aI, G, am, b, an, aJ, aK, n int32
	var aL, ao, ap, h, aq, ar, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if s&32 == 0 {
		goto n
	}
	if s&64 != 0 {
		goto o
	}
	H = 28
p:
	e = l1 + H
q:
	o = -1
	t = int32(uint32(s)>>2) & 7
	if 1 <= c {
		goto r
	}
	j = 2
d:
	if j < 0 {
		d = o
		goto a
	}
	if j != c+2 {
		goto s
	}
	k = 34
	aw = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aw) < uint32(k) {
		goto t
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aj = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < ax-aj {
		f = aj
		goto e
	}
t:
	ay = Fn2996(m, l0, 1, k)
	a = m.M
	if 0 <= ay {
		goto u
	}
	ak = -1
v:
	if ak < 0 {
		d = o
		goto a
	}
	aC = Fn3006(m, l0, e, c)
	a = m.M
	if aC < 0 {
		d = o
		goto a
	}
	l = 34
	aD = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aD) < uint32(l) {
		goto w
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < aE-al {
		g = al
		goto f
	}
w:
	aF = Fn2996(m, l0, 1, l)
	a = m.M
	if 0 <= aF {
		goto x
	}
	am = -1
y:
	return am
n:
	as = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	e = as
	goto q
o:
	H = 20
	goto p
a:
	return d
r:
	switch t + -1 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
	x = e
	y = 2
	S = c
B:
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	if 94 < uint32(i+-32) {
		goto C
	}
	T = 2
	if i == 34 {
		goto D
	}
	U = 1
E:
	if i == 92 {
		goto F
	}
	V = U
G:
	q = V
g:
	if q^2147483647 < y {
		goto b
	}
	Y = q + y
	Z = S + -1
	if Z != 0 {
		x = x + 4
		y = Y
		S = Z
		goto B
	}
	C = Y
h:
	j = C
	goto d
b:
	av = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, av, 16918817)
	a = m.M
	j = -1
	goto d
A:
	z = e
	A = t
	aa = c
H:
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32((B+-32)&65535) < 95 {
		goto I
	}
	ab = 6
	ac = (B + -8) & 65535
	if uint32(ab) <= uint32(ac) {
		r = ab
		goto i
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[126]))))
	r = au
i:
	if r^2147483647 < A {
		goto b
	}
	ah = r + A
	ai = aa + -1
	if ai != 0 {
		z = z + 2
		A = ah
		aa = ai
		goto H
	}
	C = ah
	goto h
z:
	u = e
	v = 2
	I = c
J:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if uint32((w+-32)&255) < 95 {
		goto K
	}
	J = 6
	K = (w + -8) & 255
	if uint32(J) <= uint32(K) {
		p = J
		goto j
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[126]))))
	p = at
j:
	if p^2147483647 < v {
		goto b
	}
	Q = p + v
	R = I + -1
	if R != 0 {
		u = u + 1
		v = Q
		I = R
		goto J
	}
	C = Q
	goto h
K:
	L = 2
	N = w & 255
	if N == 34 {
		goto L
	}
	O = 1
M:
	if N == 92 {
		goto N
	}
	P = O
O:
	p = P
	goto j
L:
	O = L
	goto M
N:
	P = L
	goto O
C:
	W = i + -8
	if 5 < uint32(W) {
		goto P
	}
	if int32(base.Ui32(int32(55))>>(uint(W&255)%32))&1 != 0 {
		q = 2
		goto g
	}
P:
	if 65535 < uint32(i) {
		goto Q
	}
	X = 6
R:
	q = X
	goto g
D:
	U = T
	goto E
F:
	V = T
	goto G
Q:
	X = 12
	goto R
I:
	ad = 2
	ae = B & 65535
	if ae == 34 {
		goto S
	}
	af = 1
T:
	if ae == 92 {
		goto U
	}
	ag = af
V:
	r = ag
	goto i
S:
	af = ad
	goto T
U:
	ag = ad
	goto V
s:
	b = Fn5559(m, e, t, c, j)
	a = m.M
	if b == 0 {
		d = o
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if an != 20225472 {
		goto W
	}
	aJ = Fn3003(m, l0, b)
	a = m.M
	h = aJ
c:
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		d = h
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ar
	if ar != 0 {
		d = h
		goto a
	}
	Fn2144(m, b)
	a = m.M
	d = h
	goto a
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aA + -1 {
	case 0:
		goto X
	case 1:
		goto Y
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(D+f<<2))) = k
	E = f
k:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = E + 1
	ak = 0
	goto v
u:
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	f = az
	goto e
Y:
	*(*uint16)(unsafe.Add(a, uint32(D+f<<1))) = uint16(k)
	E = f
	goto k
X:
	*(*uint8)(unsafe.Add(a, uint32(D+f))) = uint8(k)
	aB = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = aB
	goto k
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch aH + -1 {
	case 0:
		goto Z
	case 1:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(F+g<<2))) = l
	G = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = G + 1
	am = 0
	goto y
x:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	g = aG
	goto f
aa:
	*(*uint16)(unsafe.Add(a, uint32(F+g<<1))) = uint16(l)
	G = g
	goto l
Z:
	*(*uint8)(unsafe.Add(a, uint32(F+g))) = uint8(l)
	aI = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	G = aI
	goto l
W:
	if an == 20189268 {
		aK = Fn1684(m, l0, b, 10, 0)
		a = m.M
		h = aK
		goto c
	}
	n = Fn2152(m, b)
	a = m.M
	if n == 0 {
		h = -1
		goto c
	}
	aL = Fn3003(m, l0, n)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ap
	if ap != 0 {
		goto m
	}
	Fn2144(m, n)
	a = m.M
m:
	h = aL
	goto c
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, r, f, g, s, t, u, h, v, K, w, i, j, x, L, N int32
	var O, b, y, P, z, c, A, B, k, C, l, n, D, E, F, o int32
	var G, Q, H, p, q, I, J, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20197256 {
		goto g
	}
	r = 20197256
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto h
	}
	g = e
i:
	if g != r {
		goto j
	}
	j = 1
e:
	if j == 0 {
		goto k
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		d = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	return l0
b:
	return d
k:
	if l1 == l2 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L != 20158720 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	b = m.T0[O].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, N)
	a = m.M
	if b != 0 {
		goto l
	}
	y = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	z = P + 88
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y
	if c == y {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	d = 0
	goto b
c:
	j = i
	goto e
h:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if u < 1 {
		i = t
		goto c
	}
	h = f + 16
	v = u
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == r {
		goto n
	}
	w = v + -1
	if w == 0 {
		i = t
		goto c
	}
	h = h + 4
	v = w
	goto m
o:
	i = 0
	goto c
j:
	s = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if s != 0 {
		g = s
		goto i
	}
	goto o
n:
	j = 1
	goto e
l:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k == 20197256 {
		d = b
		goto b
	}
	C = 20197256
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto p
	}
	n = k
q:
	if n != C {
		goto r
	}
	q = 1
f:
	if q != 0 {
		d = b
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
d:
	q = p
	goto f
p:
	E = 0
	F = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if F < 1 {
		p = E
		goto d
	}
	o = l + 16
	G = F
s:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	if Q == C {
		goto t
	}
	H = G + -1
	if H == 0 {
		p = E
		goto d
	}
	o = o + 4
	G = H
	goto s
u:
	p = 0
	goto d
r:
	D = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if D != 0 {
		n = D
		goto q
	}
	goto u
t:
	q = 1
	goto f
}
func Fn5613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, c, d, t, k, u, v, w, l, x, h, y, b, e, z int32
	var A, n, B, o, i, C, D, f, p, q, g int32
	var E, F, G int64
	var r float64
	s = m.G0
	j = 32
	c = s - j
	m.G0 = c
	d = 16
	t = *(*int32)(unsafe.Add(a, uint32(l1+d)))
	k = 8
	u = *(*int32)(unsafe.Add(a, uint32(t+k)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	E = *(*int64)(unsafe.Add(a, uint32(l0+j)))
	F = *(*int64)(unsafe.Add(a, uint32(l0+d)))
	l = 24
	r = *(*float64)(unsafe.Add(a, uint32(l1+k)))
	G = *(*int64)(unsafe.Add(a, uint32(l0+l)))
	*(*float64)(unsafe.Add(a, uint32(c+l))) = base.F64_mul(r, base.F64_convert_i64_s(G))
	*(*float64)(unsafe.Add(a, uint32(c+d))) = base.F64_mul(r, base.F64_convert_i64_s(F))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = m.G0
	h = x - d
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn868(m, y, u, 17038970, c)
	a = m.M
	m.G0 = h + d
	if b != 0 {
		goto d
	}
	g = -1
a:
	m.G0 = c + 32
	return g
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+84)))
	if A&33554432 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(e+16)))
	o = e + 8
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if B <= i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = i + 1
	C = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(C+i<<2))) = b
	f = 0
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		g = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		g = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = f
	goto a
b:
	Fn4147(m, 16960581, 569)
	a = m.M
	f = -1
	goto c
f:
	D = Fn1566(m, e, b)
	a = m.M
	f = D
	goto c
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.M
	var q, c, r, d, a, k, e, f, l, n, o, g, p, s, h, i int32
	var t, j int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if l4 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(b, uint32(l4+8)))
	d = r + l3
a:
	a = 0
	k = Fn4244(m, l2, l3, a, l4, 20442032, a, 2, a, a, c+8)
	b = m.M
	if k == a {
		j = a
		goto b
	}
	e = k
	f = d
e:
	l = 20198636
	if f != 0 {
		goto f
	}
	h = l
	i = 1
c:
	t = Fn5747(m, l0, l1, i, h)
	b = m.M
	j = t
b:
	m.G0 = c + 16
	return j
d:
	if l2 == 0 {
		d = l3
		goto a
	}
	if 3 <= uint32(l3) {
		d = l3
		goto a
	}
	e = l2
	f = l3
	goto e
f:
	n = *(*int32)(unsafe.Add(b, uint32(e)))
	if n != 0 {
		goto g
	}
	p = 1
h:
	s = *(*int32)(unsafe.Add(b, uint32(e+4)))
	h = s
	i = p
	goto c
g:
	o = 0
	g = Fn2163(m, n)
	b = m.M
	if g < o {
		j = o
		goto b
	}
	if f == 1 {
		h = l
		i = g
		goto c
	}
	p = g
	goto h
}
func Fn5811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, h, i, c, j, k, l, n, G, o, p int32
	var q, H, I, r, J, s, K, L, t, u, d, v, e, f, w, x int32
	var y, z, N, A, O, P, g int32
	_ = P
	B = m.G0
	b = B - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 != 0 {
		goto d
	}
	E = Fn559(m, l2)
	a = m.M
	if E != 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, F, 16870139)
	a = m.M
f:
	o = -1
g:
	p = o
h:
	if -1 < p {
		goto i
	}
	q = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if r == q {
		s = q
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = J
j:
	K = Fn4118(m, s, H)
	a = m.M
	if K == 0 {
		g = -1
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	z = L << 3
k:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = -1
	O = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(A) >> (uint(32-z) % 32))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	P = Fn4103(m, N, 16786814, b)
	a = m.M
	g = A
b:
	m.G0 = b + 16
	return g
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 4
	d = *(*int32)(unsafe.Add(a, uint32(l3+u)))
	if d == u {
		goto l
	}
	v = d << 3
	if int32(uint32(t)>>(uint(v)%32)) != 0 {
		z = v
		goto k
	}
l:
	e = l1
	f = t
	w = d
m:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(f)
	x = 0
	y = w + -1
	if x < y {
		e = e + 1
		f = int32(uint32(f) >> 8)
		w = y
		goto m
	}
	g = x
	goto b
a:
	j = Fn1657(m, c)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	n = -1
	if j != n {
		goto n
	}
	G = Fn4117(m)
	a = m.M
	if G != 0 {
		o = n
		goto g
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	p = 0
	goto h
e:
	i = Fn507(m, l2)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	c = l2
	goto a
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, c, d, e, i, j, f, k, l, n, g, o, p, q, r, s int32
	var t, u, v, w, h int32
	_, _, _, _ = n, q, t, w
	b = l0
	c = l1
	d = l2
	e = l3
	i = l4
	j = l5
	f = -13
	if uint32(f) < uint32(b+f) {
		g = -6
		if uint32(g) < uint32(c+g) {
			if uint32(d) < 7 {
				if 4294966960 < uint32(e+-168) {
					*(*uint8)(unsafe.Add(a, uint32(l6)+11)) = uint8(j)
					*(*uint8)(unsafe.Add(a, uint32(l6)+10)) = uint8(i)
					*(*uint16)(unsafe.Add(a, uint32(l6)+8)) = uint16(e)
					h = 0
					*(*uint8)(unsafe.Add(a, uint32(l6)+7)) = uint8(h)
					*(*uint8)(unsafe.Add(a, uint32(l6)+6)) = uint8(d)
					*(*uint8)(unsafe.Add(a, uint32(l6)+5)) = uint8(c)
					*(*uint8)(unsafe.Add(a, uint32(l6)+4)) = uint8(b)
					*(*int32)(unsafe.Add(a, uint32(l6))) = 2575
					return h
				}
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[1]))
				w = Fn4103(m, v, 16967488, u)
				a = m.M
				return -1
			}
			r = 0
			s = *(*int32)(unsafe.Add(a, _consts[1]))
			t = Fn4103(m, s, 16967541, r)
			a = m.M
			return -1
		}
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4103(m, p, 16967634, o)
		a = m.M
		return -1
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = Fn4103(m, l, 16967678, k)
	a = m.M
	return -1
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var x, b, c, j, k, h, l, n, y, o, z, p, d, i, A, q int32
	var r, f, s, t, g, u, v, w, B, C, D, E, F, e int32
	x = m.G0
	b = x - 16
	m.G0 = b
	if l2 == 0 {
		goto c
	}
	if l3 != 2 {
		goto c
	}
	if l4 == 0 {
		h = l2
		goto e
	}
c:
	c = 0
	j = 2
	k = Fn4244(m, l2, l3, c, l4, 20445240, j, j, c, c, b+8)
	a = m.M
	if k == c {
		e = c
		goto a
	}
	h = k
e:
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	n = 0
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	o = Fn1665(m, y, b+7, 1, 23)
	a = m.M
	if o < n {
		e = n
		goto a
	}
	if uint32(o) < 2 {
		goto f
	}
	z = 0
	p = *(*int32)(unsafe.Add(a, _consts[128]))
	d = Fn3052(m, 16929885)
	a = m.M
	if d != 0 {
		goto g
	}
	w = -1
h:
	if w < 0 {
		e = z
		goto a
	}
f:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if B == 0 {
		goto i
	}
	C = Fn5898(m, l0, l)
	a = m.M
	e = C
a:
	m.G0 = b + 16
	return e
g:
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[129]))
	if p != 0 {
		goto j
	}
	q = A
k:
	r = 0
	f = Fn3416(m, d, q, 1, r, r)
	a = m.M
	if f != 0 {
		goto l
	}
	g = -1
b:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	w = g
	goto h
l:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		g = i
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		g = i
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = i
	goto b
j:
	q = p
	goto k
i:
	D = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = Fn5904(m, E, l0, l)
	a = m.M
	e = F
	goto a
}
func Fn5928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, f, k, v, o, w, p, x, q, y, g, l, z, A, h, B int32
	var r, d, s, i, n, C, D, E, j int32
	var b, e, F, t, G, H, c float64
	_ = E
	u = m.G0
	f = u - 16
	m.G0 = f
	b = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto e
	}
	k = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if o == k {
		p = k
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = w
f:
	if p != 0 {
		j = k
		goto a
	}
e:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = x
	q = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>52)) & 2047
	if 1023 < uint32(q) {
		goto g
	}
	e = base.F64_add(b, float64(-1))
	F = Fn12588(m, base.F64_add(e, base.F64_sqrt(base.F64_add(base.F64_mul(e, e), base.F64_add(e, e)))))
	a = m.M
	c = F
b:
	if base.F64_ne(b, b) != 0 {
		goto h
	}
	if base.F64_ne(c, c) != 0 {
		goto c
	}
h:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto i
	}
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
i:
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if l == y {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = A + -1
	d = l
d:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = c
	s = d
k:
	j = s
a:
	m.G0 = f + 16
	return j
g:
	if !(1048 < uint32(q)) {
		t = float64(-1)
		G = Fn12586(m, base.F64_add(base.F64_add(b, b), base.F64_div(t, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), t))))))
		a = m.M
		c = G
		goto b
	}
	H = Fn12586(m, b)
	a = m.M
	c = base.F64_add(H, float64(0.6931471805599453))
	goto b
c:
	i = 0
	n = Fn5197(m, b, 114, i, 2, i)
	a = m.M
	if n == i {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn4103(m, D, 16858394, f)
	a = m.M
	Fn2365(m, n)
	a = m.M
	j = C
	goto a
j:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		B = Fn4137(m)
		a = m.M
		s = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	r = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < r {
		d = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = r + 1
	d = h
	goto d
}
func Fn5934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, f, k, z, p, A, q, B, r, C, g, l, D, E, h, F int32
	var s, d, t, i, n, G, H, I, j int32
	var b, c, u, v, w, J, o, e float64
	var x int64
	_ = I
	y = m.G0
	f = y - 16
	m.G0 = f
	b = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto d
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == k {
		q = k
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
e:
	if q != 0 {
		j = k
		goto a
	}
d:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = B
	c = base.F64_abs(b)
	x = base.I64_reinterpret_f64(b)
	r = base.I32_wrap_i64(int64(uint64(x)>>52)) & 2047
	if 1021 < uint32(r) {
		goto f
	}
	if uint32(r) < 991 {
		o = c
		goto g
	}
	u = base.F64_add(c, c)
	w = base.F64_add(u, base.F64_div(base.F64_mul(c, u), base.F64_sub(float64(1), c)))
h:
	J = Fn12588(m, w)
	a = m.M
	o = base.F64_mul(J, float64(0.5))
g:
	if x < 0 {
		goto i
	}
	e = o
j:
	if base.F64_ne(b, b) != 0 {
		goto k
	}
	if base.F64_ne(e, e) != 0 {
		goto b
	}
k:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto l
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
l:
	C = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	if l == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = E + -1
	d = l
c:
	Fn2197(m, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d+8))) = e
	t = d
n:
	j = t
a:
	m.G0 = f + 16
	return j
f:
	v = base.F64_div(c, base.F64_sub(float64(1), c))
	w = base.F64_add(v, v)
	goto h
i:
	e = base.F64_neg(o)
	goto j
b:
	i = 0
	n = Fn5197(m, b, 114, i, 2, i)
	a = m.M
	if n == i {
		j = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn4103(m, H, 16858442, f)
	a = m.M
	Fn2365(m, n)
	a = m.M
	j = G
	goto a
m:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	s = *(*int32)(unsafe.Add(a, _consts[25]))
	if 1073741823 < s {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = s + 1
	d = h
	goto c
}
func Fn5982(m *base.Module, l0 float64, l1 float64) float64 {
	var c, b, V, W, a, s, d, X, Y, e, t, Z, u float64
	var h, v, f, aa, ab, ac, ad, w, ae, af, ag, x, y, z, ah, ai int64
	var A, B, j, C, aj, D, ak, i, E, g, al, am, an, ao, F, ap int64
	var aq, ar, G, H, I, as, at, J, K, k, L, au, M, av int64
	var aw, N, ax, ay, az, aA, O, l, aB, aC, aD, P, n, aE, aF, Q int32
	var aG, aH, o, aI, R, aJ, aK, aL, aM, S, p, aN, aO, aP, T, q int32
	var aQ, aR, U, aS, aT, r int32
	c = base.F64_abs(l0)
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l0)<<1) {
		goto d
	}
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(l1)<<1) {
		goto d
	}
	if base.F64_eq(l1, float64(0)) != 0 {
		u = math.Float64frombits(uint64(0x7ff8000000000000))
		goto c
	}
	b = base.F64_abs(l1)
	h = base.I64_reinterpret_f64(b)
	v = h << 1
	if v == 0 {
		goto e
	}
	if base.F64_ne(b, b) != 0 {
		goto e
	}
	f = base.I64_reinterpret_f64(c)
	aw = 2047
	N = base.I32_wrap_i64(int64(uint64(f)>>52)) & aw
	if N != aw {
		goto n
	}
e:
	V = base.F64_mul(c, b)
	a = base.F64_div(V, V)
a:
	s = base.F64_sub(b, a)
	if base.F64_lt(a, s) != 0 {
		t = a
		goto f
	}
	if base.F64_gt(a, s) == 0 {
		goto o
	}
	t = base.F64_neg(s)
f:
	return base.F64_mul(base.F64_copysign(float64(1), l0), t)
c:
	return u
d:
	if base.F64_eq(l0, l0) != 0 {
		goto p
	}
	return l0
n:
	aa = f << 1
	if uint64(v) < uint64(aa) {
		goto q
	}
	if aa == v {
		goto r
	}
	W = c
s:
	a = W
	goto a
q:
	ax = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	if N != 0 {
		goto t
	}
	ay = 0
	ab = f << 12
	if ab < 0 {
		O = ay
		goto u
	}
	ac = ab
	az = ay
v:
	aA = az + -1
	ad = ac << 1
	if -1 < ad {
		ac = ad
		az = aA
		goto v
	}
	O = aA
u:
	w = f << (uint(base.I64_extend_i32_u(1-O)) % 64)
	l = O
w:
	if ax != 0 {
		goto x
	}
	aB = 0
	ae = h << 12
	if ae < 0 {
		P = aB
		goto y
	}
	af = ae
	aC = aB
z:
	aD = aC + -1
	ag = af << 1
	if -1 < ag {
		af = ag
		aC = aD
		goto z
	}
	P = aD
y:
	x = h << (uint(base.I64_extend_i32_u(1-P)) % 64)
	n = P
A:
	if l <= n {
		A = w
		Q = l
		goto g
	}
	y = w
	aE = l
B:
	z = y - x
	if z < 0 {
		ah = y
		goto h
	}
	if z != 0 {
		ah = z
		goto h
	}
	a = base.F64_mul(c, float64(0))
	goto a
r:
	W = base.F64_mul(c, float64(0))
	goto s
t:
	w = f&4503599627370495 | 4503599627370496
	l = N
	goto w
x:
	x = h&4503599627370495 | 4503599627370496
	n = ax
	goto A
g:
	B = A - x
	if B < 0 {
		j = A
		goto i
	}
	if B != 0 {
		j = B
		goto i
	}
	a = base.F64_mul(c, float64(0))
	goto a
C:
	A = ai
	Q = n
	goto g
h:
	ai = ah << 1
	aF = aE + -1
	if n < aF {
		y = ai
		aE = aF
		goto B
	}
	goto C
i:
	if 4503599627370495 < uint64(j) {
		D = j
		o = Q
		goto D
	}
	C = j
	aG = Q
E:
	aH = aG + -1
	aj = C << 1
	if uint64(C) < 2251799813685248 {
		C = aj
		aG = aH
		goto E
	}
	D = aj
	o = aH
D:
	if o < 1 {
		goto F
	}
	ak = D + -4503599627370496 | base.I64_extend_i32_u(o)<<52
G:
	a = base.F64_reinterpret_i64(ak | f&int64(-9223372036854775807-1))
	goto a
F:
	ak = int64(uint64(D) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto G
o:
	d = base.F64_mul(base.F64_sub(c, a), float64(0.5))
	i = base.I64_reinterpret_f64(b)
	E = i << 1
	if E == 0 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		goto j
	}
	g = base.I64_reinterpret_f64(d)
	aI = 2047
	R = base.I32_wrap_i64(int64(uint64(g)>>52)) & aI
	if R != aI {
		goto H
	}
j:
	X = base.F64_mul(d, b)
	e = base.F64_div(X, X)
b:
	t = base.F64_sub(a, base.F64_add(e, e))
	goto f
H:
	al = g << 1
	if uint64(E) < uint64(al) {
		goto I
	}
	if al == E {
		goto J
	}
	Y = d
K:
	e = Y
	goto b
I:
	aJ = base.I32_wrap_i64(int64(uint64(i)>>52)) & 2047
	if R != 0 {
		goto L
	}
	aK = 0
	am = g << 12
	if am < 0 {
		S = aK
		goto M
	}
	an = am
	aL = aK
N:
	aM = aL + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		aL = aM
		goto N
	}
	S = aM
M:
	F = g << (uint(base.I64_extend_i32_u(1-S)) % 64)
	p = S
O:
	if aJ != 0 {
		goto P
	}
	aN = 0
	ap = i << 12
	if ap < 0 {
		T = aN
		goto Q
	}
	aq = ap
	aO = aN
R:
	aP = aO + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		aO = aP
		goto R
	}
	T = aP
Q:
	G = i << (uint(base.I64_extend_i32_u(1-T)) % 64)
	q = T
S:
	if p <= q {
		J = F
		U = p
		goto k
	}
	H = F
	aQ = p
T:
	I = H - G
	if I < 0 {
		as = H
		goto l
	}
	if I != 0 {
		as = I
		goto l
	}
	e = base.F64_mul(d, float64(0))
	goto b
J:
	Y = base.F64_mul(d, float64(0))
	goto K
L:
	F = g&4503599627370495 | 4503599627370496
	p = R
	goto O
P:
	G = i&4503599627370495 | 4503599627370496
	q = aJ
	goto S
k:
	K = J - G
	if K < 0 {
		k = J
		goto m
	}
	if K != 0 {
		k = K
		goto m
	}
	e = base.F64_mul(d, float64(0))
	goto b
U:
	J = at
	U = q
	goto k
l:
	at = as << 1
	aR = aQ + -1
	if q < aR {
		H = at
		aQ = aR
		goto T
	}
	goto U
m:
	if 4503599627370495 < uint64(k) {
		M = k
		r = U
		goto V
	}
	L = k
	aS = U
W:
	aT = aS + -1
	au = L << 1
	if uint64(L) < 2251799813685248 {
		L = au
		aS = aT
		goto W
	}
	M = au
	r = aT
V:
	if r < 1 {
		goto X
	}
	av = M + -4503599627370496 | base.I64_extend_i32_u(r)<<52
Y:
	e = base.F64_reinterpret_i64(av | g&int64(-9223372036854775807-1))
	goto b
X:
	av = int64(uint64(M) >> (uint(base.I64_extend_i32_u(1-r)) % 64))
	goto Y
p:
	if base.F64_ne(l1, l1) != 0 {
		u = l1
		goto c
	}
	if base.F64_eq(c, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto Z
	}
	Z = l0
aa:
	u = Z
	goto c
Z:
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	goto aa
}
func Fn5994(m *base.Module, l0 float64) float64 {
	a := m.M
	var N, O, b, t, u, v, P, w, Q, R, S, h, V, x, y, W float64
	var X, Y, Z, c, k, aa, z, A, ab, ac, ad, ae, d, i, af, B float64
	var C, ag, ah, ai, aj, e, l, ak, D, E, al, am, an, ao, f, j float64
	var ap, F, G, aq, ar, as, at, g, n float64
	var T int64
	var U, au, o, H, av, aw, p, I, ax, ay, q, J, az, aA, r, K int32
	var aB, aC, s, L, aD int32
	N = base.F64_abs(l0)
	O = base.F64_trunc(base.F64_mul(N, float64(0.5)))
	b = base.F64_sub(N, base.F64_add(O, O))
	t = base.F64_add(b, b)
	T = base.I64_reinterpret_f64(t)
	U = base.I32_wrap_i64(int64(uint64(T)>>52)) & 2047
	if 1074 < uint32(U) {
		R = t
		goto g
	}
	if 1021 < uint32(U) {
		goto i
	}
	S = base.F64_mul(t, float64(0))
j:
	switch base.I32_trunc_sat_f64_s(S) {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	}
	h = base.F64_mul(b, float64(3.141592653589793))
	au = m.G0
	o = au - 16
	m.G0 = o
	H = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(h))>>32)) & 2147483647
	if 1072243195 < uint32(H) {
		goto o
	}
	if uint32(H) < 1045430272 {
		c = h
		goto a
	}
	V = Fn12564(m, h, float64(0), 0)
	a = m.M
	c = V
a:
	m.G0 = o + 16
	n = c
f:
	return base.F64_mul(base.F64_copysign(float64(1), l0), n)
n:
	j = base.F64_mul(base.F64_add(b, float64(-2)), float64(3.141592653589793))
	aC = m.G0
	s = aC - 16
	m.G0 = s
	L = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(j))>>32)) & 2147483647
	if 1072243195 < uint32(L) {
		goto p
	}
	if uint32(L) < 1045430272 {
		g = j
		goto b
	}
	ap = Fn12564(m, j, float64(0), 0)
	a = m.M
	g = ap
b:
	m.G0 = s + 16
	n = g
	goto f
m:
	l = base.F64_mul(base.F64_add(b, float64(-1.5)), float64(3.141592653589793))
	aA = m.G0
	r = aA - 16
	m.G0 = r
	K = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l))>>32)) & 2147483647
	if 1072243195 < uint32(K) {
		goto q
	}
	if uint32(K) < 1044816030 {
		f = float64(1)
		goto c
	}
	ak = Fn12561(m, l, float64(0))
	a = m.M
	f = ak
c:
	m.G0 = r + 16
	n = base.F64_neg(f)
	goto f
l:
	i = base.F64_mul(base.F64_sub(float64(1), b), float64(3.141592653589793))
	ay = m.G0
	q = ay - 16
	m.G0 = q
	J = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(i))>>32)) & 2147483647
	if 1072243195 < uint32(J) {
		goto r
	}
	if uint32(J) < 1045430272 {
		e = i
		goto d
	}
	af = Fn12564(m, i, float64(0), 0)
	a = m.M
	e = af
d:
	m.G0 = q + 16
	n = e
	goto f
k:
	k = base.F64_mul(base.F64_add(b, float64(-0.5)), float64(3.141592653589793))
	aw = m.G0
	p = aw - 16
	m.G0 = p
	I = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(k))>>32)) & 2147483647
	if 1072243195 < uint32(I) {
		goto s
	}
	if uint32(I) < 1044816030 {
		d = float64(1)
		goto e
	}
	aa = Fn12561(m, k, float64(0))
	a = m.M
	d = aa
e:
	m.G0 = p + 16
	n = d
	goto f
g:
	S = R
	goto j
i:
	u = base.F64_abs(t)
	v = base.F64_sub(base.F64_add(base.F64_add(u, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), u)
	if base.F64_gt(v, float64(0.5)) == 0 {
		goto t
	}
	w = base.F64_add(base.F64_add(u, v), float64(-1))
h:
	if T < 0 {
		goto u
	}
	Q = w
v:
	R = Q
	goto g
t:
	P = base.F64_add(u, v)
	if base.F64_le(v, float64(-0.5)) == 0 {
		w = P
		goto h
	}
	w = base.F64_add(P, float64(1))
	goto h
u:
	Q = base.F64_neg(w)
	goto v
o:
	if !(uint32(H) < 2146435072) {
		c = base.F64_sub(h, h)
		goto a
	}
	av = Fn12563(m, h, o)
	a = m.M
	x = *(*float64)(unsafe.Add(a, uint32(o)+8))
	y = *(*float64)(unsafe.Add(a, uint32(o)))
	switch av & 3 {
	default:
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto y
	}
	W = Fn12564(m, y, x, 1)
	a = m.M
	c = W
	goto a
y:
	Z = Fn12561(m, y, x)
	a = m.M
	c = base.F64_neg(Z)
	goto a
x:
	Y = Fn12564(m, y, x, 1)
	a = m.M
	c = base.F64_neg(Y)
	goto a
w:
	X = Fn12561(m, y, x)
	a = m.M
	c = X
	goto a
s:
	if !(uint32(I) < 2146435072) {
		d = base.F64_sub(k, k)
		goto e
	}
	ax = Fn12563(m, k, p)
	a = m.M
	z = *(*float64)(unsafe.Add(a, uint32(p)+8))
	A = *(*float64)(unsafe.Add(a, uint32(p)))
	switch ax & 3 {
	default:
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto B
	}
	ab = Fn12561(m, A, z)
	a = m.M
	d = ab
	goto e
B:
	ae = Fn12564(m, A, z, 1)
	a = m.M
	d = ae
	goto e
A:
	ad = Fn12561(m, A, z)
	a = m.M
	d = base.F64_neg(ad)
	goto e
z:
	ac = Fn12564(m, A, z, 1)
	a = m.M
	d = base.F64_neg(ac)
	goto e
r:
	if !(uint32(J) < 2146435072) {
		e = base.F64_sub(i, i)
		goto d
	}
	az = Fn12563(m, i, q)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(q)+8))
	C = *(*float64)(unsafe.Add(a, uint32(q)))
	switch az & 3 {
	default:
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	}
	ag = Fn12564(m, C, B, 1)
	a = m.M
	e = ag
	goto d
E:
	aj = Fn12561(m, C, B)
	a = m.M
	e = base.F64_neg(aj)
	goto d
D:
	ai = Fn12564(m, C, B, 1)
	a = m.M
	e = base.F64_neg(ai)
	goto d
C:
	ah = Fn12561(m, C, B)
	a = m.M
	e = ah
	goto d
q:
	if !(uint32(K) < 2146435072) {
		f = base.F64_sub(l, l)
		goto c
	}
	aB = Fn12563(m, l, r)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(r)+8))
	E = *(*float64)(unsafe.Add(a, uint32(r)))
	switch aB & 3 {
	default:
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto H
	}
	al = Fn12561(m, E, D)
	a = m.M
	f = al
	goto c
H:
	ao = Fn12564(m, E, D, 1)
	a = m.M
	f = ao
	goto c
G:
	an = Fn12561(m, E, D)
	a = m.M
	f = base.F64_neg(an)
	goto c
F:
	am = Fn12564(m, E, D, 1)
	a = m.M
	f = base.F64_neg(am)
	goto c
p:
	if !(uint32(L) < 2146435072) {
		g = base.F64_sub(j, j)
		goto b
	}
	aD = Fn12563(m, j, s)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(s)+8))
	G = *(*float64)(unsafe.Add(a, uint32(s)))
	switch aD & 3 {
	default:
	case 1:
		goto I
	case 2:
		goto J
	case 3:
		goto K
	}
	aq = Fn12564(m, G, F, 1)
	a = m.M
	g = aq
	goto b
K:
	at = Fn12561(m, G, F)
	a = m.M
	g = base.F64_neg(at)
	goto b
J:
	as = Fn12564(m, G, F, 1)
	a = m.M
	g = base.F64_neg(as)
	goto b
I:
	ar = Fn12561(m, G, F)
	a = m.M
	g = ar
	goto b
}
func Fn6004(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	Fn6003(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = E + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = s + 1
	e = g
	goto d
}
func Fn6007(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L, N, O int64
	var P, Q, R float64
	u = m.G0
	b = u - 64
	m.G0 = b
	c = b + 48
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	q = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	Fn6006(m, b+32, b+16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 64
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	P = *(*float64)(unsafe.Add(a, uint32(d+16)))
	Q = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = P
	*(*float64)(unsafe.Add(a, uint32(c))) = Q
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	R = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = R
	goto a
i:
	K = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = E + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = O
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = s + 1
	e = g
	goto d
}
func Fn6008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	Fn6009(m, b+16, base.F64_neg(Q), R)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = E + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = s + 1
	e = g
	goto d
}
func Fn6010(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	Fn6009(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = E + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = s + 1
	e = g
	goto d
}
func Fn6024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = q
	Fn6023(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[22]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = E + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = s + 1
	e = g
	goto d
}
func Fn6153(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, r, s, t, b, g, h, c, i, j, k, d, l, n, o, e int32
	var p, q int32
	_ = s
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20198044 {
		goto d
	}
	r = Fn2627(m, f, 20198044)
	a = m.M
	if r != 0 {
		goto d
	}
	s = Fn4136(m)
	a = m.M
	b = 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto f
	}
	Fn4343(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
f:
	h = b + 4
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	k = b + 8
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	o = b + 12
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	return 0
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = t
	goto e
}
func Fn6276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, l, c, p, q, r, s, N, t, u, O, j, P, v, w, Q int32
	var R, S, T, U, n, x, o, V, e, y, W, d, X, f, Y, b int32
	var z, A, g, Z, B, C, h, aa, D, E, i, ab, F, G, ac, H int32
	var I, k int32
	var J, K int64
	_ = T
	L = m.G0
	l = L - 16
	m.G0 = l
	if l2 == 0 {
		goto d
	}
	if 1 < uint32(l3) {
		goto d
	}
	if l4 == 0 {
		q = l2
		goto j
	}
d:
	c = 0
	p = Fn4244(m, l2, l3, c, l4, 20456748, c, 1, c, c, l+12)
	a = m.M
	if p == c {
		k = c
		goto c
	}
	q = p
j:
	r = 1
	if l3 < r {
		u = r
		goto k
	}
	s = 0
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	t = Fn2163(m, N)
	a = m.M
	if t < s {
		k = s
		goto c
	}
	u = t
k:
	O = m.G0
	j = O - 16
	m.G0 = j
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if P&2 != 0 {
		goto l
	}
	w = 16917258
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(j))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn4103(m, S, w, j)
	a = m.M
	n = R
n:
	m.G0 = j + 16
	x = l0 + 8
	o = *(*int32)(unsafe.Add(a, uint32(x)))
	if o != 0 {
		goto o
	}
	e = 41
e:
	if e != 0 {
		goto p
	}
	k = 20198636
c:
	m.G0 = l + 16
	return k
q:
	U = *(*int32)(unsafe.Add(a, uint32(v+12)))
	n = U
	goto n
l:
	v = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if v != 0 {
		goto q
	}
	w = 16923433
	goto m
p:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	J = Fn8309(m, y)
	a = m.M
	K = Fn8311(m, y)
	a = m.M
	W = m.G0
	d = W - 32
	m.G0 = d
	X = Fn8315(m, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = K
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	f = Fn3070(m, 16786889, d)
	a = m.M
	if f == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n+4)))
	b = Fn862(m, Y, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	if b == 0 {
		goto b
	}
	g = Fn1648(m, e)
	a = m.M
	if g == 0 {
		goto a
	}
	Z = Fn2171(m, b, 20286924, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if Z == -1 {
		goto a
	}
	h = Fn1650(m, J)
	a = m.M
	if h == 0 {
		goto a
	}
	aa = Fn2170(m, b, 16876008, h)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	if aa == -1 {
		goto a
	}
	i = Fn1650(m, K)
	a = m.M
	if i == 0 {
		goto a
	}
	ab = Fn2170(m, b, 16796873, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	if ab == -1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Fn4111(m, ac, b)
	a = m.M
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
	Fn2144(m, b)
	a = m.M
b:
	m.G0 = d + 32
	k = 0
	goto c
o:
	V = *(*int32)(unsafe.Add(a, uint32(o+520)))
	if (V+-1)&-3 == 0 {
		e = 26
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(o+529))) = uint8(base.B2i32(u != 0))
	e = 0
	goto e
}
func Fn6293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, d, e, b, o, f, p, q, g, h, i, j, r, s, k, l int32
	var c int32
	_ = q
	if l1 == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[104]))
		Fn4116(m, n, 16912885)
		a = m.M
		return -1
	}
	d = -1
	e = Fn2163(m, l1)
	a = m.M
	if e < 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if e == 0 {
		goto b
	}
	if b == 0 {
		goto c
	}
	return 0
a:
	return c
b:
	if b != 0 {
		goto d
	}
	return 0
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	f = Fn2362(m, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = f
	if f == 0 {
		p = *(*int32)(unsafe.Add(a, _consts[4]))
		q = Fn1132(m, p)
		a = m.M
		return -1
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = g
	return g
d:
	h = l0 + 40
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		k = b
		goto e
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	r = Fn6206(m, l0, b, i)
	a = m.M
	if r < j {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	k = s
e:
	Fn2365(m, k)
	a = m.M
	l = 0
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = l
	c = l
	goto a
}
func Fn6524(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, t, i, j, u, v, w, k, x, y, b, l int32
	var n, o, d, p, q, z, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	i = t & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u&3 | i
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	w = *(*int32)(unsafe.Add(a, _consts[16]))
	k = w + 3824
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = x + -1
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = y & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	o = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	return
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, A, b, B, C, D, E, F, G, H, d, I, l, n, o, p int32
	var J, i, j, q, K, e, r, s, L, t, f, u, N, v, O, w int32
	var x, c, k, y, z, g int32
	if uint32(l2) < 2 {
		goto g
	}
	h = 0
	A = Fn4245(m, 16844021, l2, h, 1)
	a = m.M
	if A == h {
		g = h
		goto a
	}
g:
	if l2 < 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 20198636 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 != 0 {
		goto h
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, E, 16870413)
	a = m.M
	return D
a:
	return g
d:
	c = Fn6548(m, l0, 16956163, x)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
b:
	u = 0
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if v == u {
		w = u
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = O
j:
	if w == 0 {
		goto k
	}
	return 0
h:
	if b != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	t = -1
m:
	f = t
f:
	if f != -1 {
		x = f
		goto d
	}
	goto b
l:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&1 == 0 {
		H = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, H, 16951298)
		a = m.M
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		I = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = I * (1 - d&3)
		goto f
	}
	l = 3
	n = int32(uint32(d) >> (uint(l) % 32))
	o = d & l
	p = n<<2 + b
	J = *(*int32)(unsafe.Add(a, uint32(p+8)))
	i = J
	j = p + 4
	q = n + -1
n:
	if 3 < uint32(i) {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	e = K | i<<30
	r = q + -1
	if 0 < r {
		i = e
		j = j + -4
		q = r
		goto n
	}
	if e < 0 {
		goto o
	}
	f = e * (1 - o)
	goto f
c:
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, L, 16803312)
	a = m.M
	goto e
o:
	if uint32(o) < 2 {
		goto c
	}
	s = -2147483648
	if e == s {
		t = s
		goto m
	}
	goto c
k:
	x = -1
	goto d
i:
	k = Fn3165(m, c, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = k
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		g = k
		goto a
	}
	Fn2144(m, c)
	a = m.M
	g = k
	goto a
}
func Fn6627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, r, e, K, L, N, c, O, P, Q, s, R, b, S, i, T int32
	var j, U, t, k, V, n, f, u, v, w, x, o, y, z, A, p int32
	var B, C, W, g, D, X, Y, Z, aa, q, E, d, F, ab, G, l int32
	var H, I, ac, ad, h int32
	_ = R
	J = m.G0
	r = 16
	e = J - r
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto e
	}
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if l1 != 20198636 {
		goto f
	}
	s = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16877809
	R = Fn4103(m, O, 16847981, c)
	a = m.M
	m.G0 = c + 16
	h = 0
c:
	m.G0 = e + 16
	return h
e:
	b = Fn3114(m, l1, e+8)
	a = m.M
	if b != 0 {
		goto h
	}
	h = 0
	goto c
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+12)))
	s = Q
	goto g
h:
	if b&3 == 0 {
		f = b
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if S != 0 {
		goto i
	}
	D = b - b
j:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D != X {
		Y = 0
		Z = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, Z, 16867040)
		a = m.M
		h = Y
		goto c
	}
	aa = Fn12466(m, b, e+12)
	a = m.M
	if aa == 0 {
		goto k
	}
	q = e + 12
	E = 4
	if q != 0 {
	}
	d = Fn2372(m, 21)
	a = m.M
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < F {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = F + 1
m:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = E
	ab = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20))) = uint8(ab)
	l = d
n:
	if q == 0 {
		H = l
		goto d
	}
	base.MemoryCopy(m, l+16, q, E)
	I = l
o:
	h = I
	goto c
b:
	D = g - b
	goto j
a:
	u = f + -5
	v = f + -4
p:
	w = 4
	x = u + w
	o = v + w
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = o
		goto p
	}
	A = x
	p = o
q:
	B = 1
	C = A + B
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if W != 0 {
		A = C
		p = p + B
		goto q
	}
	g = C
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		f = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		g = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		f = j
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if U == 0 {
		g = j
		goto b
	}
	t = 3
	k = b + t
	if k&t == 0 {
		f = k
		goto a
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if V == 0 {
		g = k
		goto b
	}
	n = b + 4
	if n&3 != 0 {
		g = n
		goto b
	}
	f = n
	goto a
k:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[133]))
	Fn4116(m, ad, 16877773)
	a = m.M
	h = ac
	goto c
d:
	I = H
	goto o
l:
	G = Fn4137(m)
	a = m.M
	if G != 0 {
		l = G
		goto n
	}
	H = 0
	goto d
}
func Fn6682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, g, o, p, d, h, i, q, j, e, f, k, l, r, b int32
	n = m.G0
	c = n - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == o {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != p {
		goto c
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	b = d
a:
	m.G0 = c + 16
	return b
c:
	i = 0
	q = Fn2158(m, l1, 20290772, c+12)
	a = m.M
	if q < i {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j == 0 {
		goto d
	}
	e = Fn849(m, j)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		b = e
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = e
	goto a
d:
	r = Fn2167(m, l1, 20283256)
	a = m.M
	b = r
	goto a
}
func Fn6688(m *base.Module, l0 int32) {
	a := m.M
	var d, g, e, h, f, u, i, j, v, w, x, k, y, z, l, b int32
	var n, o, p, c, q, r, A, B, s, t int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		i = u & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		v = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = v&3 | i
		w = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = w
		x = *(*int32)(unsafe.Add(a, _consts[16]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
	}
	l = l0 + 8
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	p = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(A+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
	} else {
		t = s + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = t
		if t != 0 {
		} else {
			Fn2144(m, d)
			a = m.M
		}
	}
	return
}
func Fn6853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, L, b, t, N, O, P, i, Q, R, S, o, u, T, v, U int32
	var w, p, V, W, X, x, y, z, Y, Z, q, A, aa, ab, ac, B int32
	var c, C, ad, D, ae, E, af, j, k, ag, ah, e, ai, F, l, G int32
	var H, d, aj, I, J, r, s, K, f, g, ak int32
	var h int64
	_, _, _ = ac, ai, aj
	n = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	if l2 == 2 {
		goto e
	}
	t = 2
	N = Fn4245(m, 16913635, l2, t, t)
	a = m.M
	if N == 0 {
		g = n
		goto a
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = m.G0
	i = P - 16
	m.G0 = i
	Q = Fn1653(m, O, i+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if R == 0 {
		o = Q
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, S, 16791302)
	a = m.M
	o = -1
f:
	m.G0 = i + 16
	if o != -1 {
		goto g
	}
	u = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	v = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if v == u {
		w = u
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = U
h:
	if w != 0 {
		g = n
		goto a
	}
g:
	p = 0
	V = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	W = Fn516(m, V, b, p)
	a = m.M
	if W != 0 {
		g = p
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = 2147483647
	if uint32(x) < uint32(y) {
		goto i
	}
	z = y
c:
	Y = Fn4272(m)
	a = m.M
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = Z
	q = Fn12336(m, o, X, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[22]))
	Fn4273(m, Y)
	a = m.M
	if -1 < q {
		goto d
	}
	if A != 27 {
		goto d
	}
	aa = Fn6923(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	B = 27
j:
	*(*int32)(unsafe.Add(a, _consts[22])) = B
	c = -1
k:
	if c != -1 {
		goto l
	}
	C = 0
	ad = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if D == C {
		E = C
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ae
m:
	if E != 0 {
		g = p
		goto a
	}
l:
	if 1029 < uint32(c+5) {
		goto n
	}
	f = c<<4 + 20252432
b:
	g = f
a:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ak == 0 {
		goto o
	}
	Fn515(m, b)
	a = m.M
o:
	m.G0 = b + 48
	return g
i:
	z = x
	goto c
d:
	if -1 < q {
		c = q
		goto k
	}
	ab = *(*int32)(unsafe.Add(a, _consts[133]))
	ac = Fn4141(m, ab)
	a = m.M
	B = A
	goto j
n:
	if 2147483646 < uint32(c+1073741823) {
		goto p
	}
	af = 0
	j = *(*int32)(unsafe.Add(a, _consts[16]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if k == af {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = ah + -1
	Fn2197(m, k)
	a = m.M
	l = k
r:
	G = c >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = c ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(l+H))) = int32(uint32(c)>>30)&2 | H
	f = l
	goto b
p:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto s
	}
	aj = Fn4137(m)
	a = m.M
	f = 0
	goto b
q:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		ai = Fn4137(m)
		a = m.M
		f = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	F = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < F {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = F + 1
t:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto r
s:
	I = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	J = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < J {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = J + 1
u:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	r = d + 12
	s = c ^ I - I
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	K = int32(uint32(s) >> 30)
	if K != 0 {
		r = r + 4
		s = K
		goto v
	}
	f = d
	goto b
}
func Fn6866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, b, l, n, o, p, u, q, f, g, r, h, v, w, c int32
	var i, s, x, y, z, A, B, C, j, k, D, E, d int32
	_ = E
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		o = l1
		goto g
	}
b:
	b = 0
	l = 1
	n = Fn4244(m, l1, l2, b, l3, 20471132, l, l, b, b, e+12)
	a = m.M
	if n == b {
		d = b
		goto a
	}
	o = n
g:
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn1322(m, u)
	a = m.M
	if q < p {
		d = p
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, f)
	a = m.M
	g = Fn12358(m, q)
	a = m.M
	if g != 0 {
		goto i
	}
	h = 0
j:
	if f != 0 {
		goto k
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return d
c:
	if h != 0 {
		goto l
	}
	d = 20198636
	goto a
m:
	d = 0
	goto a
i:
	if g == 76 {
		goto n
	}
	r = g
o:
	*(*int32)(unsafe.Add(a, _consts[22])) = r
	h = -1
	goto j
n:
	r = 28
	goto o
p:
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if v != 27 {
		goto c
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	i = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s&16 == w {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x & -17
	Fn4219(m, c)
	a = m.M
q:
	if s&8 == 0 {
		goto d
	}
	y = Fn4282(m, c)
	a = m.M
	if 0 <= y {
		goto d
	}
	j = -1
e:
	if j == 0 {
		goto h
	}
	goto m
k:
	Fn4781(m, f)
	a = m.M
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = Fn4829(m)
	a = m.M
	if A == 0 {
		goto f
	}
	B = Fn4809(m)
	a = m.M
	if z != B {
		goto f
	}
	C = Fn6924(m, c)
	a = m.M
	if !(0 <= C) {
		j = -1
		goto e
	}
f:
	j = 0
	goto e
l:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	E = Fn4139(m, D, k, k)
	a = m.M
	d = k
	goto a
}
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, e, b, l, n, o, p, u, q, f, g, r, h, v, w, c int32
	var i, s, x, y, z, A, B, C, j, k, D, E, d int32
	_ = E
	t = m.G0
	e = t - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		o = l1
		goto g
	}
b:
	b = 0
	l = 1
	n = Fn4244(m, l1, l2, b, l3, 20471204, l, l, b, b, e+12)
	a = m.M
	if n == b {
		d = b
		goto a
	}
	o = n
g:
	p = 0
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	q = Fn1322(m, u)
	a = m.M
	if q < p {
		d = p
		goto a
	}
h:
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, f)
	a = m.M
	g = Fn12345(m, q)
	a = m.M
	if g != 0 {
		goto i
	}
	h = 0
j:
	if f != 0 {
		goto k
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return d
c:
	if h != 0 {
		goto l
	}
	d = 20198636
	goto a
m:
	d = 0
	goto a
i:
	if g == 76 {
		goto n
	}
	r = g
o:
	*(*int32)(unsafe.Add(a, _consts[22])) = r
	h = -1
	goto j
n:
	r = 8
	goto o
p:
	if h == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if v != 27 {
		goto c
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	i = c + 12
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if s&16 == w {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x & -17
	Fn4219(m, c)
	a = m.M
q:
	if s&8 == 0 {
		goto d
	}
	y = Fn4282(m, c)
	a = m.M
	if 0 <= y {
		goto d
	}
	j = -1
e:
	if j == 0 {
		goto h
	}
	goto m
k:
	Fn4781(m, f)
	a = m.M
	goto p
d:
	z = *(*int32)(unsafe.Add(a, uint32(c+8)))
	A = Fn4829(m)
	a = m.M
	if A == 0 {
		goto f
	}
	B = Fn4809(m)
	a = m.M
	if z != B {
		goto f
	}
	C = Fn6924(m, c)
	a = m.M
	if !(0 <= C) {
		j = -1
		goto e
	}
f:
	j = 0
	goto e
l:
	k = 0
	D = *(*int32)(unsafe.Add(a, _consts[133]))
	E = Fn4139(m, D, k, k)
	a = m.M
	d = k
	goto a
}
func Fn6871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, g, k, A, h, B, C, l, c, D, E, d, n, o, p, F int32
	var G, q, b, H, I, J, r, K, i, s, t, j, L, u, N, e int32
	var O, P, Q, v, R, S, w, T, x, U, y, V, f int32
	_, _ = O, S
	z = m.G0
	g = z - 16
	m.G0 = g
	if l2 == 2 {
		goto c
	}
	k = 2
	A = Fn4245(m, 16905817, l2, k, k)
	a = m.M
	if A != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = g + 16
	return f
c:
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = Fn1322(m, B)
	a = m.M
	if C < h {
		f = h
		goto a
	}
	l = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	D = *(*int32)(unsafe.Add(a, uint32(c+l)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&16 == 0 {
		goto j
	}
	d = Fn2166(m, l0, 16844428)
	a = m.M
	if d != 0 {
		goto k
	}
	j = 0
d:
	if j == 0 {
		f = h
		goto a
	}
	L = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = L
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(u) < 21 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
	e = -1
m:
	O = base.B2i32(e != -1)
	if e != -1 {
		goto e
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q == P {
		goto e
	}
	v = 0
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	S = Fn4139(m, R, v, v)
	a = m.M
n:
	w = 0
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if x == w {
		y = w
		goto o
	}
	U = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = U
o:
	if y == 0 {
		goto f
	}
	f = 0
	goto a
b:
	H = Fn559(m, b)
	a = m.M
	if H != 0 {
		goto p
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, J, 16811188)
	a = m.M
	i = I
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto h
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	j = i
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		b = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
	b = c
	goto b
k:
	n = Fn504(m, d, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto i
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto i
	}
	Fn2144(m, d)
	a = m.M
i:
	if n != 0 {
		b = n
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, G, 16922086)
	a = m.M
	j = F
	goto d
p:
	r = Fn1655(m, b)
	a = m.M
	if r != -1 {
		goto q
	}
	K = Fn4117(m)
	a = m.M
	if K != 0 {
		i = 0
		goto g
	}
q:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = r
	i = 1
	goto g
f:
	V = Fn1648(m, e)
	a = m.M
	f = V
	goto a
e:
	if e != -1 {
		goto f
	}
	goto n
l:
	N = int32(*(*int16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[134]))))
	e = N
	goto m
}
func Fn6890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, g, h, P, Q, r, d, s, t, u, v, w, l, x, R, y int32
	var S, b, i, z, T, c, U, V, e, A, W, n, X, Y, Z, o int32
	var B, C, aa, f, p, D, E, j, k, F, G, H, I, J, K, ab int32
	var L, N, q int32
	O = 0
	g = *(*int32)(unsafe.Add(a, _consts[16]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	if h == O {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = Q + -1
	Fn2197(m, h)
	a = m.M
	d = h
h:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[16]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	x = d + -4
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | R&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = s
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = s
	y = t + 3824
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	b = d
i:
	if b == 0 {
		return -1
	}
	i = l0
	z = l1
j:
	T = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c = Fn1648(m, T)
	a = m.M
	if c == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	V = m.G0
	e = V - 16
	m.G0 = e
	A = Fn3052(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	if A != 0 {
		goto k
	}
	j = -1
b:
	m.G0 = e + 16
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != -1 {
		goto l
	}
	if 1073741823 < k {
		goto a
	}
	F = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	G = -1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		q = G
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		q = G
		goto c
	}
	Fn2144(m, b)
	a = m.M
	return -1
g:
	r = Fn4220(m, 20190240)
	a = m.M
	if r != 0 {
		d = r
		goto h
	}
	Fn1777(m, 20193444)
	a = m.M
	b = 0
	goto i
c:
	return q
m:
	ab = Fn4654(m, l3, l2, b)
	a = m.M
	if b == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	q = ab
	goto c
l:
	if 1073741823 < k {
		goto e
	}
	J = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	K = z + -1
	if K != 0 {
		i = i + 8
		z = K
		goto j
	}
	goto m
k:
	W = *(*int32)(unsafe.Add(a, _consts[16]))
	Fn3054(m, W, e+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if X&32 != 0 {
		goto n
	}
	if n == 20193232 {
		goto o
	}
	Y = Fn2627(m, n, 20193232)
	a = m.M
	if Y == 0 {
		goto p
	}
o:
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, Z, 16792923)
	a = m.M
	f = -1
f:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		j = f
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if E != 0 {
		j = f
		goto b
	}
	Fn2144(m, p)
	a = m.M
	j = f
	goto b
n:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
q:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
r:
	aa = Fn1792(m, b, o, c)
	a = m.M
	f = aa
	goto f
p:
	Fn4147(m, 16960634, 2799)
	a = m.M
	f = -1
	goto f
}
func Fn6937(m *base.Module, l0 int32) {
	a := m.M
	var b, t, c, h, u, v, i, w, j, x, e, y, k, l, z, n int32
	var f, o, A, B, C, D, p, g, q, E, F, d, G, r, H, s int32
	var I, J int32
	_, _, _, _ = A, D, G, J
	b = l0
	t = m.G0
	c = t - 16
	m.G0 = c
	h = 1
	*(*int32)(unsafe.Add(a, uint32(b<<3)+uint32(_consts[137]))) = h
	*(*int32)(unsafe.Add(a, _consts[138])) = h
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	v = *(*int32)(unsafe.Add(a, _consts[139]))
	i = v + 12
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = w | 2
	j = *(*int32)(unsafe.Add(a, _consts[140]))
	if j == -1 {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(b)
b:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = x
	e = Fn12336(m, j, c+15, 1)
	a = m.M
	if -1 < e {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	if y == 27 {
		goto b
	}
c:
	if e < 0 {
		goto d
	}
	k = e
e:
	if -1 < k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, _consts[141]))
	if z != 0 {
		goto f
	}
	if l == 6 {
		goto a
	}
f:
	n = 20244984
	f = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	if f != 0 {
		goto g
	}
	o = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(o)
	if f == 0 {
		goto i
	}
	Fn4610(m, n)
	a = m.M
i:
	A = 20244988
	B = *(*int32)(unsafe.Add(a, _consts[143]))
	C = *(*int32)(unsafe.Add(a, _consts[144]))
	if B == C {
		goto j
	}
	D = 20248604
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	g = p * 12
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[147]))) = l
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[148]))) = 3497
	q = 1
	E = base.I32_rem_s(p+q, int32(300))
	*(*int32)(unsafe.Add(a, _consts[145])) = E
	F = *(*int32)(unsafe.Add(a, _consts[143]))
	*(*int32)(unsafe.Add(a, _consts[143])) = F + q
j:
	d = int32(*(*uint8)(unsafe.Add(a, _consts[142])))
	G = base.B2i32(d == 1)
	if d == 1 {
		goto k
	}
	r = d
l:
	*(*uint8)(unsafe.Add(a, _consts[142])) = uint8(r)
	if d == 1 {
		goto m
	}
	Fn4611(m, n)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	s = H + 12
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = I | 4
a:
	if b != 17 {
		J = Fn8062(m, b, 3498)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = u
	m.G0 = c + 16
	return
d:
	k = -1
	goto e
g:
	o = f
	goto h
k:
	r = 0
	goto l
}
func Fn7006(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, B, b, k, C, c, D, E, F, G, H, I, J, K, L, N int32
	var f, r, O, j, P, Q, R, S, s, T, l, U, n, o, V, g int32
	var W, X, t, p, Y, Z, h int32
	var u, aa int64
	var v, w, d, x, y, z, A, e, ab, q float64
	_, _ = S, ab
	i = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	k = b + 24
	C = m.G0
	c = C - 32
	m.G0 = c
	D = Fn559(m, l1)
	a = m.M
	if D == i {
		goto f
	}
	u = Fn1671(m, l1)
	a = m.M
	if u != -1 {
		goto g
	}
	E = Fn4117(m)
	a = m.M
	if E == 0 {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = Fn4122(m, G)
	a = m.M
	if H == F {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, I, 16803474)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(k))) = -1
	J = Fn4117(m)
	a = m.M
	if J == 0 {
		goto d
	}
	f = -1
a:
	m.G0 = c + 32
	if f == -1 {
		h = i
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	r = 0
	O = m.G0
	j = O - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, _consts[22])) = r
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aa
	P = Fn12523(m, j+8, b+32)
	a = m.M
	if P != 0 {
		s = r
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, _consts[22]))
	if Q != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = 28
i:
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	S = Fn4141(m, R)
	a = m.M
	s = -1
h:
	m.G0 = j + 16
	if s != 0 {
		h = i
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+48))
	l = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	n = U + 1900
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if l0 != 20475824 {
		goto j
	}
	V = Fn6953(m, n, l, o, 20475824)
	a = m.M
	h = V
b:
	m.G0 = b + 80
	return h
d:
	f = 0
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(k))) = u
	goto d
f:
	v = Fn1341(m, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = v
	if base.F64_ne(v, float64(-1)) != 0 {
		goto k
	}
	K = Fn4117(m)
	a = m.M
	if K != 0 {
		f = -1
		goto a
	}
k:
	w = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(w, w) == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, L, 17027819)
		a = m.M
		f = -1
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	switch i {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	default:
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(d, float64(0)) != 0 {
		goto o
	}
	A = base.F64_floor(z)
p:
	e = A
c:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	ab = Fn12590(m, e, c+8)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(q, float64(-9.223372036854776e+18)) == 0 {
		goto q
	}
	if base.F64_lt(q, float64(9.223372036854776e+18)) != 0 {
		goto r
	}
q:
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, N, 16803474)
	a = m.M
	f = -1
	goto a
l:
	e = base.F64_floor(d)
	goto c
m:
	e = base.F64_ceil(d)
	goto c
n:
	x = Fn12595(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, x)), float64(0.5)) != 0 {
		e = x
		goto c
	}
	y = Fn12595(m, base.F64_mul(d, float64(0.5)))
	a = m.M
	e = base.F64_add(y, y)
	goto c
o:
	A = base.F64_ceil(z)
	goto p
r:
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_trunc_sat_f64_s(q)
	goto d
j:
	if l0 == 20477916 {
		g = 0
		W = Fn6954(m, n, l, o, g, g, g, g, 20198636, g, 20477916)
		a = m.M
		h = W
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	X = m.G0
	t = 16
	p = X - t
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = Fn868(m, Y, l0, 16897951, b)
	a = m.M
	m.G0 = p + t
	h = Z
	goto b
}
func Fn7011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, n, d, t, u, g, F, G, h, H, I, J, i, v, K, w int32
	var L, x, N, O, j, P, Q, R, k, y, S, z, T, A, U, V int32
	var l, W, X, Y, o, B, Z, C, aa, D, p, ab, b, ac, ad, ae int32
	var af, ag, ah, ai, aj, ak, al, am, an, q, r, s, ao, e, ap, aq int32
	var c, f int32
	_, _, _ = ag, aj, an
	E = m.G0
	n = E - 16
	m.G0 = n
	if l1 == 0 {
		goto c
	}
	if l2 != 3 {
		goto c
	}
	if l3 == 0 {
		g = l1
		goto f
	}
c:
	d = 0
	t = 3
	u = Fn4244(m, l1, l2, d, l3, 20476072, t, t, d, d, n+4)
	a = m.M
	if u == d {
		f = d
		goto b
	}
	g = u
f:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = m.G0
	h = G - 16
	m.G0 = h
	H = Fn1653(m, F, h+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if I == 0 {
		i = H
		goto g
	}
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, J, 16791302)
	a = m.M
	i = -1
g:
	m.G0 = h + 16
	if i != -1 {
		goto d
	}
	v = 0
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	w = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if w == v {
		x = v
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = L
h:
	if x == 0 {
		goto d
	}
	f = 0
b:
	m.G0 = n + 16
	return f
d:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = m.G0
	j = O - 16
	m.G0 = j
	P = Fn1653(m, N, j+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if Q == 0 {
		k = P
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, R, 16791302)
	a = m.M
	k = -1
i:
	m.G0 = j + 16
	if k != -1 {
		goto j
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	z = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if z == y {
		A = y
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = T
k:
	if A != 0 {
		f = 0
		goto b
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(g+8)))
	V = m.G0
	l = V - 16
	m.G0 = l
	W = Fn1653(m, U, l+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if X == 0 {
		o = W
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Y, 16791302)
	a = m.M
	o = -1
l:
	m.G0 = l + 16
	if o != -1 {
		p = o
		goto e
	}
	B = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if C == B {
		D = B
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = aa
m:
	if D == 0 {
		p = -1
		goto e
	}
	f = 0
	goto b
e:
	ab = m.G0
	b = ab - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	ac = Fn7029(m, i, k, p, b+60, b+52, b+56)
	a = m.M
	switch ac + 4 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	default:
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if l0 != 20475824 {
		goto q
	}
	ao = Fn6953(m, s, r, q, 20475824)
	a = m.M
	c = ao
a:
	m.G0 = b + 64
	f = c
	goto b
o:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn4103(m, am, 17036582, b+48)
	a = m.M
	c = al
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = Fn4103(m, ai, 16958633, b+32)
	a = m.M
	c = ah
	goto a
n:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 42945377992705
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = Fn4103(m, af, 16956848, b+16)
	a = m.M
	c = ae
	goto a
q:
	if l0 == 20477916 {
		e = 0
		ap = Fn6954(m, s, r, q, e, e, e, e, 20198636, e, 20477916)
		a = m.M
		c = ap
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	aq = Fn867(m, l0, 16897951, b)
	a = m.M
	c = aq
	goto a
}
func Fn7030(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var I, b, c, r, d, e, s, t, u, f, v, J, w, g, h, K int32
	var i, x, j, k, y, z, A, l, B, L, C, n, o, N, D, p int32
	var E, O, F, P, Q, G, R, H, q int32
	I = m.G0
	b = I - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20477916 {
		goto h
	}
	r = 20477916
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto i
	}
	e = c
j:
	if e != r {
		goto k
	}
	h = 1
d:
	if h == 0 {
		goto e
	}
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if K == 0 {
		goto e
	}
	D = 24
l:
	p = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	if p == 20198636 {
		goto a
	}
	if p != 0 {
		goto m
	}
a:
	q = 20275416
f:
	m.G0 = b + 112
	return q
m:
	E = 0
	O = Fn7031(m, b, l1, p, l2)
	a = m.M
	if O < E {
		q = E
		goto f
	}
	F = Fn12685(m, b)
	a = m.M
	if -1 < F {
		goto n
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, Q, 16900328)
	a = m.M
	H = P
o:
	q = H
	goto f
e:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20476700 {
		goto p
	}
	x = 20476700
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto q
	}
	k = i
r:
	if k != x {
		goto s
	}
	o = 1
g:
	if o == 0 {
		goto a
	}
p:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if N == 0 {
		goto a
	}
	D = 20
	goto l
b:
	h = g
	goto d
i:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if u < 1 {
		g = t
		goto b
	}
	f = d + 16
	v = u
t:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if J == r {
		goto u
	}
	w = v + -1
	if w == 0 {
		g = t
		goto b
	}
	f = f + 4
	v = w
	goto t
v:
	g = 0
	goto b
k:
	s = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if s != 0 {
		e = s
		goto j
	}
	goto v
u:
	h = 1
	goto d
c:
	o = n
	goto g
q:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if A < 1 {
		n = z
		goto c
	}
	l = j + 16
	B = A
w:
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if L == x {
		goto x
	}
	C = B + -1
	if C == 0 {
		n = z
		goto c
	}
	l = l + 4
	B = C
	goto w
y:
	n = 0
	goto c
s:
	y = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if y != 0 {
		k = y
		goto r
	}
	goto y
x:
	o = 1
	goto g
n:
	G = 0
	R = Fn3050(m, b, F, 1, G, G)
	a = m.M
	H = R
	goto o
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, t, g, h, u, v, w, i, x, N, y, j, k, z, l int32
	var b, n, A, o, p, B, C, D, q, E, O, F, r, s, G, H int32
	var P, Q, I, R, S, J, T, U, c, K, L, d int32
	e = 20199428
	if uint32(l2+-4) < 4294967294 {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20478816 {
		goto g
	}
	t = 20478816
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto h
	}
	h = f
i:
	if h != t {
		goto j
	}
	k = 1
d:
	if k == 0 {
		d = e
		goto a
	}
g:
	z = 8
	l = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	b = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == 20474960 {
		goto k
	}
	A = 20474960
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto l
	}
	p = n
m:
	if p != A {
		goto n
	}
	s = 1
e:
	if s == 0 {
		d = e
		goto a
	}
k:
	G = 0
	H = 12
	P = *(*int32)(unsafe.Add(a, uint32(l+H)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+H)))
	if P != Q {
		c = G
		goto f
	}
	I = 16
	R = *(*int32)(unsafe.Add(a, uint32(l+I)))
	S = *(*int32)(unsafe.Add(a, uint32(b+I)))
	if R != S {
		c = G
		goto f
	}
	J = 20
	T = *(*int32)(unsafe.Add(a, uint32(l+J)))
	U = *(*int32)(unsafe.Add(a, uint32(b+J)))
	c = base.B2i32(T == U)
f:
	if l2 != 2 {
		goto o
	}
	if c != 0 {
		goto p
	}
	K = 20150632
q:
	return K
a:
	return d
b:
	k = j
	goto d
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if w < 1 {
		j = v
		goto b
	}
	i = g + 16
	x = w
r:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if N == t {
		goto s
	}
	y = x + -1
	if y == 0 {
		j = v
		goto b
	}
	i = i + 4
	x = y
	goto r
t:
	j = 0
	goto b
j:
	u = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if u != 0 {
		h = u
		goto i
	}
	goto t
s:
	k = 1
	goto d
c:
	s = r
	goto e
l:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if D < 1 {
		r = C
		goto c
	}
	q = o + 16
	E = D
u:
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if O == A {
		goto v
	}
	F = E + -1
	if F == 0 {
		r = C
		goto c
	}
	q = q + 4
	E = F
	goto u
w:
	r = 0
	goto c
n:
	B = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if B != 0 {
		p = B
		goto m
	}
	goto w
v:
	s = 1
	goto e
o:
	if c != 0 {
		goto x
	}
	L = 20150616
y:
	d = L
	goto a
p:
	K = 20150616
	goto q
x:
	L = 20150632
	goto y
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, g, p, G, h, H, I, J, c, K, L, N, q, O, b, P int32
	var i, Q, j, R, r, k, S, l, d, s, t, u, v, n, w, x int32
	var y, o, z, A, T, e, B, U, V, W, X, C, Y, Z, aa, ab int32
	var ac, D, E, f int32
	_ = O
	F = m.G0
	g = F - 16
	m.G0 = g
	if l2 == 2 {
		goto d
	}
	p = 2
	G = Fn4245(m, 16862361, l2, p, p)
	a = m.M
	if G != 0 {
		goto d
	}
	f = 0
c:
	m.G0 = g + 16
	return f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&16 != 0 {
		goto e
	}
	J = m.G0
	c = J - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if h != 20198636 {
		goto f
	}
	q = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17002314
	*(*int32)(unsafe.Add(a, uint32(c))) = 16862361
	O = Fn4103(m, K, 16847981, c)
	a = m.M
	m.G0 = c + 16
	f = 0
	goto c
e:
	b = Fn3114(m, h, g+12)
	a = m.M
	if b != 0 {
		goto h
	}
	f = 0
	goto c
f:
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	q = N
	goto g
h:
	if b&3 == 0 {
		d = b
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if P != 0 {
		goto i
	}
	B = b - b
j:
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if B != U {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, W, 16867040)
		a = m.M
		f = V
		goto c
	}
	X = 0
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	Y = *(*int32)(unsafe.Add(a, _consts[16]))
	Z = Fn2184(m, C)
	a = m.M
	if Z != 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, aa, 16927824)
	a = m.M
	D = -1
l:
	if D != 0 {
		goto m
	}
	E = 20198636
n:
	f = E
	goto c
b:
	B = e - b
	goto j
a:
	s = d + -5
	t = d + -4
o:
	u = 4
	v = s + u
	n = t + u
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	x = -2139062144
	if (16843008-w|w)&x == x {
		s = v
		t = n
		goto o
	}
	y = v
	o = n
p:
	z = 1
	A = y + z
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if T != 0 {
		y = A
		o = o + z
		goto p
	}
	e = A
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		e = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		e = j
		goto b
	}
	r = 3
	k = b + r
	if k&r == 0 {
		d = k
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if S == 0 {
		e = k
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		e = l
		goto b
	}
	d = l
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[149])))
	ac = Fn1870(m, ab, b, C)
	a = m.M
	D = ac
	goto l
m:
	E = X
	goto n
}
func Fn7225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, x, b, e, l, p, q, r, s, t, n, y, c, h, z, A int32
	var B, i, u, v, w, o, C, d, j, D, E, F, k, f int32
	g = 0
	x = m.G0
	b = x - 32
	m.G0 = b
	e = Fn2703(m, l0, g)
	a = m.M
	if e == 0 {
		f = g
	} else {
		l = Fn571(m, l0)
		a = m.M
		if l != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			if -1 < s {
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
				u = 16985578
				v = 16
				w = b + v
				o = 0
				C = m.G0
				d = C - v
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d))) = w
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
				j = Fn4648(m, u, o)
				a = m.M
				if j < o {
					k = o
				} else {
					if j != 0 {
						D = *(*int32)(unsafe.Add(a, uint32(d)+12))
						*(*int32)(unsafe.Add(a, uint32(d)+4)) = D
						if j != 1 {
							F = Fn4650(m, d+8, d+4, 0, j)
							a = m.M
							k = F
						} else {
							E = Fn4649(m, d+8, d+4)
							a = m.M
							k = E
						}
					} else {
						k = 20198636
					}
				}
				m.G0 = d + 16
				f = k
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(b))) = r
				t = 16985587
				n = 0
				y = m.G0
				c = y - 16
				m.G0 = c
				*(*int32)(unsafe.Add(a, uint32(c))) = b
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
				h = Fn4648(m, t, n)
				a = m.M
				if h < n {
					i = n
				} else {
					if h != 0 {
						z = *(*int32)(unsafe.Add(a, uint32(c)+12))
						*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
						if h != 1 {
							B = Fn4650(m, c+8, c+4, 0, h)
							a = m.M
							i = B
						} else {
							A = Fn4649(m, c+8, c+4)
							a = m.M
							i = A
						}
					} else {
						i = 20198636
					}
				}
				m.G0 = c + 16
				f = i
			}
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < p {
				f = g
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = q
				if q != 0 {
					f = g
				} else {
					Fn2144(m, e)
					a = m.M
					f = g
				}
			}
		}
	}
	m.G0 = b + 32
	return f
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, A, g, B, C, d, D, E, F, h, n, G, o, H, p, i int32
	var I, J, K, q, b, j, L, r, s, e, t, u, f, v, w, x int32
	var N, y, c, z, k int32
	l = 2
	if uint32(l2+-1) < uint32(l) {
		goto e
	}
	A = Fn4245(m, 16904541, l2, 1, 2)
	a = m.M
	if A == 0 {
		return 0
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		i = l
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = m.G0
	d = C - 16
	m.G0 = d
	D = Fn1653(m, B, d+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		h = D
		goto f
	}
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4116(m, F, 16791302)
	a = m.M
	h = -1
f:
	m.G0 = d + 16
	if h != -1 {
		i = h
		goto a
	}
	n = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	o = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if o == n {
		p = n
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = H
g:
	if p == 0 {
		i = -1
		goto a
	}
	return 0
a:
	if g == 0 {
		goto h
	}
	if g != 20198636 {
		c = g
		goto i
	}
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[16]))
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
	if K == 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[152]))
	b = Fn3052(m, 16953948)
	a = m.M
	if b != 0 {
		goto k
	}
	x = -1
l:
	if x != 0 {
		k = I
		goto c
	}
j:
	N = *(*int32)(unsafe.Add(a, _consts[151]))
	if N != 0 {
		goto m
	}
	y = 50584
n:
	c = 20243040 + y
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	k = c
c:
	return k
k:
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[129]))
	if q != 0 {
		goto o
	}
	r = L
p:
	s = 0
	e = Fn3416(m, b, r, i, s, s)
	a = m.M
	if e != 0 {
		goto q
	}
	f = -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	x = f
	goto l
q:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		f = j
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		f = j
		goto b
	}
	Fn2144(m, e)
	a = m.M
	f = j
	goto b
o:
	r = q
	goto p
m:
	y = 32700
	goto n
}
func Fn7335(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, Z, aa, A, G, n, e, o, f, H, ab, p, I, J, q, ac int32
	var r, K, L, s, ad, t, N, O, u, ae, P, g, c, d, af, w int32
	var B, ag, Q, R, S, C, D, x, j, k, y, T, ah, U, E, V int32
	var b, ai, aj, W, ak, al, am, an, ao, i, X, ap, Y, v, F, l int32
	var z int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		Z = 0
		aa = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aa, 17015398)
		a = m.M
		return Z
	}
	A = 0
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G <= n {
		z = A
		goto d
	}
	e = G - n
	if e == 0 {
		z = A
		goto d
	}
	o = h + n
	f = o + 16
	H = 0
	if f&3 == H {
		goto h
	}
	if e == 0 {
		goto h
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ab != 10 {
		goto j
	}
	j = f
	k = e
b:
	y = j
	T = k
k:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ah != 10 {
		goto l
	}
	E = y
m:
	if E == 0 {
		b = e
		goto n
	}
	V = E - f + 1
	if V == 0 {
		z = A
		goto d
	}
	b = V
n:
	if n != 0 {
		goto e
	}
	if b < 2 {
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if b != ai {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if aj != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W <= 1073741823 {
		goto o
	}
	return h
d:
	return z
f:
	E = 0
	goto m
a:
	if g == 0 {
		goto f
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if af == 10 {
		D = c
		x = d
		goto i
	}
	if uint32(d) < 4 {
		D = c
		x = d
		goto i
	}
	w = c
	B = d
p:
	ag = *(*int32)(unsafe.Add(a, uint32(w)))
	Q = ag ^ 168430090
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		j = w
		k = B
		goto b
	}
	S = w + 4
	C = B + -4
	if 3 < uint32(C) {
		w = S
		B = C
		goto p
	}
	D = S
	x = C
i:
	if x == 0 {
		goto f
	}
	j = D
	k = x
	goto b
h:
	g = base.B2i32(e != H)
	c = f
	d = e
	goto a
j:
	p = e + -1
	I = 0
	J = base.B2i32(p != I)
	q = o + 17
	if q&3 == I {
		g = J
		c = q
		d = p
		goto a
	}
	if p == 0 {
		g = J
		c = q
		d = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ac == 10 {
		j = q
		k = p
		goto b
	}
	r = e + -2
	K = 0
	L = base.B2i32(r != K)
	s = o + 18
	if s&3 == K {
		g = L
		c = s
		d = r
		goto a
	}
	if r == 0 {
		g = L
		c = s
		d = r
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if ad == 10 {
		j = s
		k = r
		goto b
	}
	t = e + -3
	N = 0
	O = base.B2i32(t != N)
	u = o + 19
	if u&3 == N {
		g = O
		c = u
		d = t
		goto a
	}
	if t == 0 {
		g = O
		c = u
		d = t
		goto a
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ae == 10 {
		j = u
		k = t
		goto b
	}
	P = e + -4
	g = base.B2i32(P != 0)
	c = o + 20
	d = P
	goto a
l:
	U = T + -1
	if U != 0 {
		y = y + 1
		T = U
		goto k
	}
	goto f
e:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + n
	if -1 < b {
		goto q
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, al, 16907759)
	a = m.M
	l = ak
c:
	z = l
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = W + 1
	return h
q:
	if f == 0 {
		goto r
	}
	if b == 1 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		l = am*24 + 20268852
		goto c
	}
r:
	if b == 0 {
		l = 20268832
		goto c
	}
	if !(uint32(b) < 2147483631) {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4116(m, ao, 16928966)
		a = m.M
		l = an
		goto c
	}
	i = Fn2372(m, b+17)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20154224
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < X {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = X + 1
t:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(i+8))) = b
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(i+b+16))) = uint8(ap)
	v = i
u:
	if f == 0 {
		F = v
		goto g
	}
	if b == 0 {
		F = v
		goto g
	}
	base.MemoryCopy(m, v+16, f, b)
	l = v
	goto c
g:
	l = F
	goto c
s:
	Y = Fn4137(m)
	a = m.M
	if Y != 0 {
		v = Y
		goto u
	}
	F = 0
	goto g
}
func Fn7353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, d, q, r, f, s, b, g, e, h, i int32
	var c int32
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if j == 0 {
		goto b
	}
c:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4116(m, l, 16805795)
	a = m.M
	return k
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, p, 17015398)
		a = m.M
		return o
	}
	d = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	r = *(*int32)(unsafe.Add(a, uint32(q+12)))
	f = *(*int32)(unsafe.Add(a, uint32(r+40)))
	s = *(*int32)(unsafe.Add(a, uint32(f+152)))
	b = m.T0[s].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	if b == d {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	e = Fn2001(m, b, 284)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
a:
	return c
}
func Fn7407(m *base.Module, l0 int32) int64 {
	a := m.M
	var v, c, w, d, j, x, g, e, k, y, z, A, B, C, D, E int32
	var l, n, o, p, q, F, r, G, s, H, I int32
	var t, u, f, b, i, h int64
	_, _ = E, I
	v = m.G0
	c = v - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	d = Fn873(m, 20300532, c+12, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto f
	}
	h = -1
a:
	m.G0 = c + 16
	return h
f:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	x = m.G0
	g = x - 16
	m.G0 = g
	e = Fn507(m, d)
	a = m.M
	if e != 0 {
		goto g
	}
	b = -1
b:
	m.G0 = g + 16
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	i = -1
	if i < b {
		goto h
	}
	q = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	r = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if r == q {
		s = q
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = G
i:
	if s != 0 {
		h = i
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = b
	H = *(*int32)(unsafe.Add(a, _consts[133]))
	I = Fn4103(m, H, 16945270, c)
	a = m.M
	h = i
	goto a
g:
	t = Fn1671(m, e)
	a = m.M
	if t != -1 {
		f = t
		goto e
	}
	k = Fn4117(m)
	a = m.M
	if k == 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[11]))
	A = Fn4118(m, k, z)
	a = m.M
	if A == y {
		goto c
	}
	Fn4127(m)
	a = m.M
	if j != 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if B&3 == 2 {
		goto k
	}
	u = 9223372036854775807
l:
	f = u
e:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		b = f
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		b = f
		goto b
	}
	Fn2144(m, e)
	a = m.M
	b = f
	goto b
c:
	f = -1
	goto e
j:
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	E = Fn4103(m, j, 16871064, g)
	a = m.M
	goto c
k:
	u = int64(-9223372036854775807 - 1)
	goto l
h:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = b
	h = b
	goto a
}
func Fn7408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, J, K, u, L, N, c, O, d, P, v, w, Q, R, S, T int32
	var U, V, h, i, W, X, e, Y, x, j, o, y, z, p, k, q int32
	var f, A int32
	var l, r, g, Z, B, aa, C, D, ab, n, E, F, b, G, H, s int64
	var I int64
	_, _ = S, Y
	t = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t < J {
		goto e
	}
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L == K {
		goto f
	}
	Fn4116(m, u, 16954067)
	a = m.M
	return 0
e:
	N = m.G0
	c = N - 16
	m.G0 = c
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	d = Fn873(m, 20300532, c+12, -2147483647, 0)
	a = m.M
	if d != 0 {
		goto g
	}
	g = -1
b:
	m.G0 = c + 16
	if g == -1 {
		A = t
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if T == 0 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if Z != -1 {
		goto j
	}
i:
	B = 0
	U = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if U == 0 {
		n = B
		goto c
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if aa == -1 {
		n = B
		goto c
	}
j:
	C = 0
	D = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if D < C {
		n = C
		goto c
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	n = ab - D
c:
	E = n + g
	F = 0
	if F < E {
		goto k
	}
	b = F
l:
	if 1029 < uint64(b+5) {
		goto m
	}
	f = base.I32_wrap_i64(b)<<4 + 20252432
a:
	A = f
h:
	return A
f:
	Fn4116(m, u, 16801249)
	a = m.M
	return 0
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	l = Fn7260(m, d, P)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	r = -1
	if r < l {
		goto n
	}
	Q = Fn4117(m)
	a = m.M
	if Q != 0 {
		g = r
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	R = *(*int32)(unsafe.Add(a, _consts[133]))
	S = Fn4103(m, R, 16945270, c)
	a = m.M
	g = r
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = l
	g = l
	goto b
k:
	b = E
	goto l
m:
	if 2147483646 < uint64(b+1073741823) {
		goto o
	}
	V = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if i == V {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = X + -1
	Fn2197(m, i)
	a = m.M
	j = i
q:
	o = base.I32_wrap_i64(b)
	y = o >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = o ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(j+z))) = int32(uint32(o)>>30)&2 | z
	f = j
	goto a
o:
	G = b >> 63
	H = b ^ G - G
	if uint64(H) < 1152921504606846976 {
		goto r
	}
	p = 3
s:
	k = Fn1646(m, p)
	a = m.M
	if k != 0 {
		goto t
	}
	f = 0
	goto a
p:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		Y = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	x = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < x {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = x + 1
u:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(k+8))) = p<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	q = k + 12
	s = H
v:
	*(*int32)(unsafe.Add(a, uint32(q))) = base.I32_wrap_i64(s) & 1073741823
	I = int64(uint64(s) >> 30)
	if I != 0 {
		q = q + 4
		s = I
		goto v
	}
	f = k
	goto a
r:
	p = 2
	goto s
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, e, g, l, h, f, i, j, d int32
	k = m.G0
	c = k - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		f = Fn873(m, l1, c+8, -2147483646, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			d = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				d = f
			} else {
				Fn2144(m, b)
				a = m.M
				d = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			d = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			d = e
		}
	}
	m.G0 = c + 16
	return d
}
func Fn7483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, 20289856, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, 20298592, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7485(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, 20297448, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, 20302092, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, 20292432, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, g, n, c, h, e, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20252432
		g = 0
		n = Fn873(m, 20298988, b+8, -2147483646, g)
		a = m.M
		c = n
		h = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		l = Fn873(m, 20298060, b+4, -2147483647, 0)
		a = m.M
		c = l
		h = 1
	}
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(h)
	if c != 0 {
		e = 0
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
			d = e
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
				d = e
			} else {
				Fn2144(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn7490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, c, g, h, l, e, f, i, j, n, o, d int32
	var p, q int64
	k = m.G0
	b = k - 32
	m.G0 = b
	c = Fn561(m, l1)
	a = m.M
	if c != 0 {
		g = -1
		h = 1
		l = Fn1664(m, c, b, 21, h, 0, h)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		if g < l {
			if 1073741823 < e {
			} else {
				j = e + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = j
				if j != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
			p = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(l0))) = p
			n = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0+8))) = n
			q = *(*int64)(unsafe.Add(a, uint32(b)+12))
			*(*int64)(unsafe.Add(a, uint32(l0+12))) = q
			o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
			*(*uint8)(unsafe.Add(a, uint32(l0+20))) = uint8(o)
			d = 0
		} else {
			if 1073741823 < e {
				d = g
			} else {
				f = -1
				i = e + f
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
					d = f
				} else {
					Fn2144(m, c)
					a = m.M
					d = f
				}
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 32
	return d
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, w, g, x, y, o, z, A, B, C, D, E, F, G, b, p int32
	var H, I, h, i, J, K, d, L, q, j, r, s, c, N, t, u int32
	var k, l, v, e, f int32
	_, _, _ = D, L, N
	n = 0
	w = m.G0
	g = w - 16
	m.G0 = g
	x = int32(*(*int8)(unsafe.Add(a, uint32(l0+32))))
	if n < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, y, 16801249)
	a = m.M
	f = n
a:
	m.G0 = g + 16
	return f
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if z&16 == 0 {
		A = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = 0
		C = *(*int32)(unsafe.Add(a, _consts[0]))
		D = Fn4103(m, C, 17046460, g)
		a = m.M
		f = B
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if E != 0 {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, G, 16925711)
		a = m.M
		f = F
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if b < 1 {
		goto d
	}
	p = 0
	H = Fn7515(m, l0, l1)
	a = m.M
	if H < p {
		f = p
		goto a
	}
d:
	if 1029 < uint32(b+5) {
		goto e
	}
	e = b<<4 + 20252432
b:
	f = e
	goto a
e:
	if 2147483646 < uint32(b+1073741823) {
		goto f
	}
	I = 0
	h = *(*int32)(unsafe.Add(a, _consts[16]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	if i == I {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = K + -1
	Fn2197(m, i)
	a = m.M
	j = i
h:
	r = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ r - r
	s = 8
	*(*int32)(unsafe.Add(a, uint32(j+s))) = int32(uint32(b)>>30)&2 | s
	e = j
	goto b
f:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto i
	}
	N = Fn4137(m)
	a = m.M
	e = 0
	goto b
g:
	d = Fn2372(m, 16)
	a = m.M
	if d == 0 {
		L = Fn4137(m)
		a = m.M
		e = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	q = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = q + 1
j:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = 1
	j = d
	goto h
i:
	t = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < u {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = u + 1
k:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	k = c + 12
	l = b ^ t - t
l:
	*(*int32)(unsafe.Add(a, uint32(k))) = l & 1073741823
	v = int32(uint32(l) >> 30)
	if v != 0 {
		k = k + 4
		l = v
		goto l
	}
	e = c
	goto b
}
func Fn7554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, y, c, z, g, A, o, p, h, q, r, B, i, C, s, D int32
	var E, F, G, j, H, t, u, I, J, K, d, v, L, N, O, P int32
	var Q, e, b, k, R, f, w, x, l int32
	_, _ = G, Q
	n = 20489836
	y = m.G0
	c = y - 16
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if g == 0 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if A == n {
		j = g
		goto e
	}
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 2 {
		goto d
	}
	h = o + 20
	q = p + -1
i:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if B&2 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if i == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if C == n {
		j = i
		goto e
	}
f:
	s = q + -1
	if s != 0 {
		h = h + 4
		q = s
		goto i
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = Fn4103(m, F, 16923199, c)
	a = m.M
	j = E
e:
	m.G0 = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(j+12)))
	t = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if l0 == t {
		goto j
	}
	if l2 == 0 {
		goto a
	}
	u = 148
	I = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	J = *(*int32)(unsafe.Add(a, uint32(t+u)))
	if I == J {
		goto g
	}
a:
	b = Fn571(m, l1)
	a = m.M
	if b != 0 {
		goto k
	}
	return 0
g:
	K = m.G0
	d = K - 16
	m.G0 = d
	v = 1
	if l2 == 0 {
		e = v
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if L == 20190240 {
		goto l
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	e = 0
b:
	m.G0 = d + 16
	if e != 0 {
		goto a
	}
	return 0
j:
	if l2 == 0 {
		goto a
	}
	goto g
l:
	N = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if N == 0 {
		e = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16888655
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = Fn4103(m, P, 16806929, d)
	a = m.M
	e = O
	goto b
k:
	k = 0
	R = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	f = m.T0[R].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if f != 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		l = k
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		l = k
		goto c
	}
	Fn2144(m, b)
	a = m.M
	return 0
c:
	return l
m:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = b
	l = f
	goto c
}
func Fn7588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn7603(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, A, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[16]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2365(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	Fn2365(m, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, f, G, c, H, l, n, I, J, K, L, o, N, O, P, d int32
	var p, Q, R, q, S, T, r, s, U, t, u, g, h, i, v, w int32
	var x, y, z, j, A, B, V, W, C, b, D, E, F, e int32
	_ = L
	k = 20199428
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = m.G0
	c = G - 16
	m.G0 = c
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if H&2 != 0 {
		goto d
	}
	n = 16917258
e:
	I = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = Fn4103(m, K, n, c)
	a = m.M
	o = J
f:
	m.G0 = c + 16
	if uint32(l2+-4) < 4294967294 {
		e = k
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	O = *(*int32)(unsafe.Add(a, uint32(o+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if N != P {
		e = k
		goto b
	}
	if l0 != l1 {
		goto g
	}
	E = base.B2i32(l2 == 2)
h:
	if E != 0 {
		goto i
	}
	F = 20150632
j:
	e = F
b:
	return e
d:
	l = *(*int32)(unsafe.Add(a, uint32(f+448)))
	if l != 0 {
		o = l
		goto f
	}
	n = 16923433
	goto e
g:
	d = 0
	p = 28
	Q = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	R = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	if Q != R {
		b = d
		goto a
	}
	q = 36
	S = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	T = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if S != T {
		b = d
		goto a
	}
	r = 40
	s = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	if s != U {
		b = d
		goto a
	}
	t = 44
	u = s << 2
	g = 0
	if u == g {
		j = g
		goto c
	}
	h = l0 + t
	i = l1 + t
	v = u
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if w != x {
		goto l
	}
	y = 1
	z = v + -1
	if z != 0 {
		h = h + y
		i = i + y
		v = z
		goto k
	}
	j = g
c:
	if j != 0 {
		b = d
		goto a
	}
	A = 0
	B = 24
	V = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	W = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	C = Fn2162(m, V, W, 2)
	a = m.M
	if C < A {
		e = A
		goto b
	}
	b = C
a:
	if l2 == 3 {
		goto m
	}
	D = b
n:
	E = D
	goto h
l:
	j = w - x
	goto c
m:
	D = base.B2i32(b == 0)
	goto n
i:
	F = 20150616
	goto j
}
func Fn7745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, E, F, G, n, H, e, I, J, K, o, p, L, q, r int32
	var s, N, t, O, u, P, v, Q, h, w, R, i, j, x, S, k int32
	var b, f, T, y, z, d, c, U, A, l int32
	var V, B, g int64
	_, _, _ = S, T, U
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, F, 16870306)
		a = m.M
		return E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	n = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	if l1 != 0 {
		goto e
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	g = -1
a:
	m.G0 = e + 16
	t = 0
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
f:
	if v != 0 {
		l = n
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(G+20)))
	h = Fn7731(m, Q)
	a = m.M
	if h == 0 {
		l = n
		goto b
	}
	w = h + 8
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	i = R + 36
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if j != 0 {
		goto g
	}
	x = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(x)
	if j != 0 {
		S = Fn4595(m, i, -1, 1)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(k+32))) = 3
	*(*int64)(unsafe.Add(a, uint32(k+16))) = g
	b = k + 36
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	T = base.B2i32(f == 1)
	if f == 1 {
		goto i
	}
	y = f
j:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(y)
	if f == 1 {
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z&1 == 0 {
		goto d
	}
	d = z
k:
	if d&2 == 0 {
		goto l
	}
	Fn4674(m, b, 1904, b)
	a = m.M
c:
	l = h
b:
	return l
e:
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&1 == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4116(m, K, 16951298)
		a = m.M
		g = -1
		goto a
	}
	o = 8
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if !(uint32(o) < uint32(p&-5)) {
		L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		g = base.I64_extend_i32_u(L * (1 - p&3))
		goto a
	}
	q = 8
	r = 1
	s = 0
	N = Fn1664(m, l1, e+q, q, r, s, r)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if N < s {
		goto m
	}
	B = V
n:
	g = B
	goto a
m:
	B = -1
	goto n
g:
	x = j
	goto h
i:
	y = 0
	goto j
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto d
l:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	U = base.B2i32(c == d&255)
	if c == d&255 {
		goto p
	}
	A = c
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(A)
	if c == d&255 {
		goto c
	}
	if c&1 != 0 {
		d = c
		goto k
	}
	goto o
p:
	A = 0
	goto q
}
func Fn7905(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, q, S, r, f, g, T, U, s, b, t, u, v, V int32
	var w, x, y, z, A, k, B, W, C, X, d, h, l, Y, D, E int32
	var F, Z, G, H, I, i, j, aa, ab, J, e, K, L, N, O, n int32
	var P, ac, Q, ad, R int32
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		goto e
	}
	p = o
	c = 1
f:
	q = p & 255
	if q == 0 {
		goto a
	}
	if q == 127 {
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	p = S
	c = c + 1
	goto f
e:
	H = 0
	I = 0
	i = *(*int32)(unsafe.Add(a, _consts[16]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90])))
	if j == I {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91]))) = ab + -1
	Fn2197(m, j)
	a = m.M
	e = j
h:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	n = e + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = n
	P = e + -4
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ac&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = H
	*(*int32)(unsafe.Add(a, uint32(e+8))) = H
	Q = K + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = n
	R = e
i:
	return R
a:
	if -1 < c {
		goto j
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	d = 0
b:
	if d == 0 {
		return 0
	}
	h = l0
	l = 0
k:
	Y = int32(*(*int8)(unsafe.Add(a, uint32(h))))
	D = Fn1648(m, Y)
	a = m.M
	if D != 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if E <= 1073741823 {
		goto m
	}
	return 0
j:
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	if g == r {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = U + -1
	Fn2197(m, g)
	a = m.M
	b = g
o:
	if c != 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
q:
	x = *(*int32)(unsafe.Add(a, _consts[16]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	B = b + -4
	W = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | W&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	C = x + 3824
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	d = b
	goto b
c:
	d = w
	goto b
n:
	s = Fn4220(m, 20187664)
	a = m.M
	if s == 0 {
		w = r
		goto c
	}
	b = s
	goto o
p:
	t = Fn2363(m, c, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = t
	if t != 0 {
		goto q
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	V = Fn4137(m)
	a = m.M
	w = V
	goto c
r:
	return d
l:
	Z = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(Z+l))) = D
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 127 {
		goto s
	}
	if G != 0 {
		h = h + 1
		l = l + 4
		goto k
	}
s:
	goto r
m:
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		return 0
	}
	Fn2144(m, d)
	a = m.M
	return 0
t:
	R = I
	goto i
g:
	J = Fn4220(m, 20187664)
	a = m.M
	if J == 0 {
		goto t
	}
	e = J
	goto h
}
func Fn8013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn8094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, j, f, g, h, k, l, b, e, i, n, o, c int32
	d = -6
	if l2 == 0 {
		c = d
		goto a
	}
	if l3 != 56 {
		c = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if j&255 != 49 {
		c = d
		goto a
	}
	if l0 != 0 {
		goto b
	}
	return -2
a:
	return c
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f != 0 {
		h = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	g = 4447
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	h = g
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if k != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 4448
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l, 1, 7120)
	a = m.M
	if b == 0 {
		return -4
	}
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16180
	i = Fn8093(m, l0, l1)
	a = m.M
	if i == e {
		c = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	m.T0[o].(func(*base.Module, int32, int32))(m, n, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	c = i
	goto a
}
func Fn8121(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, q, r, s, h, t, u int64
	var c, i, f, b, v, g, d, w, e int32
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn12723(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if v&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	if b == 0 {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	h = base.I64_extend_i32_u(int32(4))
	g = base.I32_wrap_i64(h * h)
	d = Fn12723(m, g)
	a = m.M
	if d == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if w&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, d, int32(0), g)
b:
	if d == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(d))) = u
	e = Fn12723(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	return e
d:
	return 0
c:
	Fn12726(m, b)
	a = m.M
	goto d
e:
	Fn12726(m, d)
	a = m.M
	goto c
	goto c
}
func Fn8131(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t int64
	var d, f, g, b, u, h, c, v, w, e int32
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn12723(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if u&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), g)
a:
	if b == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(5)) * base.I64_extend_i32_u(int32(4)))
	c = Fn12723(m, h)
	a = m.M
	if c == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if v&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), h)
b:
	if c == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	s = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	e = Fn12723(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	return e
d:
	return 0
c:
	Fn12726(m, b)
	a = m.M
	goto d
e:
	Fn12726(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8211(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, f, b, o, g, c, p, h, d, q, e int32
	var r int64
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	r = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	b = Fn12723(m, f)
	a = m.M
	if b == 0 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if o&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), f)
a:
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, b, j, int32(128))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	c = Fn12723(m, g)
	a = m.M
	if c == 0 {
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if p&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), g)
b:
	if c == 0 {
		goto c
	}
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(8)))
	d = Fn12723(m, h)
	a = m.M
	if d == 0 {
		goto d
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if q&3 == 0 {
		goto d
	}
	if h == 0 {
		goto d
	}
	base.MemoryFill(m, d, int32(0), h)
d:
	if d != 0 {
		goto f
	}
	Fn12726(m, c)
	a = m.M
c:
	Fn12726(m, b)
	a = m.M
e:
	return 0
f:
	base.MemoryCopy(m, d, k, int32(128))
	e = Fn12723(m, 24)
	a = m.M
	if e != 0 {
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(e)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(e))) = i&1<<16 | l<<8 | n
		return e
	}
	Fn12726(m, c)
	a = m.M
	Fn12726(m, d)
	a = m.M
	goto c
	goto c
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, o, f, p, q, r, b, g, s, h, t, c, i, u, v, j int32
	var w, x, y, z, A, B, C, k, l, D, d int32
	var E, n int64
	_, _ = t, z
	if l0 == 0 {
		goto b
	}
	if l2 < 0 {
		goto b
	}
	if l1 != 0 {
		goto c
	}
	if l2 == 0 {
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 41
	return 0
c:
	e = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+636)))
	if o != 0 {
		d = e
		goto d
	}
	f = l0 + 520
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	switch p {
	case 0:
		goto i
	default:
	case 2:
		goto j
	case 3:
		goto k
	}
e:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	l = Fn8300(m, l0, l2)
	a = m.M
	if l == 0 {
		d = e
		goto d
	}
	if l2 == 0 {
		goto f
	}
	if l2 == 0 {
		goto f
	}
	base.MemoryCopy(m, l, l1, l2)
f:
	D = Fn8301(m, l0, l2, l3)
	a = m.M
	d = D
d:
	return d
b:
	if l0 != 0 {
		goto h
	}
	return 0
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	if q != 0 {
		goto e
	}
	r = m.G0
	b = r - 48
	m.G0 = b
	g = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+552))))
	if s == g {
		goto l
	}
	h = 0
	t = Fn12321(m, b+32, h)
	a = m.M
	E = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	n = E * 2147483647
	c = Fn12453(m, 16988212)
	a = m.M
	if c == h {
		goto a
	}
	i = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = i
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	u = Fn12668(m, c, b+32, 10)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[22]))
	if v != 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if j == c {
		goto g
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if w == 0 {
		goto m
	}
g:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[22])) = x
a:
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+552))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(l0+544))) = n
	*(*int64)(unsafe.Add(a, uint32(l0+536))) = 0
l:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if B == 0 {
		k = g
		goto n
	}
	C = Fn8254(m, l0, 19567712)
	a = m.M
	k = C
n:
	m.G0 = b + 48
	if k != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 1
	return 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
m:
	if u == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+16))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038379
	y = *(*int32)(unsafe.Add(a, _consts[92]))
	z = Fn12634(m, y, 17058339, b)
	a = m.M
	goto a
}
func Fn8347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, d, j, k, l, n, o, p, e, q, g, h, r, s, t int32
	var f, u, v, c int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j != 0 {
		goto b
	}
	k = Fn8251(m, l0)
	a = m.M
	if k == 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+56)))
	o = m.T0[n].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, b+12, l3, d, l)
	a = m.M
	if uint32(o) < 2 {
		goto d
	}
	p = Fn8251(m, l0)
	a = m.M
	if p != 0 {
		goto b
	}
c:
	c = 0
a:
	m.G0 = b + 16
	return c
d:
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if q == e {
		c = e
		goto a
	}
	g = l0 + 12
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != r {
		f = h
		goto e
	}
	s = Fn8251(m, l0)
	a = m.M
	if s == 0 {
		c = e
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	f = t
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = v
	goto a
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, c, l, f, h, i, n, g, d, o, j, p, e int32
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	c = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	f = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l1, l2, b+12)
	a = m.M
	if f < 1 {
		d = f
		goto b
	}
	h = f
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h == 29 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	g = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, i, l2, b+12)
	a = m.M
	if g < 1 {
		d = g
		goto b
	}
	h = g
	goto d
a:
	m.G0 = b + 16
	return e
b:
	if d == 0 {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	if o&255 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
	e = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l3))) = i
	e = 2
	goto a
c:
	if !(uint32(d+2) < 3) {
		j = 0
		p = Fn8335(m, l0, c, l1, l2, j, j)
		a = m.M
		e = p
		goto a
	}
	e = 4 - d
	goto a
}
func Fn8408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var d, f, g, h, i, a, b, e int32
	d = 4521
	switch l1 + -15 {
	case 0:
		e = 39
		goto c
	default:
	case 3, 26:
		a = 51
		b = d
		goto a
	case 5:
		goto d
	case 8:
		goto e
	case 15:
		goto f
	case 16:
		goto g
	case 17:
		goto h
	}
	if l1 != 28 {
		goto b
	}
	i = *(*int32)(unsafe.Add(c, uint32(l0+16)))
	if i != 0 {
		goto b
	}
	return 59
c:
	return e
a:
	*(*int32)(unsafe.Add(c, uint32(l0))) = b
	e = a
	goto c
b:
	a = -1
	b = 4479
	goto a
h:
	a = 54
	b = d
	goto a
g:
	a = 52
	b = d
	goto a
f:
	a = 53
	b = d
	goto a
e:
	*(*int32)(unsafe.Add(c, uint32(l0+4))) = 2
	a = 44
	b = 4523
	goto a
d:
	f = *(*int32)(unsafe.Add(c, uint32(l4+64)))
	g = *(*int32)(unsafe.Add(c, uint32(l4+24)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+f, l3, 19569112)
	c = m.M
	if h == 0 {
		goto b
	}
	a = 43
	b = 4522
	goto a
}
func Fn8417(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, c, i, j, g, h, k, l, n, d, e, o, p, q, r, f int32
	a = l0
	c = 0
	if a < c {
		f = c
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(a)
	return 1
a:
	return f
b:
	if !(2047 < uint32(a)) {
		i = a&63 | 128
		*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(i)
		j = int32(uint32(a)>>6) | 192
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(j)
		return 2
	}
	if !(65535 < uint32(a)) {
		g = 63
		h = 128
		k = a&g | h
		*(*uint8)(unsafe.Add(b, uint32(l1+2))) = uint8(k)
		l = int32(uint32(a)>>12) | 224
		*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(l)
		n = int32(uint32(a)>>6)&g | h
		*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(n)
		return 3
	}
	if 1114111 < uint32(a) {
		f = c
		goto a
	}
	d = 63
	e = 128
	o = a&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+3))) = uint8(o)
	p = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(l1))) = uint8(p)
	q = int32(uint32(a)>>6)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+2))) = uint8(q)
	r = int32(uint32(a)>>12)&d | e
	*(*uint8)(unsafe.Add(b, uint32(l1+1))) = uint8(r)
	f = 4
	goto a
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, c, d, f, g, h, i, j, k, l, n, o, p int32
	switch l2 - l1 + -2 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
a:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch i + -97 {
	case 0:
		goto e
	default:
		goto a
	case 16:
		goto f
	}
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if f != 97 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if g != 109 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if h != 112 {
		goto a
	}
	return 38
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if e != 116 {
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if b == 103 {
		goto g
	}
	c = 0
h:
	if b == 108 {
		goto i
	}
	d = c
j:
	return d
g:
	c = 62
	goto h
i:
	d = 60
	goto j
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if n != 112 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if o != 111 {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if p != 115 {
		goto a
	}
	return 39
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+1))))
	if j != 117 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if k != 111 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+3))))
	if l != 116 {
		goto a
	}
	return 34
}
func Fn8550(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if k == 3 {
		f = 20513072
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602444
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20513032, 4616, 19579989, 12, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579989, 12, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8551(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[154])))
	if k == 3 {
		f = 20514464
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605204
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514424, 4617, 19579921, 26, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579921, 26, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8552(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if k == 3 {
		f = 20514912
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19606848
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514872, 4618, 19579947, 36, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579947, 36, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8553(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if k == 3 {
		f = 20514560
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605348
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514520, 4619, 19579810, 21, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579810, 21, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8554(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if k == 3 {
		f = 20514416
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605164
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514376, 4620, 19580019, 18, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19580019, 18, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if k == 3 {
		f = 20513280
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602628
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20513240, 4621, 19579708, 11, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579708, 11, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[159])))
	if k == 3 {
		f = 20512832
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19601784
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20512792, 4622, 19579719, e, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579719, 16, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8557(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[160])))
	if k == 3 {
		f = 20514512
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605848
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19605124
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514472, 4623, 19579665, 15, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579665, 15, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8558(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if k == 3 {
		f = 20514608
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605572
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514568, 4624, 19579983, 6, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19579983, 6, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8559(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, e, c, n, o, f, p, g, d, h, i int32
	var q, r, s, t int64
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[162])))
	if k == 3 {
		f = 20513488
		goto b
	}
	l = m.G0
	e = 16
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19604624
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20513448, 4625, 19580067, 15, c+4)
	a = m.M
	m.G0 = c + e
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = o
b:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	g = 0
	d = Fn3050(m, 19580067, 15, 1, g, g)
	a = m.M
	if d == 0 {
		goto d
	}
	Fn8543(m, l0, l1, d, p)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	goto a
}
func Fn8589(m *base.Module) {
	a := m.M
	var g, b, h, i, j, d, e, f, k, l, n, o, p, q, c, r int32
	var s int64
	_ = n
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	switch h {
	default:
	case 2:
		goto a
	case 3:
		goto b
	}
	i = 0
	j = 2
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(j)
	d = 6
	e = 1
	Fn8593(m, b+20, 19581812, d, 19581818, d, 19581824, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn8593(m, b+8, f, k, 19581825, 5, 19581830, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if l != i {
		Fn12726(m, f)
		a = m.M
	}
	n = 0
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[164])) = s
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, _consts[165])) = o
	p = 3
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(p)
b:
	m.G0 = b + 32
	return
a:
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763090
	r = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8701(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, h, c, i, g, v, d, e int32
	var f, w, j, k, l, x, y int32
	var z int64
	n = m.G0
	b = n - 16
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	h = 8
	c = l0 + h
	i = 17051928
	g = b + h
	v = m.G0
	d = v - 16
	m.G0 = d
	if g&1 == 0 {
		goto f
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	j = 19578008
	k = e
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	m.G0 = d + 16
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
b:
	m.G0 = b + 16
	return
i:
	y = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	goto b
c:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (t^25960|(u^120))&65535 == 0 {
		goto i
	}
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if q^1702060386|(r^13366) != 0 {
		goto a
	}
	s = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(s)
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 946238581 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto b
j:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8591(m, d+4, i, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto j
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	z = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	j = 19578024
	k = f
	goto h
}
func Fn8703(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, h, c, i, g, t, d, e, f, u int32
	var j, k, l, v, w int32
	var x, y, z int64
	n = m.G0
	b = n - 16
	m.G0 = b
	switch l2 + -4 {
	case 0:
		goto c
	default:
	case 3:
		goto d
	case 5:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	h = 8
	c = l0 + h
	i = 17052087
	g = b + h
	t = m.G0
	d = t - 16
	m.G0 = d
	if g&1 == 0 {
		goto f
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	j = 19578008
	k = e
h:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	m.G0 = d + 16
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
b:
	m.G0 = b + 16
	return
i:
	w = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(w)
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1+3)))
	if r^1769108595|(s^1936158313) == 0 {
		goto i
	}
	goto a
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	y = int64(*(*uint8)(unsafe.Add(a, uint32(l1+8))))
	if x^8389750308618530659|(y^115) != 0 {
		goto a
	}
	q = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 1819047278 {
		goto a
	}
	p = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto b
j:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8591(m, d+4, i, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	z = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	j = 19578024
	k = f
	goto h
}
func Fn8713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, u, j, v, w, k, f, x, y, z, A, d, l, n, B int32
	var C, D, E, g, o, F, p, b, G, q, e, h, r, i, s int32
	var H, I, J, K, L, N, O, P int64
	t = m.G0
	c = t - 48
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	j = Fn586(m, u, l1, l2)
	a = m.M
	if -1 < j {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	k = w + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, _consts[166]))
	if y == 2 {
		goto d
	}
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = z
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	B = *(*int32)(unsafe.Add(a, _consts[166]))
	if B != 2 {
		goto e
	}
	Fn4273(m, n)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	D = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if D == C {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
d:
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	if x == E {
		goto f
	}
	g = c + 8
	o = 0
	F = m.G0
	p = 48
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(G)
	Fn11411(m, b+36, b+47)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	m.G0 = b + p
g:
	i = c + 8
	L = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	s = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	m.G0 = c + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(j == 1))
	s = 0
	goto h
c:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto g
}
func Fn8730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, g, h, l, e, d, n, o, p, i, q, r, c, s int32
	var t, u, v, w, j, x int64
	f = 0
	k = m.G0
	b = k - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	g = Fn2152(m, l1)
	a = m.M
	if g != 0 {
		goto a
	}
	h = b + 72
	l = m.G0
	e = l - 16
	m.G0 = e
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, _consts[166]))
	if o == 2 {
		goto c
	}
	Fn8564(m, e+15)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, _consts[169]))
	if n == p {
		goto d
	}
	Fn8565(m, h, d)
	a = m.M
e:
	m.G0 = e + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	i = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	q = Fn8801(m, l1, b+24, b+12, 19618064)
	a = m.M
	if q == 0 {
		goto g
	}
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	j = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(j)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 20089916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	i = f
	goto f
d:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8566(m, h)
	a = m.M
	goto e
g:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 112
	return
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, b, g, h, d, k, l, e, f int32
	var i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	i = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(i)>>32)) != 0 {
		goto a
	}
	b = base.I32_wrap_i64(i)
	if 2147483644 < uint32(b) {
		goto a
	}
	if b != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
f:
	f = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = c + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = 1
	goto b
e:
	if 3 < uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		h = 28
		goto c
	}
	if uint32(b) <= 4294967228 {
		goto h
	}
	d = 48
d:
	if d != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = k
j:
	if e != 0 {
		goto k
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	f = 1
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto f
g:
	l = Fn12723(m, b)
	a = m.M
	e = l
	goto j
c:
	d = h
	goto d
l:
	if g != 0 {
		goto m
	}
	d = 48
	goto d
h:
	g = Fn12731(m, 16, b)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = g
	h = 0
	goto c
}
func Fn8748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn501(m, l1)
	a = m.M
	if -1 < j {
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto d
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto e
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
d:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto f
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
g:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
	goto h
c:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto g
}
func Fn8765(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn2167(m, l1, l2)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto e
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto f
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
e:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto g
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
h:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
	goto c
g:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn8771(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn862(m, l2, l1)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
d:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto f
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto g
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto d
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
h:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
	goto c
e:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn8777(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn1913(m, l1)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto e
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto f
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
e:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto g
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
h:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
	goto c
g:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn8786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn571(m, l1)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
d:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto f
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto g
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
f:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto d
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
h:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
	goto c
e:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn8787(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, o, d, e, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = k
				if k != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
		if d == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = n
				if n != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn8812(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, i, j, F, G, w, H, I, J int32
	var c, K, L, N, O, k int32
	_, _ = C, L
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[167]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[171]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[172]))
	D = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = r
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12725(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(l0+36)
	Fn8591(m, b+12, 17041220, b+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < j {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, G, 16907809)
	a = m.M
	c = F
b:
	if c != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if K != 0 {
			Fn12726(m, i)
			a = m.M
		}
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = N + -1
		m.G0 = b + 32
		return c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	k = O - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(E)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		H = Fn3050(m, i, j, 1, w, w)
		a = m.M
		c = H
		goto b
	}
	if j == 0 {
		c = 20275416
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, J, 16907861)
	a = m.M
	c = I
	goto b
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8886(m *base.Module, l0 int32) {
	a := m.M
	var n, b, o, e, f, g, h, c, i, p, d, q, r, j, k, l int32
	var s int32
	n = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, _consts[167]))
	if n < o {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	} else {
		Fn8601(m, b)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
	} else {
		c = g
		i = h
		for {
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			if p != 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(c+4)))
				q = 0
				r = *(*int32)(unsafe.Add(a, _consts[167]))
				if q < r {
					j = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < j {
					} else {
						k = j + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = k
						if k != 0 {
						} else {
							Fn2144(m, d)
							a = m.M
						}
					}
				} else {
					Fn8601(m, d)
					a = m.M
				}
			}
			l = i + -1
			if l != 0 {
				c = c + 16
				i = l
				continue
			}
			break
			break
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
	} else {
		Fn12726(m, g)
		a = m.M
	}
	return
}
func Fn8917(m *base.Module, l0 int32) {
	a := m.M
	var g, C, d, c, o, p, q, r, l, s, D, t, E, n, F, G int32
	var u, h, H, I, J, K, e, v, w, L, N, O, P, i, x, Q int32
	var y, b, R, z, f, j, A, k, B int32
	var S, T, U, V, W, X, Y, Z int64
	g = 0
	C = m.G0
	d = C - 48
	m.G0 = d
	c = Fn2624(m, 20213584, g)
	a = m.M
	if c == g {
		n = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+96))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c+20))) = c + 32
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(c+8))) = 0
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	s = c + -4
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | D&3
	t = o + 3824
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	n = c
b:
	if n == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	B = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = d + 48
	return
c:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	u = G + 88
	h = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = F
	if h == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = *(*int32)(unsafe.Add(a, _consts[166]))
	if I == 2 {
		goto f
	}
	J = 0
	K = m.G0
	e = K - 16
	m.G0 = e
	v = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = J
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + 47
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if L != 2 {
		goto g
	}
	Fn4273(m, w)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	O = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if O == N {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = e + 16
f:
	P = *(*int32)(unsafe.Add(a, _consts[169]))
	if H == P {
		goto h
	}
	i = d + 8
	x = 0
	Q = m.G0
	y = 48
	b = Q - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(x)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11411(m, b+36, b+47)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(i))) = V
	m.G0 = b + y
i:
	k = d + 8
	W = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	B = 1
	goto d
h:
	Fn8570(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = 8
	f = d + z
	j = Fn12722(m, z)
	a = m.M
	if j != 0 {
		goto j
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11406(m, e+4)
	a = m.M
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(j))) = 19765396
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(A)
	goto i
}
func Fn8918(m *base.Module, l0 int32) {
	a := m.M
	var j, u, c, k, v, w, l, f, x, y, z, A, d, n, o, B int32
	var C, D, E, g, p, F, q, b, G, r, e, h, s, i, t int32
	var H, I, J, K, L, N, O, P int64
	j = 0
	u = m.G0
	c = u - 48
	m.G0 = c
	k = Fn2461(m, j)
	a = m.M
	if k != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	l = w + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, _consts[166]))
	if y == 2 {
		goto d
	}
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = z
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	B = *(*int32)(unsafe.Add(a, _consts[166]))
	if B != 2 {
		goto e
	}
	Fn4273(m, o)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = n
	D = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if D == C {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
d:
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	if x == E {
		goto f
	}
	g = c + 8
	p = 0
	F = m.G0
	q = 48
	b = F - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(G)
	Fn11411(m, b+36, b+47)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	m.G0 = b + q
g:
	i = c + 8
	L = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	t = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	t = j
	goto h
c:
	r = 8
	e = c + r
	h = Fn12722(m, r)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	goto g
}
func Fn8937(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, l, e, f, n, b, d, g, o, p, q, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	if k < l {
		goto c
	}
	Fn8601(m, c)
	a = m.M
	return
a:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto e
	}
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o == 0 {
		goto a
	}
	Fn12726(m, d)
	a = m.M
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return
d:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(p < q) {
		Fn8601(m, b)
		a = m.M
		return
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn8981(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, c, j, v, w, k, f, x, y, z, A, d, l, n, B, C int32
	var D, E, g, o, F, p, b, G, q, e, h, r, i, s, t int32
	var H, I, J, K, L, N, O, P int64
	u = m.G0
	c = u - 48
	m.G0 = c
	j = Fn2163(m, l1)
	a = m.M
	if -1 < j {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	k = w + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if f == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	y = *(*int32)(unsafe.Add(a, _consts[166]))
	if y == 2 {
		goto d
	}
	z = 0
	A = m.G0
	d = A - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = z
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	B = *(*int32)(unsafe.Add(a, _consts[166]))
	if B != 2 {
		goto e
	}
	Fn4273(m, n)
	a = m.M
	C = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	D = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if D == C {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
d:
	E = *(*int32)(unsafe.Add(a, _consts[169]))
	if x == E {
		goto f
	}
	g = c + 8
	o = 0
	F = m.G0
	p = 48
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(G)
	Fn11411(m, b+36, b+47)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = K
	m.G0 = b + p
g:
	i = c + 8
	L = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	t = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	m.G0 = c + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(j != s))
	t = s
	goto h
c:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto g
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I, J int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8596(m, l1, b+68, 19577096)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = n
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9010(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var H, i, t, u, I, b, j, v, w, J, x, y, k, l, K, L int32
	var N, O, P, n, Q, R, d, S, c, T, o, z, U, p, V, A int32
	var B, C, e, W, g, D, X, h, Y, q, Z, r, E, aa, s, ab int32
	var F, ac, ad, ae int32
	var f, G int64
	_, _ = S, ac
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	R = m.G0
	d = R - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	G = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if G != 9218868437227405312 {
		goto b
	}
	S = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(T-o) {
		p = o
		goto l
	}
	z = 1
	Fn8631(m, l2, o, c, z, z)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = U
l:
	if c == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	A = 19580168
o:
	base.MemoryCopy(m, V+p, A, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(H-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	I = m.G0
	b = I - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	Fn9023(m, l0, l2, 19580168, 9)
	a = m.M
	return
s:
	Fn9023(m, l0, l2, 19630217, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	Fn9023(m, l0, l2, 19580177, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(Q+n))) = 1819047278
	return
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = P
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn8635(m, b+4, w, J, l, u, u)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 1 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
	m.G0 = b + 16
	goto t
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(Z-r) {
		s = r
		goto A
	}
	E = 1
	Fn8631(m, l2, r, 3, E, E)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = ab + s
	ac = 0
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ae)
	goto c
b:
	B = d + 8
	C = Fn9199(m, l1, B)
	a = m.M
	e = C - B
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(W-g) {
		goto B
	}
	D = 1
	Fn8631(m, l2, g, e, D, D)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = X
C:
	if e == 0 {
		q = h
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, Y+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if G == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	A = 19580177
	goto o
B:
	if C == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn9020(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, c, k, l, n, z, A, B, o, C, D, p, f, E, F, q int32
	var g, G, H, I, J, d, r, s, K, L, N, O, h, t, P, u int32
	var b, Q, v, e, i, w, j, x int32
	var R, S, T, U, V, W, X, Y int64
	y = m.G0
	c = y - 48
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if z != 0 {
		p = k
		goto a
	}
e:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4115(m, l, B, 16920368)
	a = m.M
	f = A
b:
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = 0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = c + 48
	return
f:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	q = F + 88
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	if g == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	H = *(*int32)(unsafe.Add(a, _consts[166]))
	if H == 2 {
		goto i
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = I
	s = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	K = *(*int32)(unsafe.Add(a, _consts[166]))
	if K != 2 {
		goto j
	}
	Fn4273(m, s)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = r
	N = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if N == L {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
i:
	O = *(*int32)(unsafe.Add(a, _consts[169]))
	if G == O {
		goto k
	}
	h = c + 8
	t = 0
	P = m.G0
	u = 48
	b = P - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Q)
	Fn11411(m, b+36, b+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = U
	m.G0 = b + u
l:
	j = c + 8
	V = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	x = 1
	goto g
a:
	f = p
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20190240 {
		goto m
	}
	if o != 20193232 {
		goto n
	}
m:
	C = Fn1837(m, l1)
	a = m.M
	f = C
	goto b
n:
	D = Fn583(m, l1, 20292616)
	a = m.M
	p = D
	goto a
k:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = 8
	e = c + v
	i = Fn12722(m, v)
	a = m.M
	if i != 0 {
		goto o
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, d+4)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	goto l
}
func Fn9046(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var H, i, t, u, I, b, j, v, w, J, x, y, k, l, K, L int32
	var N, O, P, n, Q, R, d, S, c, T, o, z, U, p, V, A int32
	var B, C, e, W, g, D, X, h, Y, q, Z, r, E, aa, s, ab int32
	var F, ac, ad, ae int32
	var f, G int64
	_, _ = S, ac
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	R = m.G0
	d = R - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	G = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if G != 9218868437227405312 {
		goto b
	}
	S = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(T-o) {
		p = o
		goto l
	}
	z = 1
	Fn8631(m, l2, o, c, z, z)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = U
l:
	if c == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	A = 19580168
o:
	base.MemoryCopy(m, V+p, A, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(H-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	I = m.G0
	b = I - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	Fn9052(m, l0, l2, 19580168, 9)
	a = m.M
	return
s:
	Fn9052(m, l0, l2, 19630217, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	Fn9052(m, l0, l2, 19580177, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(Q+n))) = 1819047278
	return
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = P
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn8635(m, b+4, w, J, l, u, u)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 1 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
	m.G0 = b + 16
	goto t
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(Z-r) {
		s = r
		goto A
	}
	E = 1
	Fn8631(m, l2, r, 3, E, E)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = ab + s
	ac = 0
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ae)
	goto c
b:
	B = d + 8
	C = Fn9199(m, l1, B)
	a = m.M
	e = C - B
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(W-g) {
		goto B
	}
	D = 1
	Fn8631(m, l2, g, e, D, D)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = X
C:
	if e == 0 {
		q = h
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, Y+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if G == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	A = 19580177
	goto o
B:
	if C == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn9073(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var H, i, t, u, I, b, j, v, w, J, x, y, k, l, K, L int32
	var N, O, P, n, Q, R, d, S, c, T, o, z, U, p, V, A int32
	var B, C, e, W, g, D, X, h, Y, q, Z, r, E, aa, s, ab int32
	var F, ac, ad, ae int32
	var f, G int64
	_, _ = S, ac
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	R = m.G0
	d = R - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	G = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if G != 9218868437227405312 {
		goto b
	}
	S = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(T-o) {
		p = o
		goto l
	}
	z = 1
	Fn8631(m, l2, o, c, z, z)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = U
l:
	if c == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	A = 19580168
o:
	base.MemoryCopy(m, V+p, A, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(H-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	I = m.G0
	b = I - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	Fn9094(m, l0, l2, 19580168, 9)
	a = m.M
	return
s:
	Fn9094(m, l0, l2, 19630217, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	Fn9094(m, l0, l2, 19580177, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(Q+n))) = 1819047278
	return
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = P
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn8635(m, b+4, w, J, l, u, u)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 1 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
	m.G0 = b + 16
	goto t
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(Z-r) {
		s = r
		goto A
	}
	E = 1
	Fn8631(m, l2, r, 3, E, E)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = ab + s
	ac = 0
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ae)
	goto c
b:
	B = d + 8
	C = Fn9199(m, l1, B)
	a = m.M
	e = C - B
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(W-g) {
		goto B
	}
	D = 1
	Fn8631(m, l2, g, e, D, D)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = X
C:
	if e == 0 {
		q = h
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, Y+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if G == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	A = 19580177
	goto o
B:
	if C == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, u, b, v, e, j, k, w, c, f, l, n, x, o int32
	var p, g, h, y, z, A, B, C, i, D, E, F, q, G, H, I int32
	var J, K, L, N, d int32
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9597(m, l0, l1, r, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != -1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(v-e) {
		i = e
		goto b
	}
	j = 2
	k = 1
	w = m.G0
	c = w - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto d
	}
	l = 0
	Fn8633(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d+15)
	Fn8594(m, 16780778, d, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = 8250
	*(*uint16)(unsafe.Add(a, uint32(D+i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 0 {
		goto e
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn8997(m, l0, G, H, b, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != q {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(L)
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = C
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn8635(m, c+4, n, x, h, k, k)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	m.G0 = c + 16
	goto f
}
func Fn9101(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32) {
	a := m.M
	var H, i, t, u, I, b, j, v, w, J, x, y, k, l, K, L int32
	var N, O, P, n, Q, R, d, S, c, T, o, z, U, p, V, A int32
	var B, C, e, W, g, D, X, h, Y, q, Z, r, E, aa, s, ab int32
	var F, ac, ad, ae int32
	var f, G int64
	_, _ = S, ac
	if base.F64_ne(l1, l1) != 0 {
		goto g
	}
	if base.F64_eq(base.F64_abs(l1), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
a:
	R = m.G0
	d = R - 32
	m.G0 = d
	f = base.I64_reinterpret_f64(l1)
	G = f & 9218868437227405312
	if f&4503599627370495 != 0 {
		goto i
	}
	if G != 9218868437227405312 {
		goto b
	}
	S = base.B2i32(-1 < f)
	if -1 < f {
		goto j
	}
	c = 9
k:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(c) <= uint32(T-o) {
		p = o
		goto l
	}
	z = 1
	Fn8631(m, l2, o, c, z, z)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = U
l:
	if c == 0 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if -1 < f {
		goto n
	}
	A = 19580168
o:
	base.MemoryCopy(m, V+p, A, c)
m:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = p + c
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	m.G0 = d + 32
	return
d:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 3 < uint32(H-i) {
		n = i
		goto e
	}
	t = 4
	u = 1
	I = m.G0
	b = I - 16
	m.G0 = b
	j = t + i
	if uint32(t) <= uint32(j) {
		goto p
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	if -1 < base.I64_reinterpret_f64(l1) {
		goto r
	}
	Fn9121(m, l0, l2, 19580168, 9)
	a = m.M
	return
s:
	Fn9121(m, l0, l2, 19630217, 3)
	a = m.M
	return
h:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto q
	}
g:
	switch l3 & 255 {
	default:
		goto d
	case 1:
		goto a
	case 2:
		goto s
	}
r:
	Fn9121(m, l0, l2, 19580177, 8)
	a = m.M
	return
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = n + 4
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(Q+n))) = 1819047278
	return
t:
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = P
	goto e
p:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = 8
	y = w << 1
	if uint32(j) < uint32(y) {
		goto u
	}
	k = j
v:
	if uint32(k) < uint32(x) {
		goto w
	}
	l = k
x:
	Fn8635(m, b+4, w, J, l, u, u)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K != 1 {
		goto y
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, L, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = y
	goto v
w:
	l = x
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O
	m.G0 = b + 16
	goto t
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 2 < uint32(Z-r) {
		s = r
		goto A
	}
	E = 1
	Fn8631(m, l2, r, 3, E, E)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = aa
A:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s + 3
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = ab + s
	ac = 0
	ad = int32(*(*uint16)(unsafe.Add(a, _consts[174])))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[175])))
	*(*uint8)(unsafe.Add(a, uint32(F)+2)) = uint8(ae)
	goto c
b:
	B = d + 8
	C = Fn9199(m, l1, B)
	a = m.M
	e = C - B
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if uint32(e) <= uint32(W-g) {
		goto B
	}
	D = 1
	Fn8631(m, l2, g, e, D, D)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	h = X
C:
	if e == 0 {
		q = h
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	base.MemoryCopy(m, Y+h, d+8, e)
	q = h
f:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q + e
	goto c
i:
	if G == 9218868437227405312 {
		goto z
	}
	goto b
j:
	c = 8
	goto k
n:
	A = 19580177
	goto o
B:
	if C == d+8 {
		q = g
		goto f
	}
	h = g
	goto C
}
func Fn9110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, s, t, u, b, v, e, j, k, w, c, f, l, n, x, o int32
	var p, g, h, y, z, A, B, C, i, D, E, F, q, G, H, I int32
	var J, K, L, N, d int32
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn9150(m, l0, l1, r, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t != -1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if u == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(v-e) {
		i = e
		goto b
	}
	j = 2
	k = 1
	w = m.G0
	c = w - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto d
	}
	l = 0
	Fn8633(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	N = m.G0
	d = N - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(d+15)
	Fn8594(m, 16780778, d, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = 8250
	*(*uint16)(unsafe.Add(a, uint32(D+i))) = uint16(E)
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F != 0 {
		goto e
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = q
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn8998(m, l0, G, H, b, I)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = J + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	if K != q {
		goto a
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(L)
	goto a
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = C
	goto b
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn8635(m, c+4, n, x, h, k, k)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y != 1 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	m.G0 = c + 16
	goto f
}
func Fn9145(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I, J int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8596(m, l1, b+68, 19577076)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = n
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9196(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, F, k, f, o, p, q, r, l, s, G, t, H, u int32
	var n, I, J, v, g, K, L, N, O, d, w, x, P, Q, R, S int32
	var h, y, T, z, b, U, A, e, i, B, j, C int32
	var V, W, X, Y, Z, aa, ab, ac int64
	D = m.G0
	c = D - 48
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if F&32 != 0 {
		goto c
	}
b:
	Fn4147(m, 16960634, 4552)
	a = m.M
	n = 0
d:
	if n == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	C = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = c + 48
	return
e:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	v = J + 88
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = I
	if g == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if L == 2 {
		goto h
	}
	N = 0
	O = m.G0
	d = O - 16
	m.G0 = d
	w = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = N
	x = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	P = *(*int32)(unsafe.Add(a, _consts[166]))
	if P != 2 {
		goto i
	}
	Fn4273(m, x)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = w
	R = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if R == Q {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
h:
	S = *(*int32)(unsafe.Add(a, _consts[169]))
	if K == S {
		goto j
	}
	h = c + 8
	y = 0
	T = m.G0
	z = 48
	b = T - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(y)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(U)
	Fn11411(m, b+36, b+47)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = Y
	m.G0 = b + z
k:
	j = c + 8
	Z = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	C = 1
	goto f
c:
	k = 0
	f = Fn1844(m, l1, k)
	a = m.M
	if f == k {
		u = k
		goto l
	}
	o = *(*int32)(unsafe.Add(a, _consts[16]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	l = f + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = l
	s = f + -4
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | G&3
	t = o + 3824
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = l
	u = f
l:
	n = u
	goto d
j:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = 8
	e = c + A
	i = Fn12722(m, A)
	a = m.M
	if i != 0 {
		goto m
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11406(m, d+4)
	a = m.M
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(B)
	goto k
}
func Fn9241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn8678(m, b+8, l3, l4, l5, l6)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19774971, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19630533, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9470(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, h, b, i, s, d, e, f, t, j, k, l, u, c, g, n int32
	var v, w, x, o, p int32
	var q, y int64
	r = m.G0
	h = 16
	b = r - h
	m.G0 = b
	q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4658))<<(uint(q)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4631))<<(uint(q)%64) | base.I64_extend_i32_u(l1)
	i = 16780677
	s = m.G0
	d = s - h
	m.G0 = d
	if b&1 == 0 {
		goto b
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(b) >> 1)
	j = 19578008
	k = e
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = d + 16
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto f
	}
	m.T0[n].(func(*base.Module, int32))(m, g)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		Fn12726(m, g)
		a = m.M
	}
a:
	m.G0 = b + 16
	return
g:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8591(m, d+4, i, b)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	j = 19578024
	k = f
	goto d
e:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(w < x) {
		Fn8601(m, c)
		a = m.M
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9506(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, h, b, i, s, d, e, f, t, j, k, l, u, c, g, n int32
	var v, w, x, o, p int32
	var q, y int64
	r = m.G0
	h = 16
	b = r - h
	m.G0 = b
	q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4658))<<(uint(q)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4631))<<(uint(q)%64) | base.I64_extend_i32_u(l1)
	i = 16780677
	s = m.G0
	d = s - h
	m.G0 = d
	if b&1 == 0 {
		goto b
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(b) >> 1)
	j = 19578008
	k = e
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = d + 16
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto f
	}
	m.T0[n].(func(*base.Module, int32))(m, g)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		Fn12726(m, g)
		a = m.M
	}
a:
	m.G0 = b + 16
	return
g:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8591(m, d+4, i, b)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	j = 19578024
	k = f
	goto d
e:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(w < x) {
		Fn8601(m, c)
		a = m.M
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, h, b, i, s, d, e, f, t, j, k, l, u, c, g, n int32
	var v, w, x, o, p int32
	var q, y int64
	r = m.G0
	h = 16
	b = r - h
	m.G0 = b
	q = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4658))<<(uint(q)%64) | base.I64_extend_i32_u(l2)
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4630))<<(uint(q)%64) | base.I64_extend_i32_u(l1)
	i = 16780677
	s = m.G0
	d = s - h
	m.G0 = d
	if b&1 == 0 {
		goto b
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(b) >> 1)
	j = 19578008
	k = e
d:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	m.G0 = d + 16
	u = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if u == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if g == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		goto f
	}
	m.T0[n].(func(*base.Module, int32))(m, g)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 0 {
		Fn12726(m, g)
		a = m.M
	}
a:
	m.G0 = b + 16
	return
g:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8591(m, d+4, i, b)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	j = 19578024
	k = f
	goto d
e:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(w < x) {
		Fn8601(m, c)
		a = m.M
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9512(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, h, t, u, v, w, i, c, j, g, x int32
	var d, e, f, y, k, l, n, z, A int32
	var B int64
	o = m.G0
	b = o - 16
	m.G0 = b
	switch l2 + -5 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 8
	c = l0 + i
	j = 16963339
	g = b + i
	x = m.G0
	d = x - 16
	m.G0 = d
	if g&1 == 0 {
		goto e
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19578008
	l = e
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	m.G0 = d + 16
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
a:
	m.G0 = b + 16
	return
h:
	A = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l1 + 4
	t = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if s^1651666790|(t^25705) != 0 {
		goto i
	}
	u = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(u)
	goto a
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if p^1869376609|(q^119) != 0 {
		goto b
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	goto a
i:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if v^1869506409|(w^25970) == 0 {
		goto h
	}
	goto b
j:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8591(m, d+4, j, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = y
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	k = 19578024
	l = f
	goto g
}
func Fn9661(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, h, q, r, s, t, u, v, i, c, j, g, w, d int32
	var e, f, x, k, l, n, y, z int32
	var A int64
	o = m.G0
	b = o - 16
	m.G0 = b
	switch l2 + -4 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 8
	c = l0 + i
	j = 16780001
	g = b + i
	w = m.G0
	d = w - 16
	m.G0 = d
	if g&1 == 0 {
		goto e
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19578088
	l = e
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	m.G0 = d + 16
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
a:
	m.G0 = b + 16
	return
h:
	z = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(z)
	goto a
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if u^1769108595|(v^26478) == 0 {
		goto h
	}
	goto b
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 1852797802 {
		goto b
	}
	t = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(t)
	goto a
d:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l1 + 4
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if p^1752463728|(q^28271) != 0 {
		goto i
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
	goto a
j:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8591(m, d+4, j, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	A = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	k = 19578104
	l = f
	goto g
}
func Fn9683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, A, B, g, e, C, c, h, r, s, D, t, u, i, j int32
	var E, F, G, H, I, k, J, K, L, N, O, l, f, P, d, n int32
	var v, w, Q, x, y, o, p, R, S, T, U, V, q, W, X int32
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 1 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if A == 1 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if B != g {
		k = g
		goto b
	}
	e = 1
	C = m.G0
	c = C - 16
	m.G0 = c
	h = e + g
	if uint32(e) <= uint32(h) {
		goto f
	}
	r = 0
	Fn8633(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8594(m, 19779544, 81, 19580732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(L)
	Fn9023(m, l0, b, l2, l3)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != -1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if O != l {
		q = l
		goto d
	}
	f = 1
	P = m.G0
	d = P - 16
	m.G0 = d
	n = f + l
	if uint32(f) <= uint32(n) {
		goto g
	}
	v = 0
	Fn8633(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k + 1
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = 44
	*(*uint8)(unsafe.Add(a, uint32(J+k))) = uint8(K)
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = I
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = 8
	u = s << 1
	if uint32(h) < uint32(u) {
		goto i
	}
	i = h
j:
	if uint32(i) < uint32(t) {
		goto k
	}
	j = i
l:
	Fn8635(m, c+4, s, D, j, e, e)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = u
	goto j
k:
	j = t
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	m.G0 = c + 16
	goto h
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q + 1
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 58
	*(*uint8)(unsafe.Add(a, uint32(W+q))) = uint8(X)
	Fn9023(m, l0, b, l4, l5)
	a = m.M
	goto c
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = V
	goto d
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = 8
	y = w << 1
	if uint32(n) < uint32(y) {
		goto o
	}
	o = n
p:
	if uint32(o) < uint32(x) {
		goto q
	}
	p = o
r:
	Fn8635(m, d+4, w, Q, p, f, f)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if R != 1 {
		goto s
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, S, T)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = y
	goto p
q:
	p = x
	goto r
s:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	m.G0 = d + 16
	goto n
}
func Fn9710(m *base.Module, l0 int32) {
	a := m.M
	var i, r, b, d, s, e, j, t, k, u, l, n, v, o, f, w int32
	var x, y, g, h, z, A, c, B, C, p int32
	var D, E, F, G, H, I, J, K, q int64
	_ = u
	i = 0
	r = m.G0
	b = r - 80
	m.G0 = b
	d = b + 8
	s = m.G0
	e = s - 48
	m.G0 = e
	j = *(*int32)(unsafe.Add(a, _consts[176]))
	if j == i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	h = i
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.G0 = e + 48
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 1 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	q = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(q)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(q)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[176]))
	if t != 0 {
		goto b
	}
	k = Fn882(m, 16987679, 1)
	a = m.M
	if k == 0 {
		goto b
	}
	u = 0
	l = *(*int32)(unsafe.Add(a, _consts[176]))
	if l != 0 {
		goto e
	}
	n = k
f:
	*(*int32)(unsafe.Add(a, _consts[176])) = n
b:
	v = 0
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	if o == v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	h = 0
	goto a
e:
	n = l
	goto f
g:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto i
	}
	Fn8564(m, e+47)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == y {
		goto j
	}
	Fn8565(m, e+8, f)
	a = m.M
k:
	g = e + 8
	D = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
	h = 1
	goto a
j:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, e+8)
	a = m.M
	goto k
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19605572
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19619716
	p = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	Fn8607(m, l0, C, 4762, 4608, 4609, 17062746, p, b+8, 19579983, 6, 19579680, 28, 12)
	a = m.M
	m.G0 = b + 80
	return
}
func Fn9714(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, b, e, y, z, A, B, d, f, l, C, n, o, p, q, r int32
	var s, D, g, h, t, u, v, E, i, j, F, G, w, H, I, J int32
	var c, K, L, N, O, k int32
	_, _ = C, L
	x = m.G0
	b = x - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[167]))
	if e <= -1 {
		goto d
	}
	y = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = e + 1
	z = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if z == y {
		goto e
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(l)
	if f != 1 {
		goto a
	}
	C = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[171]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[172]))
	D = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = r
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if D == 0 {
		goto a
	}
	Fn12725(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4664))<<32 | base.I64_extend_i32_u(l0+8)
	Fn8591(m, b+12, 17041269, b+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < j {
		goto k
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, G, 16907809)
	a = m.M
	c = F
b:
	if c != 0 {
		K = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if K != 0 {
			Fn12726(m, i)
			a = m.M
		}
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = N + -1
		m.G0 = b + 32
		return c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G0
	k = O - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = A
	goto g
i:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(E)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		H = Fn3050(m, i, j, 1, w, w)
		a = m.M
		c = H
		goto b
	}
	if j == 0 {
		c = 20275416
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, J, 16907861)
	a = m.M
	c = I
	goto b
l:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9811(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, i, c, e, f, g, j int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	f = 60
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19616488
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 84
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19616892
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19615936
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 72
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + f
	g = 7
	j = Fn9323(m, l1, 19616992, 20, 19616936, g, a+4, g)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19615676
	d = 19615660
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	f = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 81
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn9323(m, l1, 19615748, 25, 19615692, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn9830(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, e, a, c, d, f, h int32
	g = m.G0
	e = 64
	a = g - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 36
	d = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19611056
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 49
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19614336, 14, 19614280, f, a+4, f)
	b = m.M
	m.G0 = a + e
	return h
}
func Fn9831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 64
	a = i - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	f = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	g = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 7
	j = Fn9323(m, l1, 19612541, 13, 19612396, h, a+4, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 64
	a = i - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	f = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	g = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 7
	j = Fn9323(m, l1, 19612452, 19, 19612396, h, a+4, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 64
	a = i - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	f = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	g = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 7
	j = Fn9323(m, l1, 19612481, 20, 19612396, h, a+4, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9834(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, d, a, c, e, f, g, h, i, k int32
	j = m.G0
	d = 64
	a = j - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 37
	f = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	g = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 36
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + h
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	i = 7
	k = Fn9323(m, l1, 19612584, h, 19612396, i, a+4, i)
	b = m.M
	m.G0 = a + d
	return k
}
func Fn9844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615504
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19615488
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615596, 13, 19615540, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615504
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19615612
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615596, 13, 19615540, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615504
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19615628
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615596, 13, 19615540, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9847(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615504
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19615644
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 45
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615596, 13, 19615540, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577844
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 29
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610804
	f = 20
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19616076
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 30
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19611952
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 7
	i = Fn9323(m, l1, 19616160, f, 19616104, g, a+4, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19615216
	e = 19615024
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 140
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19615040
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 136
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615008
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19614992
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19614976
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 112
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615200, 13, 19615144, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9990(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19615056
	e = 19615024
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 140
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19615040
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 136
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19615008
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19614992
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19614976
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 112
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 7
	h = Fn9323(m, l1, 19615200, 13, 19615144, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn10071(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, a, d, e, c, j, k, g, l, h, n, f int32
	i = m.G0
	a = i - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(b, uint32(l1)))
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	j = *(*int32)(unsafe.Add(b, uint32(c)))
	switch j {
	default:
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(c+4)
		k = Fn8682(m, e, d, 17051441, a+8)
		b = m.M
		f = k
	case 1:
		g = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + g
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4891))<<32 | base.I64_extend_i32_u(a+g)
		l = Fn8682(m, e, d, 16780778, a+8)
		b = m.M
		f = l
	case 2:
		h = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + h
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(int32(4891))<<32 | base.I64_extend_i32_u(a+h)
		n = Fn8682(m, e, d, 16777403, a+8)
		b = m.M
		f = n
	}
	m.G0 = a + 16
	return f
}
func Fn10262(m *base.Module, l0 int32) {
	a := m.M
	var i, g, z, j, b, d, A, k, l, n, c, B, C, D, e, E int32
	var F, o, p, q, G, H, f, I, J, r, s, h, t, u, v, K int32
	var L, N, w, x, y int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 34359738368
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 34359738376
	z = base.I32_div_u_s(i-g, int32(72))
	if i == g {
		goto e
	}
	j = z
	b = g
f:
	Fn9357(m, b+16)
	a = m.M
	d = b + 56
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto g
	}
	n = l
	c = k
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	q = n + -1
	if q != 0 {
		n = q
		c = c + 16
		goto h
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		goto d
	}
	Fn12725(m, k)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[167]))
	if I < J {
		goto l
	}
	Fn8601(m, f)
	a = m.M
c:
	y = j + -1
	if y != 0 {
		j = y
		b = b + 72
		goto f
	}
e:
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[167]))
	if E < F {
		goto m
	}
	Fn8601(m, e)
	a = m.M
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn12725(m, D)
	a = m.M
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 0 {
		goto n
	}
	t = 3
o:
	switch t {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	if v != 1 {
		goto a
	}
	Fn9646(m, b+4)
	a = m.M
a:
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	if x != 1 {
		goto a
	}
	Fn9647(m, b+4)
	a = m.M
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L < 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, N)
	a = m.M
	goto a
p:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12725(m, K)
	a = m.M
	goto a
n:
	t = h ^ -2147483648
	goto o
}
func Fn10375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, j, u, v, k, f, w, x, y, z, d, l, n, A, B int32
	var C, D, g, o, E, p, b, F, q, e, h, r, i, s int32
	var G, H, I, J, K, L, N, O int64
	t = m.G0
	c = t - 48
	m.G0 = c
	j = Fn2185(m, l1)
	a = m.M
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = c + 48
	return
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[166]))
	if x == 2 {
		goto e
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = y
	n = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[166]))
	if A != 2 {
		goto f
	}
	Fn4273(m, n)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = l
	C = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
e:
	D = *(*int32)(unsafe.Add(a, _consts[169]))
	if w == D {
		goto g
	}
	g = c + 8
	o = 0
	E = m.G0
	p = 48
	b = E - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + p
h:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	s = 1
	goto c
g:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	q = 8
	e = c + q
	h = Fn12722(m, q)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11406(m, d+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto h
}
func Fn10446(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, b, c, d, e, l, n, o, f, g, h, i, p, q, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto b
	}
	if k&1 != 0 {
		j = 255
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == c {
		goto c
	}
	return base.B2i32(uint32(c) < uint32(b)) - base.B2i32(uint32(b) < uint32(c))
a:
	return j
b:
	o = 1
	if k&o == 0 {
		j = o
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == g {
		goto d
	}
	return base.B2i32(uint32(g) < uint32(f)) - base.B2i32(uint32(f) < uint32(g))
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != e {
		return base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != i {
		return base.B2i32(uint32(i) < uint32(h)) - base.B2i32(uint32(h) < uint32(i))
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(uint32(q) < uint32(p)) - base.B2i32(uint32(p) < uint32(q))
}
func Fn10459(m *base.Module, l0 int32) {
	a := m.M
	var k, e, j, P, Q, o, p, R, S, q, r, s, t, d, u, T int32
	var b, v, l, w, x, y, U, V, W, z, A, B, X, Y, C, Z int32
	var c, aa, ab, D, E, f, ac, ad, F, G, g, ae, af, H, I, h int32
	var ag, ah, J, K, i, ai, aj, L, N, ak, n, O, al int32
	k = l0 + 220
	e = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	if e == 0 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(k)))
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[167]))
	if P < Q {
		goto l
	}
	Fn8601(m, e)
	a = m.M
h:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[167]))
	if R < S {
		goto i
	}
	Fn8601(m, j)
	a = m.M
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 2 {
		goto c
	}
	c = l0 + 16
	aa = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if aa == 0 {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+156))
	Fn12725(m, ab)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(c)+164))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = E + -1
	if E != 1 {
		goto n
	}
	Fn9750(m, l0+180)
	a = m.M
n:
	f = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if f == 0 {
		goto d
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[167]))
	if ac < ad {
		goto o
	}
	Fn8601(m, f)
	a = m.M
d:
	g = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if g == 0 {
		goto e
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[167]))
	if ae < af {
		goto p
	}
	Fn8601(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if h == 0 {
		goto f
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[167]))
	if ag < ah {
		goto q
	}
	Fn8601(m, h)
	a = m.M
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if i == 0 {
		goto g
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[167]))
	if ai < aj {
		goto r
	}
	Fn8601(m, i)
	a = m.M
g:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		goto c
	}
	O = n << 3
	if O+n == -17 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Fn12725(m, al-O+-8)
	a = m.M
c:
	return
k:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
	if t != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(k)))
	u = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u == 0 {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = T + 4
	v = u
t:
	l = *(*int32)(unsafe.Add(a, uint32(b+-4)))
	if l < 0 {
		goto u
	}
	w = 3
v:
	switch w {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto w
	case 5:
		goto x
	case 6:
		goto y
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	if y != 1 {
		goto a
	}
	Fn9646(m, b)
	a = m.M
a:
	B = v + -1
	if B != 0 {
		b = b + 16
		v = B
		goto t
	}
s:
	X = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if X == 0 {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12725(m, Y)
	a = m.M
z:
	if d == -1 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C + -1
	if C != 1 {
		goto j
	}
	Fn12725(m, d)
	a = m.M
j:
	goto b
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
l:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto i
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
	goto h
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
	if A != 1 {
		goto a
	}
	Fn9647(m, b)
	a = m.M
	goto a
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V < 1 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn12725(m, W)
	a = m.M
	goto a
w:
	if l == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12725(m, U)
	a = m.M
	goto a
u:
	w = l ^ -2147483648
	goto v
o:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
	goto d
p:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
q:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
	goto f
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
	goto g
}
func Fn10482(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20539516
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	Fn8596(m, 20539512, b+68, 19577116)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = n
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c int32
	var d, e, f, g, o, p, q, r int64
	h = m.G0
	b = h - 80
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if i != 2 {
	} else {
		j = 1
		*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(j)
	}
	Fn10563(m, b+40, l1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		c = -1
	} else {
		d = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		e = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = g
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = f
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = e
		q = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
		r = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = r
		l = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
		c = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
}
func Fn10542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, e, y, z, i, b, q, r, A, B, f, C, g, h, j int32
	var s, d, t, D, k, l, n, o, u, p, v, w int32
	var E, F int64
	var G float64
	_ = y
	x = m.G0
	c = x - 96
	m.G0 = c
	e = Fn12723(m, 10)
	a = m.M
	if e == 0 {
		goto e
	}
	y = 0
	z = int32(*(*uint16)(unsafe.Add(a, _consts[177])))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(z)
	E = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto f
	}
	b = c + 80
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < 0 {
		goto g
	}
	r = 3
h:
	switch r {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	w = c + 8
	Fn10560(m, w, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 45097156611
	base.MemoryCopy(m, i, w, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	if v < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if 0 <= u {
		goto p
	}
	goto b
m:
	s = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != s {
		goto s
	}
	l = t
	n = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	G = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = G
	goto a
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto t
	}
	j = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(A)
	goto a
g:
	r = q ^ -2147483648
	goto h
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto r
	}
	if g == 0 {
		j = h
		goto d
	}
	base.MemoryCopy(m, h, C, g)
	j = h
	goto d
s:
	if d == 0 {
		l = 1
		n = 0
		goto c
	}
	k = Fn12722(m, d)
	a = m.M
	if k == 0 {
		goto q
	}
	if d == 0 {
		goto u
	}
	base.MemoryCopy(m, k, t, d)
u:
	l = k
	n = d
	goto c
}
func Fn10543(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, e, y, z, i, b, q, r, A, B, f, C, g, h, j int32
	var s, d, t, D, k, l, n, o, u, p, v, w int32
	var E, F int64
	var G float64
	_ = y
	x = m.G0
	c = x - 96
	m.G0 = c
	e = Fn12723(m, 10)
	a = m.M
	if e == 0 {
		goto e
	}
	y = 0
	z = int32(*(*uint16)(unsafe.Add(a, _consts[179])))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(z)
	E = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	i = Fn12723(m, 72)
	a = m.M
	if i == 0 {
		goto f
	}
	b = c + 80
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q < 0 {
		goto g
	}
	r = 3
h:
	switch r {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	w = c + 8
	Fn10560(m, w, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 45097156611
	base.MemoryCopy(m, i, w, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8633(m, 4, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
	if v < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	goto a
n:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if 0 <= u {
		goto p
	}
	goto b
m:
	s = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D != s {
		goto s
	}
	l = t
	n = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	G = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = G
	goto a
k:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 0 {
		goto t
	}
	j = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(A)
	goto a
g:
	r = q ^ -2147483648
	goto h
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f << 2
	h = Fn12722(m, g)
	a = m.M
	if h == 0 {
		goto r
	}
	if g == 0 {
		j = h
		goto d
	}
	base.MemoryCopy(m, h, C, g)
	j = h
	goto d
s:
	if d == 0 {
		l = 1
		n = 0
		goto c
	}
	k = Fn12722(m, d)
	a = m.M
	if k == 0 {
		goto q
	}
	if d == 0 {
		goto u
	}
	base.MemoryCopy(m, k, t, d)
u:
	l = k
	n = d
	goto c
}
func Fn10544(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, x, y, h, b, p, q, z, A, e, B, f, g, i, r int32
	var d, s, C, j, k, l, n, t, o, u, v, D int32
	var E, F, G, H, I, J int64
	var K float64
	_ = D
	w = m.G0
	c = w - 96
	m.G0 = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((x+-1)&255) {
		goto e
	}
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(y)
e:
	h = Fn12723(m, 72)
	a = m.M
	if h != 0 {
		goto f
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	b = c + 80
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p < 0 {
		goto g
	}
	q = 3
h:
	switch q {
	default:
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	case 7:
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	v = c + 8
	Fn10560(m, v, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	D = 0
	F = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = I
	J = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	base.MemoryCopy(m, h, v, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	Fn8633(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if u < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
n:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if 0 <= t {
		goto p
	}
	goto b
m:
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != r {
		goto s
	}
	k = s
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	K = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = K
	goto a
k:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto t
	}
	i = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(z)
	goto a
g:
	q = p ^ -2147483648
	goto h
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn12722(m, f)
	a = m.M
	if g == 0 {
		goto r
	}
	if f == 0 {
		i = g
		goto d
	}
	base.MemoryCopy(m, g, B, f)
	i = g
	goto d
s:
	if d == 0 {
		k = 1
		l = 0
		goto c
	}
	j = Fn12722(m, d)
	a = m.M
	if j == 0 {
		goto q
	}
	if d == 0 {
		goto u
	}
	base.MemoryCopy(m, j, s, d)
u:
	k = j
	l = d
	goto c
}
func Fn10668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, d, h, i, c, e int32
	var j, k, l, n, o int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn10725(m, b+8, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == -1 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 48
	return
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch i {
	default:
	case 1:
		goto e
	case 2:
		goto a
	}
b:
	if h&1 != 0 {
		goto f
	}
	c = 20150632
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(d)
	goto b
e:
	if d&255 != 0 {
		goto b
	}
	goto a
f:
	c = 20150616
	goto g
}
func Fn10674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i, j int64
	_ = e
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12723(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	e = 0
	f = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i, j int64
	_ = e
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12723(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	e = 0
	f = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	_ = f
	c = Fn12723(m, 10)
	a = m.M
	if c == 0 {
		goto b
	}
	f = 0
	g = int32(*(*uint16)(unsafe.Add(a, _consts[177])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
	h = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = Fn12723(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
d:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10700(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	_ = f
	c = Fn12723(m, 10)
	a = m.M
	if c == 0 {
		goto b
	}
	f = 0
	g = int32(*(*uint16)(unsafe.Add(a, _consts[179])))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
	h = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = Fn12723(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
d:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8571(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, c, d, f int32
	var g, h, i, j, k int64
	_ = f
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(e)
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12723(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	f = 0
	g = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[200]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	return
c:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i, j int64
	_ = e
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12723(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	e = 0
	f = *(*int64)(unsafe.Add(a, _consts[201]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, _consts[202]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, _consts[203]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, _consts[204]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, _consts[205]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, d, h, i, c, e int32
	var j, k, l, n, o int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn10905(m, b+8, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == -1 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
d:
	m.G0 = b + 48
	return
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch i {
	default:
	case 1:
		goto e
	case 2:
		goto a
	}
b:
	if h&1 != 0 {
		goto f
	}
	c = 20150632
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(d)
	goto b
e:
	if d&255 != 0 {
		goto b
	}
	goto a
f:
	c = 20150616
	goto g
}
func Fn10908(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, k, g, h, d, e, l, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == -2 {
		goto a
	}
	if f != -1 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto f
	}
	if 1073741823 < c {
		goto b
	}
	g = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto d
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto g
	}
	if 1073741823 < e {
		goto a
	}
	i = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto c
	}
a:
	return
e:
	Fn9637(m, l0)
	a = m.M
	goto a
d:
	Fn2144(m, b)
	a = m.M
	goto b
f:
	if 1073741823 < c {
		goto b
	}
	h = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	goto d
c:
	Fn2144(m, d)
	a = m.M
	return
g:
	if 1073741823 < e {
		goto a
	}
	j = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn10918(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, A, f, l, n, o, p, B, q, k, C, D, r, g, E int32
	var F, G, H, d, s, t, I, J, K, L, h, u, N, v, b, O int32
	var w, e, i, x, j, y int32
	var P, Q, R, S, T, U, V, W int64
	z = m.G0
	c = z - 48
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if A&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+440)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		q = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	k = f
d:
	if k == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	y = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = c + 48
	return
e:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	r = D + 88
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = C
	if g == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[166]))
	if F == 2 {
		goto h
	}
	G = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = G
	t = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	I = *(*int32)(unsafe.Add(a, _consts[166]))
	if I != 2 {
		goto i
	}
	Fn4273(m, t)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = s
	K = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if K == J {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
h:
	L = *(*int32)(unsafe.Add(a, _consts[169]))
	if E == L {
		goto j
	}
	h = c + 8
	u = 0
	N = m.G0
	v = 48
	b = N - v
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(u)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(O)
	Fn11411(m, b+36, b+47)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = S
	m.G0 = b + v
k:
	j = c + 8
	T = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	y = 1
	goto f
a:
	k = q
	goto d
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	o = Fn12692(m, n, 46)
	a = m.M
	if o != 0 {
		goto l
	}
	p = n
m:
	B = Fn3052(m, p)
	a = m.M
	q = B
	goto a
l:
	p = o + 1
	goto m
j:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 8
	e = c + w
	i = Fn12722(m, w)
	a = m.M
	if i != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11406(m, d+4)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19765396
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(x)
	goto k
}
func Fn10948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, e, f, c, b, i, j, o, p, k, g, q, r, l, s, t int32
	var u, d, h int32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if n == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(c) < uint32(b) {
		goto a
	}
	if uint32(e) < uint32(c) {
		goto a
	}
	if b == e {
		goto d
	}
	if b != 0 {
		goto f
	}
g:
	if c == e {
		goto d
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(f+c))))
	if p <= -65 {
		goto a
	}
d:
	k = f + b
	g = c - b
	if -1 < g {
		goto h
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, r, 16907809)
	a = m.M
	d = q
b:
	if d != 0 {
		h = d
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn11158(m, f, e, b, c, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	return
f:
	o = int32(*(*int8)(unsafe.Add(a, uint32(f+b))))
	if o <= -65 {
		goto a
	}
	goto g
e:
	i = 20198636
	j = *(*int32)(unsafe.Add(a, _consts[52]))
	if 1073741823 < j {
		h = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[52])) = j + 1
	h = i
	goto c
h:
	if k != 0 {
		l = 0
		s = Fn3050(m, k, g, 1, l, l)
		a = m.M
		d = s
		goto b
	}
	if g == 0 {
		d = 20275416
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, u, 16907861)
	a = m.M
	d = t
	goto b
}
func Fn10992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, b, i, K, L, N, O, e, j, r, P, s, t, u, v, w int32
	var x, Q, k, l, y, z, A, R, S, n, o, T, U, B, V, W int32
	var X, d, Y, f, g, Z, aa, C, c, D, E, F, G, p, H, ab int32
	var I, ac, h, ad, ae, af, q int32
	_, _ = P, ad
	J = m.G0
	b = J - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	if i <= -1 {
		goto d
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = i + 1
	L = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if L == K {
		goto e
	}
	N = 0
	O = m.G0
	e = O - 16
	m.G0 = e
	j = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if j == 1 {
		goto f
	}
	r = j
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(r)
	if j != 1 {
		goto a
	}
	P = 0
	s = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	t = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(s)
	if s == t {
		goto h
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[171]))
	if v == u {
		goto i
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[172]))
	Q = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = w
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(w)
	k = u
j:
	l = *(*int32)(unsafe.Add(a, uint32(x+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	A = k + 4
	if v<<2 != A {
		k = A
		goto j
	}
	if Q == 0 {
		goto a
	}
	Fn12725(m, x)
	a = m.M
a:
	m.G0 = e + 16
e:
	Fn8944(m, b+4, l0+8)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < o {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, U, 16907809)
	a = m.M
	d = T
b:
	if d == 0 {
		goto l
	}
	if !(S < 1) {
		Fn12726(m, n)
		a = m.M
	}
	Y = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	if g == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = aa + -1
	Fn2197(m, g)
	a = m.M
	c = g
n:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(4))
	D = *(*int32)(unsafe.Add(a, _consts[16]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	H = c + -4
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ab&3
	I = D + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	h = c
o:
	if h != 0 {
		*(*int32)(unsafe.Add(a, uint32(h)+16)) = d
		ad = 0
		ae = *(*int32)(unsafe.Add(a, _consts[167]))
		*(*int32)(unsafe.Add(a, _consts[167])) = ae + -1
		m.G0 = b + 16
		return h
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	af = m.G0
	q = af - 16
	m.G0 = q
	if i != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, q+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = N
	goto g
i:
	R = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(R)
	goto a
h:
	Fn10203(m, e+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if n != 0 {
		B = 0
		V = Fn3050(m, n, o, 1, B, B)
		a = m.M
		d = V
		goto b
	}
	if o == 0 {
		d = 20275416
		goto b
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn4116(m, X, 16907861)
	a = m.M
	d = W
	goto b
q:
	h = 0
	goto o
m:
	C = Fn4222(m, 20216096, 1)
	a = m.M
	if C != 0 {
		c = C
		goto n
	}
	goto q
p:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11128(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, d, k, x, l, n, o, e, f, p, y, g, z, q int32
	var r, A, s, h, t, b, B, u, i, j int32
	v = base.B2i32(8071 < uint32(l0))
	if 8071 < uint32(l0) {
		goto c
	}
	c = 1
d:
	w = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[208])))
	if uint32(l0) < uint32(w&2097151) {
		goto e
	}
	d = c
f:
	k = 2
	x = *(*int32)(unsafe.Add(a, uint32(d<<(uint(k)%32))+uint32(_consts[208])))
	l = 11
	n = x << (uint(l) % 32)
	o = l0 << (uint(l) % 32)
	e = d + base.B2i32(uint32(n) < uint32(o)) + base.B2i32(n == o)
	f = e << (uint(k) % 32)
	p = 21
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	g = int32(uint32(y) >> (uint(p) % 32))
	if 1 < uint32(e) {
		r = p
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	q = int32(uint32(z) >> 21)
	if e != 0 {
		r = q
		goto a
	}
	s = 0
	h = q
g:
	if h+(g^-1) == 0 {
		j = g
		goto b
	}
	t = 0
	b = g
h:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[210]))))
	u = t + B
	if uint32(l0-s) < uint32(u) {
		j = b
		goto b
	}
	i = b + 1
	if h+-1 != i {
		t = u
		b = i
		goto h
	}
	j = i
b:
	return j & 1
c:
	c = 2
	goto d
e:
	d = v
	goto f
a:
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	s = A & 2097151
	h = r
	goto g
}
func Fn11129(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, d, f, g, p, h, q, r, b, i int32
	var s, j, k, l, t, n, e int64
	if 125951 < uint32(l0) {
		i = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>10))+uint32(_consts[212]))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(o<<4|int32(uint32(l0)>>6)&15)+uint32(_consts[213]))))
	if uint32(c) < 62 {
		goto c
	}
	d = c + -62
	if 83 <= uint32(c) {
		goto d
	}
	f = 1
	g = d << (uint(f) % 32)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[215]))))
	s = *(*int64)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[214])))
	h = f << (uint(d) % 32)
	if h&1046526 != 0 {
		goto e
	}
	j = -1
f:
	k = s ^ j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[216]))))
	l = base.I64_extend_i32_u(q)
	if h&1247233 == 0 {
		goto g
	}
	e = base.I64_rotl(k, l&255)
a:
	i = base.I32_wrap_i64(int64(uint64(e) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
b:
	return i & 1
d:
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 21
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	n = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[214])))
	e = t
	goto a
e:
	j = 0
	goto f
g:
	e = int64(uint64(k) >> (uint(l) % 64))
	goto a
}
func Fn11130(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, d, f, g, p, h, q, r, b, i int32
	var s, j, k, l, t, n, e int64
	if 127807 < uint32(l0+-192) {
		i = 0
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0)>>10))+uint32(_consts[217]))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(o<<4|int32(uint32(l0)>>6)&15)+uint32(_consts[218]))))
	if uint32(c) < 46 {
		goto c
	}
	d = c + -46
	if 71 <= uint32(c) {
		goto d
	}
	f = 1
	g = d << (uint(f) % 32)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[220]))))
	s = *(*int64)(unsafe.Add(a, uint32(p<<3)+uint32(_consts[219])))
	h = f << (uint(d) % 32)
	if h&33539069 != 0 {
		goto e
	}
	j = -1
f:
	k = s ^ j
	q = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[221]))))
	l = base.I64_extend_i32_u(q)
	if h&4258818 == 0 {
		goto g
	}
	e = base.I64_rotl(k, l&255)
a:
	i = base.I32_wrap_i64(int64(uint64(e) >> (uint(base.I64_extend_i32_u(l0)) % 64)))
b:
	return i & 1
d:
	r = m.G0
	b = r - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	n = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19630200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = *(*int64)(unsafe.Add(a, uint32(c<<3)+uint32(_consts[219])))
	e = t
	goto a
e:
	j = 0
	goto f
g:
	e = int64(uint64(k) >> (uint(l) % 64))
	goto a
}
func Fn11208(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, A, k, B, l, C, D, E, F, G, H, I, n, o, e int32
	var J, f, K, p, L, h, q, r, s, t, N, O, i, P, u, v int32
	var Q, j, R, S, w, c, T, d, U, V, x, y, z int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) < 4278190080 {
		goto d
	}
	b = g & 16777215
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if A != 0 {
		goto e
	}
	k = 65535
f:
	if uint32(b) <= uint32(k) {
		goto g
	}
	if uint32(b) < 1114112 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = B + -1
b:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(V) {
		goto i
	}
	x = l1
j:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y&-256 == 55296 {
		goto k
	}
	z = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z | b
d:
	return
h:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(G) <= uint32(b) {
		goto m
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if H != 0 {
		goto n
	}
	n = 1020
o:
	o = int32(uint32(b)>>14) + n
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < uint32(e) {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = J + -1
a:
	d = c
	goto b
g:
	l = int32(uint32(b) >> 6)
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) < uint32(C) {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = D + -1
	goto b
e:
	k = 4095
	goto f
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(E+l<<1))))
	d = g&63 + F
	goto b
m:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = T + -2
	goto b
c:
	c = w + b&15
	goto a
r:
	j = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(f+i<<(uint(j)%32)))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f+v<<(uint(j)%32)))))
	w = R<<(uint(u<<(uint(j)%32)+2)%32)&196608 | S
	goto c
s:
	Fn8672(m, 19757968, 93, 19758064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(I) <= uint32(b) {
		goto s
	}
	n = 64
	goto o
p:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(f+o<<1))))
	p = int32(uint32(b)>>9)&31 + K
	if !(uint32(p) < uint32(e)) {
		L = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c = L + -1
		goto a
	}
	h = int32(uint32(b) >> 4)
	q = h & 31
	r = int32(*(*int16)(unsafe.Add(a, uint32(f+p<<1))))
	s = r & 65535
	if r < 0 {
		goto t
	}
	t = q + s
	if uint32(t) < uint32(e) {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = N + -1
	goto a
t:
	i = int32(uint32(q)>>3) | h&24 + s&32767
	if uint32(i) < uint32(e) {
		goto v
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = P + -1
	goto a
u:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<1))))
	w = O
	goto c
v:
	u = h & 7
	v = u + i + 1
	if uint32(v) < uint32(e) {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = Q + -1
	goto a
i:
	x = U + d<<2
	goto j
k:
	z = y << 24
	goto l
}
func Fn11259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch f {
	default:
		g = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19761048, 4)
		a = m.M
		return g
	case 1:
		h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19764077, 4)
		a = m.M
		return h
	case 2:
		i = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19761052, 3)
		a = m.M
		return i
	case 3:
		j = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19760852, 5)
		a = m.M
		return j
	case 4:
		k = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19761055, 6)
		a = m.M
		return k
	case 5:
		l = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19761061, 5)
		a = m.M
		return l
	case 6:
		n = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, b, 19761066, 6)
		a = m.M
		return n
	}
}
func Fn11273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I, J int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8596(m, l1, b+68, 19759088)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[170])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[171]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[172]))
	B = *(*int32)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, _consts[173])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[171])) = n
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[170])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, c, f, d, e, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if uint32(l4) <= uint32(l2) {
		goto b
	}
	c = l4 << 2
	f = Fn12723(m, c)
	a = m.M
	if f == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l3, c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	Fn11378(m, l0, b+4, l1, l2)
	a = m.M
e:
	m.G0 = b + 16
	return
f:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l2 != 0 {
		goto g
	}
	g = 4
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn11378(m, l0, b+4, l3, l4)
	a = m.M
	goto e
g:
	d = l2 << 2
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto f
	}
	if d == 0 {
		g = e
		goto a
	}
	base.MemoryCopy(m, e, l1, d)
	g = e
	goto a
}
func Fn11543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, e, i, j, c, k, l, d, n, o, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 2
	if uint32(g) < uint32(f) {
		h = f + -3
	} else {
		h = g
	}
	switch h {
	default:
		e = Fn12723(m, 12)
		a = m.M
		if e == 0 {
			Fn11121(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
			i = 1
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(i)
			return e
		}
	case 1:
		if l0 == 0 {
			o = m.G0
			b = o - 16
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 36
			*(*int32)(unsafe.Add(a, uint32(b))) = 19767452
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
			Fn8594(m, 16780778, b+8, 19767488)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
			d = Fn12723(m, 12)
			a = m.M
			if d == 0 {
				Fn11121(m, 12, 4)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(l)
				n = 0
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(n)
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + -1
				return d
			}
		}
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c = Fn12723(m, 12)
		a = m.M
		if c == 0 {
			Fn11121(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
			k = 3
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(k)
			return c
		}
	}
}
func Fn11722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, e, i, j, f, c, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+354)))
	if i != 1 {
		f = 0
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+355)))
		f = j
	}
	Fn11531(m, b, l1, l2, l3, l4, l5)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 2 {
		if g != 1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if f&1 != 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
				*(*int32)(unsafe.Add(a, uint32(b))) = l1
				Fn11530(m, l0, l3, c, d, d, b)
				a = m.M
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	}
	m.G0 = b + 16
	return
}
func Fn11737(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, d, a, c, e, g int32
	f = m.G0
	d = 64
	a = f - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19775196
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19776948
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 608
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19776932
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 352
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19776916
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 96
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19775180
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 644
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19776900
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 640
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19776884
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 648
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	e = 7
	g = Fn9323(m, l1, 19777076, 3, 19777020, e, a+4, e)
	b = m.M
	m.G0 = a + d
	return g
}
func Fn11761(m *base.Module, l0 int32) {
	a := m.M
	var o, p int64
	var f, d, g, q, b, h, i, j, e, k, r, c, l, n int32
	o = *(*int64)(unsafe.Add(a, uint32(l0)))
	p = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if o^2|p == 0 {
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
		if f == 255 {
		} else {
			if f == 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = g + -1
				if g != 1 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					Fn11505(m, d, q)
					a = m.M
				}
			}
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
		if h != 1 {
		} else {
			Fn11676(m, b+16)
			a = m.M
			if b == -1 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + -1
				if i != 1 {
				} else {
					Fn12725(m, b)
					a = m.M
				}
			}
		}
		j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
		if j == 255 {
		} else {
			if j == 2 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+704))
				k = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = k + -1
				if k != 1 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(l0)+708))
					Fn11505(m, e, r)
					a = m.M
				}
			}
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
		if l != 1 {
		} else {
			Fn11676(m, c+16)
			a = m.M
			if c == -1 {
			} else {
				n = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = n + -1
				if n != 1 {
				} else {
					Fn12725(m, c)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn11777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, n, d, f, g, h, i, o, p, j, q, r, s int32
	var t, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = e
c:
	f = 0
	g = base.I32_ctz(d)
	if 17 < uint32(g) {
		c = f
		goto a
	}
	h = 2
	i = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[222])))
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(i)<<(uint(h)%32))+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4748))<<32 | base.I64_extend_i32_u(b+4)
	p = Fn8682(m, l, n, 16780778, b+8)
	a = m.M
	if p == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 20090312, 3)
	a = m.M
	c = t
	goto a
d:
	j = d & (i ^ -1)
	if j != 0 {
		d = j
		goto c
	}
	c = f
	goto a
}
func Fn12005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, g, f, p, i, q, j, r, b, s, k, t, u, l, v int32
	var w, x, y, z, A, B, C, d, D, E, F, h, G, e, H int32
	var n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(f) < uint32(g) {
		h = 0
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p == 0 {
		goto d
	}
	i = c + 4
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = m.G0
	b = r - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(j) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(g) {
		goto b
	}
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn11010(m, b+28, l0+48, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 2 {
		goto e
	}
	if k != 1 {
		l = 0
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+32))
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	l = 1
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	m.G0 = b + 48
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		goto g
	}
	h = 0
a:
	m.G0 = c + 16
	return h
h:
	G = m.G0
	e = G - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 1
	goto a
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(F) < uint32(E) {
		goto h
	}
	goto c
g:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(A) <= uint32(B) {
		goto c
	}
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11847(m, c+4, l0, x, y, g, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z != 0 {
		goto i
	}
	h = 0
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	Fn8600(m, 19776722, 34, b+44, 19767144, 19776756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(n)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(n)%64) | base.I64_extend_i32_u(b+28)
	Fn8594(m, 16778523, b+8, 19766472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, ad, e, b, c, ae, af, ag, ah, x, ai, y, t, z, A, B int32
	var i, r, s, f, u, C, j, D, E, F, G, H, I, J, K, L int32
	var v, N, O, k, P, Q, R, S, T, w, l, n, U, V, W, o int32
	var X, Y, g, Z, aa, h, aj, ak, ab, al, d, am, ac, p int32
	q = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		p = q
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ae == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(af) <= uint32(b) {
		p = q
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b))))
	if ag == x {
		goto h
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if ai&255 != x {
		p = q
		goto c
	}
h:
	ac = b + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = e + 16
	return
g:
	y = 4
	t = e + y
	z = l1 + y
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(B) < uint32(c) {
		goto e
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	f = A + b
	u = c - b
	if 3 < uint32(u) {
		goto j
	}
	C = u
	j = f
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == D {
		g = j
		goto a
	}
	if r == D {
		g = j
		goto a
	}
	E = C + -1
	if E != 0 {
		C = E
		j = j + 1
		goto k
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj == 0 {
		p = q
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ak) <= uint32(ab) {
		ac = ab
		goto i
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Z = g - f + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z + aa
	h = aa
	goto b
f:
	W = u
	o = f
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if s == X {
		g = o
		goto a
	}
	if r == X {
		g = o
		goto a
	}
	Y = W + -1
	if Y != 0 {
		W = Y
		o = o + 1
		goto l
	}
	h = i
	goto b
d:
	if uint32(v) <= uint32(l) {
		h = i
		goto b
	}
	n = l
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s == U {
		g = n
		goto a
	}
	if r == U {
		g = n
		goto a
	}
	V = n + 1
	if V != v {
		n = V
		goto m
	}
	h = i
	goto b
e:
	Fn8618(m, b, c, B, 19775728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = s * 16843009
	H = F ^ G
	I = -2139062144
	if (16843008-H|H)&I != I {
		goto f
	}
	J = r * 16843009
	K = F ^ J
	L = -2139062144
	if (16843008-K|K)&L != L {
		goto f
	}
	v = A + c
	N = 4 - f&3
	O = f + N
	if c+-4 < N+b {
		l = O
		goto d
	}
	k = O
n:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = P ^ G
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		l = k
		goto d
	}
	S = P ^ J
	T = -2139062144
	if (16843008-S|S)&T != T {
		l = k
		goto d
	}
	w = k + 4
	if uint32(w) <= uint32(v+-4) {
		k = w
		goto n
	}
	l = w
	goto d
}
func Fn12065(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, c, e, k, b, o, f, h, g, p, l, n, i int32
	if l2 == 0 {
		i = 4
		goto a
	}
	j = l2 << 4
	d = Fn12723(m, j)
	a = m.M
	if d == 0 {
		goto c
	}
	c = l1
	e = 0
	k = l2
d:
	if l2<<4 == e {
		i = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != 0 {
		goto e
	}
	h = 1
b:
	g = d + e
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(g+12))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	l = 16
	n = k + -1
	if n != 0 {
		c = c + l
		e = e + l
		k = n
		goto d
	}
	i = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
f:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = Fn12723(m, b)
	a = m.M
	if f == 0 {
		goto f
	}
	if b == 0 {
		h = f
		goto b
	}
	base.MemoryCopy(m, f, o, b)
	h = f
	goto b
}
func Fn12078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, d, x, e, n, f, y, z, o, A, p, B, q, r, s int32
	var C, D, c, g, t, h, u, E, v, i, j, F, G, H, I, J int32
	var k, K, L, N, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != b {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = x
	n = b
	f = l
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != z {
		goto a
	}
	o = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	p = 255
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	if A&p != B&p {
		goto a
	}
	q = 2
	r = n + -1
	if r != 0 {
		e = e + q
		n = r
		f = f + q
		goto d
	}
b:
	return
a:
	s = b << 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b) <= uint32(C-d) {
		k = d
		goto c
	}
	D = m.G0
	c = D - 16
	m.G0 = c
	g = b + d
	if uint32(b) <= uint32(g) {
		goto e
	}
	t = 0
	Fn8633(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if s == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, K+k<<1, l, s)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + b
	Fn11584(m, l0)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N != 0 {
		goto g
	}
	w = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = J
	goto c
e:
	h = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = u << 1
	if uint32(g) < uint32(v) {
		goto j
	}
	i = g
k:
	if uint32(i) < uint32(h) {
		goto l
	}
	j = i
m:
	Fn12063(m, c+h, u, E, j, 1, 2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = v
	goto k
l:
	j = h
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = c + 16
	goto i
g:
	w = L
	goto h
}
func Fn12120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, h, i, y, z, A, B, S, j, k, l, n, o, C, D, E int32
	var F, G, d, H, p, q, e, I, J, f, T, r, s, t, u, v int32
	var K, L, N, O, P, g, Q, U, V, w, x, W, b int32
	var R int64
	c = 0
	switch l2 {
	case 0:
		w = c
		x = c
		goto a
	case 1:
		e = c
		I = c
		goto d
	default:
	}
	h = 0
	i = l2
e:
	y = int32(uint32(i) >> 1)
	z = y + h
	A = 4
	B = l1 + z<<(uint(A)%32)
	S = *(*int32)(unsafe.Add(a, uint32(B)))
	j = *(*int32)(unsafe.Add(a, uint32(B+A)))
	if uint32(j) < uint32(l4) {
		goto f
	}
	k = l4
g:
	l = 0
	if k == l {
		d = l
		goto b
	}
	n = S
	o = l3
	C = k
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D != E {
		goto i
	}
	F = 1
	G = C + -1
	if G != 0 {
		n = n + F
		o = o + F
		C = G
		goto h
	}
	d = l
b:
	if d != 0 {
		goto j
	}
	H = j - l4
k:
	if 0 < H {
		goto l
	}
	p = z
m:
	q = i - y
	if 1 < uint32(q) {
		h = p
		i = q
		goto e
	}
	e = p
	I = q
d:
	J = 4
	f = l1 + e<<(uint(J)%32)
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f+J)))
	if uint32(r) < uint32(l4) {
		goto n
	}
	s = l4
o:
	t = 0
	if s == t {
		g = t
		goto c
	}
	u = T
	v = l3
	K = s
p:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if L != N {
		goto q
	}
	O = 1
	P = K + -1
	if P != 0 {
		u = u + O
		v = v + O
		K = P
		goto p
	}
	g = t
c:
	if g != 0 {
		goto r
	}
	Q = r - l4
s:
	if Q != 0 {
		w = c
		x = I
		goto a
	}
	if uint32(l2) <= uint32(e) {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = V
	x = U
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	return
t:
	W = m.G0
	b = W - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	R = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19830852)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = j
	goto g
i:
	d = D - E
	goto b
j:
	H = d
	goto k
l:
	p = h
	goto m
n:
	s = r
	goto o
q:
	g = L - N
	goto c
r:
	Q = g
	goto s
}
func Fn12144(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, c, d, n, o, e, p, q, h, i, j, f, g int32
	var r, s, t, u, v, w, x int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	b = Fn12723(m, 36)
	a = m.M
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	r = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	f = b
	g = 11
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
b:
	Fn12726(m, h)
	a = m.M
	f = i
	g = j
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = e
	i = p
	j = q
	goto b
f:
	Fn11121(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn12723(m, 24)
	a = m.M
	if c == 0 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == d {
		f = c
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = o
	i = c
	j = d
	goto b
}
func Fn12190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, n, d, f, g, h, i, o, p, j, q, r, s int32
	var t, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = e
c:
	f = 0
	g = base.I32_ctz(d)
	if 17 < uint32(g) {
		c = f
		goto a
	}
	h = 2
	i = *(*int32)(unsafe.Add(a, uint32(g<<(uint(h)%32))+uint32(_consts[224])))
	o = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(i)<<(uint(h)%32))+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4748))<<32 | base.I64_extend_i32_u(b+4)
	p = Fn8682(m, l, n, 16780778, b+8)
	a = m.M
	if p == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
b:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 20090312, 3)
	a = m.M
	c = t
	goto a
d:
	j = d & (i ^ -1)
	if j != 0 {
		d = j
		goto c
	}
	c = f
	goto a
}
func Fn12233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, f, c, g, j, d, e, s, t, u, k, v, w, h int32
	var b, l, n, o, p, q, r int64
	if l2&1 == 0 {
		goto b
	}
	i = 0
	f = int32(uint32(l2) >> 1)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(c)+8))
	l = 4294967295
	if uint64(b) < uint64(l) {
		goto c
	}
	n = l
d:
	j = g - base.I32_wrap_i64(n)
	if uint32(g) < uint32(j) {
		goto e
	}
	d = j
f:
	if uint32(f) < uint32(d) {
		goto g
	}
	e = d
h:
	if e == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	o = base.I64_extend_i32_u(g)
	if uint64(b) < uint64(o) {
		goto j
	}
	p = o
k:
	base.MemoryCopy(m, s+base.I32_wrap_i64(p), l1, e)
i:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b + base.I64_extend_i32_u(e)
	if uint32(f) <= uint32(d) {
		h = i
		goto a
	}
	t = 0
	q = *(*int64)(unsafe.Add(a, _consts[226]))
	r = 255
	if q&r == r {
		h = t
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u != 3 {
		goto l
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[v].(func(*base.Module, int32))(m, k)
	a = m.M
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	return 1
a:
	return h
b:
	w = Fn8682(m, l0, 20102896, l1, l2)
	a = m.M
	h = w
	goto a
c:
	n = b
	goto d
e:
	d = i
	goto f
g:
	e = f
	goto h
j:
	p = b
	goto k
}
func Fn12440(m *base.Module) {
	a := m.M
	var r, c, s, t, e, j, u, v, k, f, w, x, y, d, z, l int32
	var g, h, n, A, b, B, o, p, C, D, q, i int32
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	s = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if s&1 != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, _consts[227])))
	if t&1 != 0 {
		goto b
	}
	e = 3
g:
	j = Fn12352(m, e, c+8)
	a = m.M
	if j == 0 {
		goto h
	}
	if j != 8 {
		goto c
	}
	u = 1
	*(*uint8)(unsafe.Add(a, _consts[227])) = uint8(u)
b:
	m.G0 = c + 16
	return
d:
	Fn12372(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn12372(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if v != 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = Fn12723(m, k+1)
	a = m.M
	if f == 0 {
		goto d
	}
	w = Fn12353(m, e, f, k)
	a = m.M
	if w != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(f+x))) = uint8(y)
	d = *(*int32)(unsafe.Add(a, _consts[228]))
	z = *(*int32)(unsafe.Add(a, _consts[229]))
	if d != z {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[230]))
	if d != 0 {
		goto j
	}
	g = 4
k:
	h = Fn12727(m, 8, g)
	a = m.M
	if h != 0 {
		goto l
	}
	i = -1
f:
	Fn12726(m, f)
	a = m.M
	if i != 0 {
		goto d
	}
i:
	e = e + 1
	goto g
e:
	b = f
a:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch B + -46 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
o:
	p = Fn12683(m, b)
	a = m.M
	if p != 0 {
		goto p
	}
	i = -1
	goto f
l:
	n = d << 3
	if n == 0 {
		goto q
	}
	base.MemoryCopy(m, h, l, n)
q:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[229])) = g
	*(*int32)(unsafe.Add(a, _consts[230])) = h
	Fn12725(m, l)
	a = m.M
	goto e
j:
	g = d << 1
	goto k
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		b = b + 1
		goto a
	}
	if o != 47 {
		goto o
	}
	b = b + 2
	goto a
n:
	b = b + 1
	goto a
p:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[228])) = d + 1
	D = *(*int32)(unsafe.Add(a, _consts[230]))
	q = D + d<<3
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	i = C
	goto f
}
func Fn12597(m *base.Module, l0 float64) float64 {
	k := m.M
	var w, i, j, x int32
	var d, h, a, e, l, n, b, o, p, q, f, r, s, c, t, u float64
	var v, g float64
	w = m.G0
	i = w - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(j) {
		if uint32(j) < 2146435072 {
			x = Fn12563(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch x & 3 {
			default:
				e = base.F64_mul(a, a)
				l = base.F64_mul(a, e)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(l, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(l, float64(0.16666666666666632))))
			case 1:
				n = float64(1)
				b = base.F64_mul(a, a)
				o = base.F64_mul(b, float64(0.5))
				p = base.F64_sub(n, o)
				q = base.F64_mul(b, b)
				g = base.F64_add(p, base.F64_add(base.F64_sub(base.F64_sub(n, p), o), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(q, q), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 2:
				f = base.F64_mul(a, a)
				r = base.F64_mul(a, f)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(r, float64(0.16666666666666632)))))
			case 3:
				s = float64(1)
				c = base.F64_mul(a, a)
				t = base.F64_mul(c, float64(0.5))
				u = base.F64_sub(s, t)
				v = base.F64_mul(c, c)
				g = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(v, v), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			}
		} else {
			g = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(j) < 1045430272 {
			g = l0
		} else {
			d = base.F64_mul(l0, l0)
			g = base.F64_add(base.F64_mul(base.F64_mul(l0, d), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))), float64(-0.16666666666666632))), l0)
		}
	}
	m.G0 = i + 16
	return g
}
func Fn12601(m *base.Module, l0 float64) float64 {
	var i, d, U, v, w, V, a, F, W, j, X, Y, Z, r, aa, ab float64
	var G, ac, ad, ae, H, k, e, af, x, y, ag, b, I, ah, l, ai float64
	var aj, ak, s, al, am, J, an, ao, ap, K, g, f, aq, z, A, ar float64
	var c, L, as, n, at, au, av, t, aw, ax, M, ay, az, aA, N, h float64
	var u, aB float64
	var B, O, P, Q int64
	var C, aC, R, o, D, aD, S, p, E, aE, T, q int32
	i = base.F64_abs(l0)
	B = base.I64_reinterpret_f64(i)
	if uint64(B) < 4603122931675955200 {
		goto q
	}
	if uint64(B) < 4626322721511309312 {
		goto r
	}
	u = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), i), float64(1))
d:
	if base.I64_reinterpret_f64(l0) < 0 {
		goto s
	}
	aB = u
t:
	return aB
q:
	if uint64(B) < 4598272728187797504 {
		goto u
	}
	e = base.F64_add(i, i)
	P = base.I64_reinterpret_f64(e)
	D = base.I32_wrap_i64(int64(uint64(P)>>32)) & 2147483647
	if uint32(D) < 1078159482 {
		goto v
	}
	if base.F64_ne(e, e) != 0 {
		K = e
		goto e
	}
	if 0 <= P {
		goto w
	}
	g = float64(-1)
a:
	u = base.F64_div(g, base.F64_add(g, float64(2)))
	goto d
r:
	d = base.F64_add(i, i)
	O = base.I64_reinterpret_f64(d)
	C = base.I32_wrap_i64(int64(uint64(O)>>32)) & 2147483647
	if uint32(C) < 1078159482 {
		goto x
	}
	if base.F64_ne(d, d) != 0 {
		H = d
		goto f
	}
	if 0 <= O {
		goto y
	}
	k = float64(-1)
b:
	u = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(k, float64(2))))
	goto d
f:
	k = H
	goto b
k:
	W = base.F64_mul(a, float64(0.5))
	j = base.F64_mul(a, W)
	X = base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	Y = base.F64_sub(float64(3), base.F64_mul(X, W))
	Z = base.F64_mul(j, base.F64_div(base.F64_sub(X, Y), base.F64_sub(float64(6), base.F64_mul(a, Y))))
	if o != 0 {
		goto z
	}
	k = base.F64_sub(a, base.F64_sub(base.F64_mul(a, Z), j))
	goto b
A:
	if uint32(C) < 1016070144 {
		H = d
		goto f
	}
	a = d
	o = 0
	F = float64(0)
	goto k
g:
	V = base.F64_sub(v, w)
	a = V
	o = R
	F = base.F64_sub(base.F64_sub(v, V), w)
	goto k
l:
	aC = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	U = base.F64_convert_i32_s(aC)
	R = aC
	v = base.F64_add(d, base.F64_mul(U, float64(-0.6931471803691238)))
	w = base.F64_mul(U, float64(1.9082149292705877e-10))
	goto g
x:
	if uint32(C) < 1071001155 {
		goto A
	}
	if 1072734897 < uint32(C) {
		goto l
	}
	if O < 0 {
		goto B
	}
	R = 1
	v = base.F64_add(d, float64(-0.6931471803691238))
	w = float64(1.9082149292705877e-10)
	goto g
y:
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto l
	}
	k = base.F64_mul(d, float64(8.98846567431158e+307))
	goto b
B:
	R = -1
	v = base.F64_add(d, float64(0.6931471803691238))
	w = float64(-1.9082149292705877e-10)
	goto g
z:
	r = base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_sub(Z, F)), F), j)
	switch o + 1 {
	case 0:
		goto C
	default:
	case 2:
		goto D
	}
	ab = base.F64_reinterpret_i64(base.I64_extend_i32_u(o+1023) << 52)
	if uint32(o) < 57 {
		goto E
	}
	G = base.F64_add(base.F64_sub(a, r), float64(1))
	if o == 1024 {
		goto F
	}
	ac = base.F64_mul(G, ab)
G:
	k = base.F64_add(ac, float64(-1))
	goto b
D:
	if base.F64_lt(a, float64(-0.25)) == 0 {
		goto H
	}
	k = base.F64_mul(base.F64_sub(r, base.F64_add(a, float64(0.5))), float64(-2))
	goto b
C:
	k = base.F64_add(base.F64_mul(base.F64_sub(a, r), float64(0.5)), float64(-0.5))
	goto b
H:
	aa = base.F64_sub(a, r)
	k = base.F64_add(base.F64_add(aa, aa), float64(1))
	goto b
E:
	ad = base.F64_reinterpret_i64(base.I64_extend_i32_u(o^1023) << 52)
	if 19 < uint32(o) {
		goto I
	}
	ae = base.F64_add(base.F64_sub(float64(1), ad), base.F64_sub(a, r))
J:
	H = base.F64_mul(ae, ab)
	goto f
F:
	ac = base.F64_mul(base.F64_add(G, G), float64(8.98846567431158e+307))
	goto G
I:
	ae = base.F64_add(base.F64_sub(a, base.F64_add(r, ad)), float64(1))
	goto J
u:
	if uint64(B) < 4503599627370496 {
		u = i
		goto d
	}
	f = base.F64_mul(i, float64(-2))
	Q = base.I64_reinterpret_f64(f)
	E = base.I32_wrap_i64(int64(uint64(Q)>>32)) & 2147483647
	if uint32(E) < 1078159482 {
		goto K
	}
	if base.F64_ne(f, f) != 0 {
		N = f
		goto h
	}
	if 0 <= Q {
		goto L
	}
	h = float64(-1)
c:
	u = base.F64_div(base.F64_neg(h), base.F64_add(h, float64(2)))
	goto d
e:
	g = K
	goto a
m:
	ah = base.F64_mul(b, float64(0.5))
	l = base.F64_mul(b, ah)
	ai = base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aj = base.F64_sub(float64(3), base.F64_mul(ai, ah))
	ak = base.F64_mul(l, base.F64_div(base.F64_sub(ai, aj), base.F64_sub(float64(6), base.F64_mul(b, aj))))
	if p != 0 {
		goto M
	}
	g = base.F64_sub(b, base.F64_sub(base.F64_mul(b, ak), l))
	goto a
N:
	if uint32(D) < 1016070144 {
		K = e
		goto e
	}
	b = e
	p = 0
	I = float64(0)
	goto m
i:
	ag = base.F64_sub(x, y)
	b = ag
	p = S
	I = base.F64_sub(base.F64_sub(x, ag), y)
	goto m
n:
	aD = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(e, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), e)))
	af = base.F64_convert_i32_s(aD)
	S = aD
	x = base.F64_add(e, base.F64_mul(af, float64(-0.6931471803691238)))
	y = base.F64_mul(af, float64(1.9082149292705877e-10))
	goto i
v:
	if uint32(D) < 1071001155 {
		goto N
	}
	if 1072734897 < uint32(D) {
		goto n
	}
	if P < 0 {
		goto O
	}
	S = 1
	x = base.F64_add(e, float64(-0.6931471803691238))
	y = float64(1.9082149292705877e-10)
	goto i
w:
	if base.F64_gt(e, float64(709.782712893384)) == 0 {
		goto n
	}
	g = base.F64_mul(e, float64(8.98846567431158e+307))
	goto a
O:
	S = -1
	x = base.F64_add(e, float64(0.6931471803691238))
	y = float64(-1.9082149292705877e-10)
	goto i
M:
	s = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(ak, I)), I), l)
	switch p + 1 {
	case 0:
		goto P
	default:
	case 2:
		goto Q
	}
	am = base.F64_reinterpret_i64(base.I64_extend_i32_u(p+1023) << 52)
	if uint32(p) < 57 {
		goto R
	}
	J = base.F64_add(base.F64_sub(b, s), float64(1))
	if p == 1024 {
		goto S
	}
	an = base.F64_mul(J, am)
T:
	g = base.F64_add(an, float64(-1))
	goto a
Q:
	if base.F64_lt(b, float64(-0.25)) == 0 {
		goto U
	}
	g = base.F64_mul(base.F64_sub(s, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
P:
	g = base.F64_add(base.F64_mul(base.F64_sub(b, s), float64(0.5)), float64(-0.5))
	goto a
U:
	al = base.F64_sub(b, s)
	g = base.F64_add(base.F64_add(al, al), float64(1))
	goto a
R:
	ao = base.F64_reinterpret_i64(base.I64_extend_i32_u(p^1023) << 52)
	if 19 < uint32(p) {
		goto V
	}
	ap = base.F64_add(base.F64_sub(float64(1), ao), base.F64_sub(b, s))
W:
	K = base.F64_mul(ap, am)
	goto e
S:
	an = base.F64_mul(base.F64_add(J, J), float64(8.98846567431158e+307))
	goto T
V:
	ap = base.F64_add(base.F64_sub(b, base.F64_add(s, ao)), float64(1))
	goto W
h:
	h = N
	goto c
o:
	as = base.F64_mul(c, float64(0.5))
	n = base.F64_mul(c, as)
	at = base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, base.F64_add(base.F64_mul(n, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	au = base.F64_sub(float64(3), base.F64_mul(at, as))
	av = base.F64_mul(n, base.F64_div(base.F64_sub(at, au), base.F64_sub(float64(6), base.F64_mul(c, au))))
	if q != 0 {
		goto X
	}
	h = base.F64_sub(c, base.F64_sub(base.F64_mul(c, av), n))
	goto c
Y:
	if uint32(E) < 1016070144 {
		N = f
		goto h
	}
	c = f
	q = 0
	L = float64(0)
	goto o
j:
	ar = base.F64_sub(z, A)
	c = ar
	q = T
	L = base.F64_sub(base.F64_sub(z, ar), A)
	goto o
p:
	aE = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(f, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), f)))
	aq = base.F64_convert_i32_s(aE)
	T = aE
	z = base.F64_add(f, base.F64_mul(aq, float64(-0.6931471803691238)))
	A = base.F64_mul(aq, float64(1.9082149292705877e-10))
	goto j
K:
	if uint32(E) < 1071001155 {
		goto Y
	}
	if 1072734897 < uint32(E) {
		goto p
	}
	if Q < 0 {
		goto Z
	}
	T = 1
	z = base.F64_add(f, float64(-0.6931471803691238))
	A = float64(1.9082149292705877e-10)
	goto j
L:
	if base.F64_gt(f, float64(709.782712893384)) == 0 {
		goto p
	}
	h = base.F64_mul(f, float64(8.98846567431158e+307))
	goto c
Z:
	T = -1
	z = base.F64_add(f, float64(0.6931471803691238))
	A = float64(-1.9082149292705877e-10)
	goto j
X:
	t = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(av, L)), L), n)
	switch q + 1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
	ax = base.F64_reinterpret_i64(base.I64_extend_i32_u(q+1023) << 52)
	if uint32(q) < 57 {
		goto ac
	}
	M = base.F64_add(base.F64_sub(c, t), float64(1))
	if q == 1024 {
		goto ad
	}
	ay = base.F64_mul(M, ax)
ae:
	h = base.F64_add(ay, float64(-1))
	goto c
ab:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto af
	}
	h = base.F64_mul(base.F64_sub(t, base.F64_add(c, float64(0.5))), float64(-2))
	goto c
aa:
	h = base.F64_add(base.F64_mul(base.F64_sub(c, t), float64(0.5)), float64(-0.5))
	goto c
af:
	aw = base.F64_sub(c, t)
	h = base.F64_add(base.F64_add(aw, aw), float64(1))
	goto c
ac:
	az = base.F64_reinterpret_i64(base.I64_extend_i32_u(q^1023) << 52)
	if 19 < uint32(q) {
		goto ag
	}
	aA = base.F64_add(base.F64_sub(float64(1), az), base.F64_sub(c, t))
ah:
	N = base.F64_mul(aA, ax)
	goto h
ad:
	ay = base.F64_mul(base.F64_add(M, M), float64(8.98846567431158e+307))
	goto ae
ag:
	aA = base.F64_add(base.F64_sub(c, base.F64_add(t, az)), float64(1))
	goto ah
s:
	aB = base.F64_neg(u)
	goto t
}
func Fn12643(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, c, n, o, d, i, j, e, f, k, g, h, b int32
	l = *(*int32)(unsafe.Add(a, _consts[23]))
	if l == 20541328 {
		goto b
	}
	c = 20541328
	*(*int32)(unsafe.Add(a, _consts[23])) = c
	n = 0
	*(*int32)(unsafe.Add(a, _consts[231])) = n
	*(*int32)(unsafe.Add(a, _consts[232])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[233])) = 16777216
	o = *(*int32)(unsafe.Add(a, _consts[234]))
	*(*int32)(unsafe.Add(a, _consts[235])) = o
	*(*int32)(unsafe.Add(a, _consts[236])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[237])) = c
	*(*int32)(unsafe.Add(a, _consts[238])) = c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	i = *(*int32)(unsafe.Add(a, _consts[239]))
	if d&-1073741825 != i {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if j == 2147483647 {
		b = -1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j + 1
	return 0
a:
	return b
c:
	e = -1
	if e < d {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if f != 0 {
		goto f
	}
	k = i
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = k
	if f != 0 {
		b = e
		goto a
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[240]))
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = h
	if h == g {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+112)) = l0
h:
	*(*int32)(unsafe.Add(a, _consts[240])) = l0
	b = g
	goto a
d:
	if d != 0 {
		b = e
		goto a
	}
	goto e
f:
	k = f
	goto g
}
func Fn12666(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, i, j, k int64
	var l, n, d, r, s, e, o, b, f, g, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if h == 0 {
		goto b
	}
	if h <= c {
		e = l
		o = n
		goto c
	}
b:
	d = Fn12623(m, l0)
	a = m.M
	if -1 < d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = r
	o = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = i + base.I64_extend_i32_s(p-b)
	if uint32(p) < uint32(b) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(d)
e:
	return d
}
func Fn12693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, e, s, f, g, l, t, n, o, p, h, i, u, j, q int32
	var k, c, v int32
	var d int64
	r = m.G0
	b = r - 32
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if e == 0 {
		return 0
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if s == 0 {
		goto b
	}
	f = l1 + 1
	g = e
c:
	l = b + int32(uint32(g)>>3)&28
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l))) = int32(int64(t) | int64(n<<(uint(g)%32)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if o != 0 {
		f = f + n
		g = o
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		k = l0
		goto a
	}
	h = l0
	i = p
d:
	u = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(i)>>3)&28)))
	if int32(uint32(u)>>(uint(i)%32))&1 == 0 {
		k = h
		goto a
	}
	j = h + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q != 0 {
		h = j
		i = q
		goto d
	}
	k = j
a:
	return k - l0
b:
	c = 0
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c))))
	if v == e {
		c = c + 1
		goto e
	}
	return c + 0
}
