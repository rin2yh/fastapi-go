//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p106"
	"math"
	"unsafe"
)

func Fn98(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, n, c, w, f, x, y, g, z, A, h, B, i, d, C, b int32
	var D, j, o, e, k, l, p, E, q, F, G, H, I, J, r, s int32
	var t, K, u, L, N int32
	_, _, _, _ = w, A, B, C
	if l2 != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = 12
	c = Fn4698(m, v, n)
	a = m.M
	if c != 0 {
		goto d
	}
	w = Fn4137(m)
	a = m.M
	f = 0
e:
	if f != 0 {
		goto f
	}
	return 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = y + 1
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(g) < 1073741825 {
		goto g
	}
	A = Fn4137(m)
	a = m.M
	b = 0
a:
	if b != 0 {
		goto h
	}
	return 0
f:
	x = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*int32)(unsafe.Add(a, uint32(x))) = l1
	return f
d:
	base.MemoryFill(m, c, int32(0), n)
	*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c))) = 1
	f = c
	goto e
h:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(D))) = l1
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j < 2 {
		goto b
	}
	if j == 2 {
		s = 1
		goto i
	}
	o = j + -1
	e = 4
	k = 0
j:
	l = 4
	p = b + l
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	q = l2 + l
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	G = *(*int32)(unsafe.Add(a, uint32(F+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(E+e))) = G
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	I = *(*int32)(unsafe.Add(a, uint32(q)))
	J = *(*int32)(unsafe.Add(a, uint32(I+e)))
	*(*int32)(unsafe.Add(a, uint32(H+e+l))) = J
	r = k + 2
	if o&-2 != r {
		e = e + 8
		k = r
		goto j
	}
	if o&1 == 0 {
		goto b
	}
	s = k + 3
i:
	t = 4
	K = *(*int32)(unsafe.Add(a, uint32(b+t)))
	u = s << 2
	L = *(*int32)(unsafe.Add(a, uint32(l2+t)))
	N = *(*int32)(unsafe.Add(a, uint32(L+u+-4)))
	*(*int32)(unsafe.Add(a, uint32(K+u))) = N
b:
	return b
g:
	if g != 0 {
		goto k
	}
	h = 0
l:
	if !(uint32(h) < 4294967284) {
		B = Fn4137(m)
		a = m.M
		b = 0
		goto a
	}
	i = h + 12
	d = Fn4698(m, z, i)
	a = m.M
	if d != 0 {
		goto m
	}
	C = Fn4137(m)
	a = m.M
	b = 0
	goto a
k:
	h = g<<2 + -4
	goto l
m:
	if i == 0 {
		goto n
	}
	base.MemoryFill(m, d, int32(0), i)
n:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	b = d
	goto a
}
func Fn106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, b, B, C, i, D, j, d, E, c, q, r, f, s, g, t int32
	var h, F, e, G, u, H, I, k, J, K, v, L, N, l, w, x int32
	var n, o, y, O, p, P, z int32
	_, _, _ = C, D, E
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	C = Fn4137(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	q = b & 3
	if uint32(b) < 4 {
		w = 0
		goto f
	}
	r = 0
	f = r
	s = r
g:
	g = c + f
	t = 8
	h = l1 + f
	F = *(*int32)(unsafe.Add(a, uint32(h+t)))
	e = 4
	G = *(*int32)(unsafe.Add(a, uint32(F+e)))
	*(*int32)(unsafe.Add(a, uint32(g+t))) = G
	u = 12
	H = *(*int32)(unsafe.Add(a, uint32(h+u)))
	I = *(*int32)(unsafe.Add(a, uint32(H+e)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = I
	k = 16
	J = *(*int32)(unsafe.Add(a, uint32(h+k)))
	K = *(*int32)(unsafe.Add(a, uint32(J+e)))
	*(*int32)(unsafe.Add(a, uint32(g+k))) = K
	v = 20
	L = *(*int32)(unsafe.Add(a, uint32(h+v)))
	N = *(*int32)(unsafe.Add(a, uint32(L+e)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = N
	l = s + e
	if b&2147483644 != l {
		f = f + k
		s = l
		goto g
	}
	if q == 0 {
		goto b
	}
	w = l
f:
	x = w<<2 + 8
	n = c + x
	o = l1 + x
	y = q
h:
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 4
	P = *(*int32)(unsafe.Add(a, uint32(O+p)))
	*(*int32)(unsafe.Add(a, uint32(n))) = P
	z = y + -1
	if z != 0 {
		n = n + p
		o = o + p
		y = z
		goto h
	}
b:
	return c
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = A
	goto d
e:
	if b != 0 {
		goto i
	}
	i = 0
j:
	if !(uint32(i) < 4294967284) {
		D = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn4698(m, B, j)
	a = m.M
	if d != 0 {
		goto k
	}
	E = Fn4137(m)
	a = m.M
	c = 0
	goto a
i:
	i = b<<2 + -4
	goto j
k:
	if j == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), j)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, i, E, j, d, F, c, p, q, r, s, f, t int32
	var g, u, h, G, e, H, v, I, J, w, K, L, N, O, k, x int32
	var y, l, n, z, P, o, Q, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4137(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	p = b & 3
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if uint32(b) < uint32(q) {
		x = 0
		goto f
	}
	s = 0
	f = s
	t = s
g:
	g = c + f
	u = 8
	h = r + f
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 4
	H = *(*int32)(unsafe.Add(a, uint32(G+e)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = H
	v = 12
	I = *(*int32)(unsafe.Add(a, uint32(h+e)))
	J = *(*int32)(unsafe.Add(a, uint32(I+e)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = J
	w = 16
	K = *(*int32)(unsafe.Add(a, uint32(h+u)))
	L = *(*int32)(unsafe.Add(a, uint32(K+e)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = L
	N = *(*int32)(unsafe.Add(a, uint32(h+v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+e)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = O
	k = t + e
	if b&2147483644 != k {
		f = f + w
		t = k
		goto g
	}
	if p == 0 {
		goto b
	}
	x = k
f:
	y = x << 2
	l = y + c + 8
	n = r + y
	z = p
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 4
	Q = *(*int32)(unsafe.Add(a, uint32(P+o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	A = z + -1
	if A != 0 {
		l = l + o
		n = n + o
		z = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	i = 0
j:
	if !(uint32(i) < 4294967284) {
		E = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn4698(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4137(m)
	a = m.M
	c = 0
	goto a
i:
	i = b<<2 + -4
	goto j
k:
	if j == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), j)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, i, E, j, d, F, c, p, q, r, s, f, t int32
	var g, u, h, G, e, H, v, I, J, w, K, L, N, O, k, x int32
	var y, l, n, z, P, o, Q, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4137(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	p = b & 3
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if uint32(b) < uint32(q) {
		x = 0
		goto f
	}
	s = 0
	f = s
	t = s
g:
	g = c + f
	u = 8
	h = r + f
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 4
	H = *(*int32)(unsafe.Add(a, uint32(G+e)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = H
	v = 12
	I = *(*int32)(unsafe.Add(a, uint32(h+e)))
	J = *(*int32)(unsafe.Add(a, uint32(I+e)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = J
	w = 16
	K = *(*int32)(unsafe.Add(a, uint32(h+u)))
	L = *(*int32)(unsafe.Add(a, uint32(K+e)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = L
	N = *(*int32)(unsafe.Add(a, uint32(h+v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+e)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = O
	k = t + e
	if b&2147483644 != k {
		f = f + w
		t = k
		goto g
	}
	if p == 0 {
		goto b
	}
	x = k
f:
	y = x << 2
	l = y + c + 8
	n = r + y
	z = p
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 4
	Q = *(*int32)(unsafe.Add(a, uint32(P+o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	A = z + -1
	if A != 0 {
		l = l + o
		n = n + o
		z = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	i = 0
j:
	if !(uint32(i) < 4294967284) {
		E = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn4698(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4137(m)
	a = m.M
	c = 0
	goto a
i:
	i = b<<2 + -4
	goto j
k:
	if j == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), j)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, i, E, j, d, F, c, p, q, r, s, f, t int32
	var g, u, h, G, e, H, v, I, J, w, K, L, N, O, k, x int32
	var y, l, n, z, P, o, Q, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4137(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	p = b & 3
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(l1+q)))
	if uint32(b) < uint32(q) {
		x = 0
		goto f
	}
	s = 0
	f = s
	t = s
g:
	g = c + f
	u = 8
	h = r + f
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	e = 4
	H = *(*int32)(unsafe.Add(a, uint32(G+e)))
	*(*int32)(unsafe.Add(a, uint32(g+u))) = H
	v = 12
	I = *(*int32)(unsafe.Add(a, uint32(h+e)))
	J = *(*int32)(unsafe.Add(a, uint32(I+e)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = J
	w = 16
	K = *(*int32)(unsafe.Add(a, uint32(h+u)))
	L = *(*int32)(unsafe.Add(a, uint32(K+e)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = L
	N = *(*int32)(unsafe.Add(a, uint32(h+v)))
	O = *(*int32)(unsafe.Add(a, uint32(N+e)))
	*(*int32)(unsafe.Add(a, uint32(g+20))) = O
	k = t + e
	if b&2147483644 != k {
		f = f + w
		t = k
		goto g
	}
	if p == 0 {
		goto b
	}
	x = k
f:
	y = x << 2
	l = y + c + 8
	n = r + y
	z = p
h:
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 4
	Q = *(*int32)(unsafe.Add(a, uint32(P+o)))
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	A = z + -1
	if A != 0 {
		l = l + o
		n = n + o
		z = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	i = 0
j:
	if !(uint32(i) < 4294967284) {
		E = Fn4137(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn4698(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4137(m)
	a = m.M
	c = 0
	goto a
i:
	i = b<<2 + -4
	goto j
k:
	if j == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), j)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, ar, b, A, B, C, o, D, p, E, F, h, l, as, c int32
	var G, H, I, q, J, r, K, at, L, N, O, s, P, t, Q, au int32
	var R, S, T, av, aw, U, e, V, W, u, X, v, Y, Z, i, n int32
	var ax, d, aa, ab, ac, w, ad, x, ae, ay, af, ag, ah, y, ai, z int32
	var aj, az, ak, al, am, aA, aB, an, f, ao, ap, aC, aD, aq, j int32
	if l0 == 0 {
		goto a
	}
	g = l0
	k = l1
m:
	if k != 1 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	switch ar + -23 {
	case 0, 1, 3:
		goto a
	default:
		j = g
	case 4:
		C = g
		goto g
	case 5:
		W = g
		goto h
	}
d:
	return j
a:
	j = 0
	goto d
o:
	if k != 2 {
		j = b
		goto d
	}
	ap = 8
	aC = *(*int32)(unsafe.Add(a, uint32(b+ap)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC+ap)))
	if aD != 9 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if aq != 0 {
		g = aq
		k = 2
		goto m
	}
	goto a
h:
	u = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if u == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	if X < 1 {
		goto a
	}
	v = u + 8
	Y = X
p:
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if Z == 0 {
		goto b
	}
	i = Z
	n = k
q:
	if n != 1 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	switch ax + -23 {
	case 0, 1, 3:
		goto b
	default:
		f = i
	case 4:
		ac = i
		goto i
	case 5:
		ah = i
		goto j
	}
e:
	if f != 0 {
		j = f
		goto d
	}
	ao = Y + -1
	if ao == 0 {
		goto a
	}
	v = v + 4
	Y = ao
	goto p
g:
	o = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if o == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if D < 1 {
		goto a
	}
	p = o + 8
	E = D
s:
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if F == 0 {
		goto c
	}
	h = F
	l = k
t:
	if l != 1 {
		goto u
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	switch as + -23 {
	case 0, 1, 3:
		goto c
	default:
		e = h
	case 4:
		I = h
		goto k
	case 5:
		O = h
		goto l
	}
f:
	if e != 0 {
		j = e
		goto d
	}
	V = E + -1
	if V == 0 {
		goto a
	}
	p = p + 4
	E = V
	goto s
n:
	b = g
v:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A != 25 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B == 0 {
		goto a
	}
	b = B
	goto v
w:
	switch A + -16 {
	case 0:
		goto o
	default:
		j = b
		goto d
	case 7, 8, 10:
		goto a
	case 11:
		C = b
		goto g
	case 12:
		W = b
		goto h
	}
c:
	e = 0
	goto f
x:
	if l != 2 {
		e = c
		goto f
	}
	T = 8
	av = *(*int32)(unsafe.Add(a, uint32(c+T)))
	aw = *(*int32)(unsafe.Add(a, uint32(av+T)))
	if aw != 9 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if U != 0 {
		h = U
		l = 2
		goto t
	}
	goto c
l:
	s = *(*int32)(unsafe.Add(a, uint32(O+4)))
	if s == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	if P < 1 {
		goto c
	}
	t = s + 8
	Q = P
y:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	R = Fn145(m, au, l)
	a = m.M
	if R != 0 {
		e = R
		goto f
	}
	S = Q + -1
	if S == 0 {
		goto c
	}
	t = t + 4
	Q = S
	goto y
k:
	q = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if q == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(q)))
	if J < 1 {
		goto c
	}
	r = q + 8
	K = J
z:
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	L = Fn145(m, at, l)
	a = m.M
	if L != 0 {
		e = L
		goto f
	}
	N = K + -1
	if N == 0 {
		goto c
	}
	r = r + 4
	K = N
	goto z
u:
	c = h
A:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 25 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if H == 0 {
		goto c
	}
	c = H
	goto A
B:
	switch G + -16 {
	case 0:
		goto x
	default:
		e = c
		goto f
	case 7, 8, 10:
		goto c
	case 11:
		I = c
		goto k
	case 12:
		O = c
		goto l
	}
b:
	f = 0
	goto e
C:
	if n != 2 {
		f = d
		goto e
	}
	am = 8
	aA = *(*int32)(unsafe.Add(a, uint32(d+am)))
	aB = *(*int32)(unsafe.Add(a, uint32(aA+am)))
	if aB != 9 {
		goto b
	}
	an = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if an != 0 {
		i = an
		n = 2
		goto q
	}
	goto b
j:
	y = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	if y == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai < 1 {
		goto b
	}
	z = y + 8
	aj = ai
D:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	ak = Fn145(m, az, n)
	a = m.M
	if ak != 0 {
		f = ak
		goto e
	}
	al = aj + -1
	if al == 0 {
		goto b
	}
	z = z + 4
	aj = al
	goto D
i:
	w = *(*int32)(unsafe.Add(a, uint32(ac+4)))
	if w == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if ad < 1 {
		goto b
	}
	x = w + 8
	ae = ad
E:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	af = Fn145(m, ay, n)
	a = m.M
	if af != 0 {
		f = af
		goto e
	}
	ag = ae + -1
	if ag == 0 {
		goto b
	}
	x = x + 4
	ae = ag
	goto E
r:
	d = i
F:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if aa != 25 {
		goto G
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if ab == 0 {
		goto b
	}
	d = ab
	goto F
G:
	switch aa + -16 {
	case 0:
		goto C
	default:
		f = d
		goto e
	case 7, 8, 10:
		goto b
	case 11:
		ac = d
		goto i
	case 12:
		ah = d
		goto j
	}
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, l, n, d, b, o, p, q, r, e, f, g, h, c, i, j int32
	_, _ = l, q
	if l0 == 0 {
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, k, 16913812)
		a = m.M
		return -1
	}
	if l5 == 0 {
		goto a
	}
	if l5 == 512 {
		goto c
	}
	if l5 != 256 {
		goto d
	}
c:
	l = 0
	n = m.G0
	d = 16
	b = n - d
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 785
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn4108(m, o, p, 16879944, b)
	a = m.M
	m.G0 = b + d
	return -1
a:
	if l1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l4
	f = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = l1
	g = l0 + 12
	h = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = h
	c = 24
	*(*int32)(unsafe.Add(a, uint32(l0+c))) = l5 << 29 >> 31 & 16993976
	if l5&c == c {
		goto e
	}
	i = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = i
	j = 28
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = l5 << (uint(j) % 32) >> 31 & f
	return 0
d:
	if l4 != 1 {
		goto a
	}
	if l5&1 == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, r, 17015453)
	a = m.M
	return -1
e:
	i = g
	goto f
}
func Fn598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, i, j, k, v, w, g, x, y, e, l, z, A, f, c int32
	var n, o, p, B, q, r, d, s, t, h int32
	u = m.G0
	b = u - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if k == 0 {
		goto b
	}
	v = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	h = v
c:
	m.G0 = b + 16
	return h
b:
	if l1 == 20198636 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	w = Fn873(m, 20298684, b+8, -2147483646, 0)
	a = m.M
	e = w
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		h = 1
		goto c
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = Fn4122(m, z)
	a = m.M
	if A == l {
		goto f
	}
	f = Fn4125(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f+36)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = c
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		d = c
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	s = 0
h:
	if s != 0 {
		goto i
	}
	t = l
j:
	h = t
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(i+112)))
	if g == 0 {
		goto k
	}
	if g != 50 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	x = Fn873(m, 20298684, b+8, -2147483646, 0)
	a = m.M
	e = x
	goto d
l:
	y = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = y
	goto d
f:
	B = Fn4117(m)
	a = m.M
	if B != 0 {
		s = -1
		goto h
	}
	q = 20198636
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < r {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = r + 1
	d = q
	goto a
i:
	t = -1
	goto j
}
func Fn599(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, i, j, k, v, w, g, x, y, e, l, z, A, f, c int32
	var n, o, p, B, q, r, d, s, t, h int32
	u = m.G0
	b = u - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if j == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if k == 0 {
		goto b
	}
	v = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l1, l2, l0)
	a = m.M
	h = v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	m.G0 = b + 16
	return
b:
	if l2 == 20198636 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	w = Fn873(m, 20298684, b+8, -2147483646, 0)
	a = m.M
	e = w
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		h = 1
		goto c
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = Fn4122(m, z)
	a = m.M
	if A == l {
		goto f
	}
	f = Fn4125(m)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f+36)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
g:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		d = c
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		d = c
		goto a
	}
	Fn2144(m, f)
	a = m.M
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	s = 0
h:
	if s != 0 {
		goto i
	}
	t = l
j:
	h = t
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(i+112)))
	if g == 0 {
		goto k
	}
	if g != 50 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20198636
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	x = Fn873(m, 20298684, b+8, -2147483646, 0)
	a = m.M
	e = x
	goto d
l:
	y = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	e = y
	goto d
f:
	B = Fn4117(m)
	a = m.M
	if B != 0 {
		s = -1
		goto h
	}
	q = 20198636
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < r {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = r + 1
	d = q
	goto a
i:
	t = -1
	goto j
}
func Fn621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, u, v, i, w, x, d, f, y, z, j, g, b, c, k, l int32
	var A, B, n, C, o, D, p, E, q, F, r, G, s, H, e, I int32
	var J, K, L, t, N, O, P int32
	_ = x
	h = 8
	u = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	v = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	if u != v {
		i = 0
		w = *(*int32)(unsafe.Add(a, _consts[5]))
		x = Fn4103(m, w, 16898877, i)
		a = m.M
		return i
	}
	d = Fn743(m, 256, 0)
	a = m.M
	if d == 0 {
		return 0
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+256)))
	if f == 0 {
		j = d
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+264)))
	if y == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(f+20)))
	g = z
c:
	b = 7
d:
	c = g + b
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	k = -1
	l = -7
	A = b + l
	B = b + k
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(B)
	n = -2
	C = b + n
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(C)
	o = -3
	D = b + o
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(D)
	p = -4
	E = b + p
	*(*uint8)(unsafe.Add(a, uint32(c+p))) = uint8(E)
	q = -5
	F = b + q
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(F)
	r = -6
	G = b + r
	*(*uint8)(unsafe.Add(a, uint32(c+r))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(A)
	if base.B2i32(b == 255) == 0 {
		b = b + 8
		goto d
	}
	s = l0 + 8
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if H < 1 {
		goto e
	}
	e = 0
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+e))))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+e))))
	*(*uint8)(unsafe.Add(a, uint32(g+J))) = uint8(L)
	t = e + 1
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < N {
		e = t
		goto f
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(d+260)))
	P = Fn744(m, d, O)
	a = m.M
	return P
a:
	g = j
	goto c
b:
	j = f + 16
	goto a
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, ag, g, x, ah, ai, y, z, aj, q, A, B, o, C, ak, b int32
	var al, am, an, ao, D, E, F, G, H, h, i, I, J, K, d, L int32
	var N, r, ap, O, p, P, s, Q, aq, R, ar, c, as, at, au, av int32
	var S, T, U, V, W, j, k, X, Y, Z, e, aa, ab, t, aw, ac int32
	var u, v, ax, ay, ad, az, ae, aA, aB, aC, aD, aE, aF, af, f int32
	var l, n int64
	_ = aF
	w = 0
	ag = m.G0
	g = ag - 16
	m.G0 = g
	x = 4
	ah = *(*int32)(unsafe.Add(a, uint32(l3+x)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&x == w {
		goto h
	}
	y = 20150632
	z = l3 + 8
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if aj < 1 {
		f = y
		goto a
	}
	q = l3 + 16
	A = 0
	B = w
i:
	o = *(*int32)(unsafe.Add(a, uint32(q)))
	C = 0
	ak = m.G0
	b = ak - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = C
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	al = *(*int32)(unsafe.Add(a, uint32(o+4)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&8 == C {
		goto j
	}
	D = o + 8
	E = o + 16
k:
	if l1 < l5 {
		h = l1
		goto d
	}
	if l5 <= -1 {
		goto l
	}
	h = l5
d:
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	I = l4 + l1
	J = 0
	if J < I {
		goto m
	}
	K = J
n:
	if l4 < 0 {
		goto o
	}
	d = l4
p:
	if -1 < l6 {
		goto q
	}
	if d <= l1-i {
		r = d
		goto e
	}
b:
	O = 0
r:
	Fn515(m, b)
	a = m.M
	p = O
s:
	m.G0 = b + 48
	if p != 0 {
		goto t
	}
	P = B
u:
	if -1 < p {
		goto v
	}
	s = 0
w:
	if p != 0 {
		goto x
	}
	Q = A + 1
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	if aq <= Q {
		f = y
		goto a
	}
	q = q + 4
	A = Q
	B = s
	goto i
a:
	m.G0 = g + 16
	return f
h:
	R = 0
	ar = m.G0
	c = ar - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = R
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(c))) = n
	as = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&8 == R {
		goto y
	}
	S = l3 + 8
	T = l3 + 16
z:
	if l1 < l5 {
		j = l1
		goto f
	}
	if l5 <= -1 {
		goto A
	}
	j = l5
f:
	k = *(*int32)(unsafe.Add(a, uint32(S)))
	X = l4 + l1
	Y = 0
	if Y < X {
		goto B
	}
	Z = Y
C:
	if l4 < 0 {
		goto D
	}
	e = l4
E:
	if -1 < l6 {
		goto F
	}
	if e <= l1-k {
		t = e
		goto g
	}
c:
	ac = 0
G:
	Fn515(m, c)
	a = m.M
	u = ac
H:
	m.G0 = c + 48
	if u != -1 {
		goto I
	}
	v = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if ad == v {
		ae = v
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = az
J:
	aA = Fn4118(m, ae, ax)
	a = m.M
	if aA == 0 {
		f = v
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aC
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[6]))
	aF = Fn4103(m, aE, 16857551, g)
	a = m.M
	f = aD
	goto a
x:
	f = s
	goto a
j:
	an = Fn516(m, o, b, 0)
	a = m.M
	if an != 0 {
		p = -1
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)))
	D = b + 8
	E = ao
	goto k
l:
	F = l5 + l1
	G = 0
	if G < F {
		goto K
	}
	H = G
L:
	h = H
	goto d
K:
	H = F
	goto L
m:
	K = I
	goto n
o:
	d = K
	goto p
e:
	if h-r < i {
		goto b
	}
	ap = Fn12675(m, l0+r, E, i)
	a = m.M
	if ap != 0 {
		goto b
	}
	O = 1
	goto r
q:
	if l1 < d {
		goto b
	}
	if h-d < i {
		goto b
	}
	L = h - i
	if d < L {
		goto M
	}
	N = d
N:
	r = N
	goto e
M:
	N = L
	goto N
t:
	P = 20150616
	goto u
v:
	s = P
	goto w
I:
	if u != 0 {
		goto O
	}
	af = 20150632
P:
	f = af
	goto a
y:
	au = Fn516(m, l3, c, 0)
	a = m.M
	if au != 0 {
		u = -1
		goto H
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	S = c + 8
	T = av
	goto z
A:
	U = l5 + l1
	V = 0
	if V < U {
		goto Q
	}
	W = V
R:
	j = W
	goto f
Q:
	W = U
	goto R
B:
	Z = X
	goto C
D:
	e = Z
	goto E
g:
	if j-t < k {
		goto c
	}
	aw = Fn12675(m, l0+t, T, k)
	a = m.M
	if aw != 0 {
		goto c
	}
	ac = 1
	goto G
F:
	if l1 < e {
		goto c
	}
	if j-e < k {
		goto c
	}
	aa = j - k
	if e < aa {
		goto S
	}
	ab = e
T:
	t = ab
	goto g
S:
	ab = aa
	goto T
O:
	af = 20150616
	goto P
}
func Fn652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, l, f, n, g, o, p, q, r, s, e, h, t, u int32
	var v, i, w, x, j, d int32
	_ = s
	c = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	l = Fn516(m, l1, b+20, c)
	a = m.M
	if l == c {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if e <= 2147483630-h {
			v = Fn644(m, l0, h+e)
			a = m.M
			if -1 < v {
				i = *(*int32)(unsafe.Add(a, uint32(b)+28))
				if i == 0 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					x = *(*int32)(unsafe.Add(a, uint32(b)+20))
					base.MemoryCopy(m, w+e, x, i)
				}
				Fn515(m, b+20)
				a = m.M
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				if 1073741823 < j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
				}
				d = l0
			} else {
				Fn515(m, b+20)
				a = m.M
				d = c
			}
		} else {
			Fn515(m, b+20)
			a = m.M
			t = *(*int32)(unsafe.Add(a, _consts[0]))
			u = Fn1132(m, t)
			a = m.M
			d = u
		}
	} else {
		f = 4
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		g = 12
		o = *(*int32)(unsafe.Add(a, uint32(n+g)))
		p = *(*int32)(unsafe.Add(a, uint32(l1+f)))
		q = *(*int32)(unsafe.Add(a, uint32(p+g)))
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		s = Fn4103(m, r, 16856033, b)
		a = m.M
		d = c
	}
	m.G0 = b + 64
	return d
}
func Fn659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, j, d, z, A, B, b, C, D, c, k, E, F, G, H, e int32
	var p, I, q, r, s, f, t, u, v, g, w, J, l, K, h, x int32
	var i, y, n int32
	o = 0
	if o < l1 {
		goto g
	}
	j = o
h:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < 1 {
		goto d
	}
	z = base.I32_div_u_s(int32(2147483630), j)
	if d <= z {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = Fn1132(m, A)
	a = m.M
	return B
g:
	j = l1
	goto h
d:
	b = d * j
	if !(-1 < b) {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, D, 16907705)
		a = m.M
		return C
	}
	c = Fn2147(m, 20152128)
	a = m.M
	if c == 0 {
		return 0
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c+24))) = k
	if -1 < b {
		goto i
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, F, 16907759)
	a = m.M
	f = E
b:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = f
	if f != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		n = k
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		n = k
		goto c
	}
	Fn2144(m, c)
	a = m.M
	return 0
i:
	if b == 0 {
		f = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, H, 16928966)
		a = m.M
		f = G
		goto b
	}
	e = Fn2372(m, b+17)
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	p = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = p + 1
l:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b+16))) = uint8(I)
	r = e
m:
	s = r
n:
	f = s
	goto b
k:
	q = Fn4137(m)
	a = m.M
	if q != 0 {
		r = q
		goto m
	}
	s = 0
	goto n
c:
	return n
j:
	v = 16
	g = f + v
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
	*(*int32)(unsafe.Add(a, uint32(c+v))) = g
	w = 8
	J = *(*int32)(unsafe.Add(a, uint32(f+w)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = J
	*(*int32)(unsafe.Add(a, uint32(c+w))) = b
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if d != 1 {
		goto o
	}
	if b == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	base.MemoryFill(m, g, K, b)
e:
	n = c
	goto c
a:
	goto e
o:
	if l == g {
		goto f
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, g, l, d)
f:
	if b <= d {
		goto a
	}
	h = d
p:
	x = b - h
	if h < x {
		goto q
	}
	i = x
r:
	if i == 0 {
		goto s
	}
	base.MemoryCopy(m, g+h, g, i)
s:
	y = i + h
	if y < b {
		h = y
		goto p
	}
	goto a
q:
	i = h
	goto r
}
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, j, h, k, l, i, n, b, c, o, D, p, E, q, F, r int32
	var G, s, H, t, I, u, J, v, d, K, w, x, y, z, e, f int32
	var A, L, N, B, C int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = 2
	h = base.I32_div_s(g, j)
	if g < j {
		goto a
	}
	k = 3
	l = h & k
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = i + g
	if uint32(h+-1) < uint32(k) {
		y = i
		z = n
		goto b
	}
	b = i
	c = n
	o = h & 1073741820
c:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	p = c + -1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(D)
	q = b + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	r = c + -2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(G)
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(F)
	s = b + 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = c + -3
	I = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(H)
	u = b + 3
	J = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = -4
	d = c + v
	K = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(J)
	w = b + 4
	x = o + v
	if x != 0 {
		b = w
		c = d
		o = x
		goto c
	}
	if l == 0 {
		goto a
	}
	y = w
	z = d
b:
	e = y
	f = z + -1
	A = l
d:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(L)
	B = -1
	C = A + B
	if C != 0 {
		e = e + 1
		f = f + B
		A = C
		goto d
	}
a:
	return 20198636
}
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, b, e, l, n, f, c, d int32
	if !(-1 < l1) {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, h, 16907759)
		a = m.M
		return g
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 1 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return i*24 + 20268852
	}
b:
	if l1 == 0 {
		return 20268832
	}
	if !(uint32(l1) < 2147483631) {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, k, 16928966)
		a = m.M
		return j
	}
	b = Fn2372(m, l1+17)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
	e = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = e + 1
d:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(b+l1+16))) = uint8(l)
	c = b
e:
	if l0 == 0 {
		d = c
		goto a
	}
	if l1 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c+16, l0, l1)
	return c
a:
	return d
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn1132(m, n)
	a = m.M
	if f != 0 {
		c = f
		goto e
	}
	d = 0
	goto a
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, j, H, k, c, s, l, n, t, d, I, b, J, K, L, e int32
	var N, u, v, w, x, O, o, p, y, P, f, z, A, Q, B, g int32
	var C, D, q, R, E, S, F, h, i, T, U, r int32
	G = m.G0
	j = G - 16
	m.G0 = j
	if l3 == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	k = H + l2
c:
	c = 0
	s = Fn4244(m, l1, l2, c, l3, 20154904, c, 2, c, c, j+8)
	a = m.M
	if s == c {
		r = c
		goto d
	}
	l = s
	n = k
i:
	t = 1
	if n != 0 {
		goto j
	}
	h = 0
	i = t
b:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = Fn5199(m, l0+16, T, h, i, 0)
	a = m.M
	r = U
d:
	m.G0 = j + 16
	return r
h:
	if l1 == 0 {
		k = l2
		goto c
	}
	if 3 <= uint32(l2) {
		k = l2
		goto c
	}
	l = l1
	n = l2
	goto i
j:
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 1 {
		goto k
	}
	if d != 0 {
		h = d
		i = t
		goto b
	}
k:
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	b = Fn507(m, I)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	B = -1
n:
	g = B
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if g != -1 {
		h = d
		i = g
		goto b
	}
l:
	q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if E == q {
		F = q
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = S
o:
	if F != 0 {
		r = q
		goto d
	}
	h = d
	i = -1
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&1 == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, L, 16951298)
		a = m.M
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		N = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = N * (1 - e&3)
		goto f
	}
	u = 3
	v = int32(uint32(e) >> (uint(u) % 32))
	w = e & u
	x = v<<2 + b
	O = *(*int32)(unsafe.Add(a, uint32(x+8)))
	o = O
	p = x + 4
	y = v + -1
p:
	if 3 < uint32(o) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(p)))
	f = P | o<<30
	z = y + -1
	if 0 < z {
		o = f
		p = p + -4
		y = z
		goto p
	}
	if f < 0 {
		goto q
	}
	g = f * (1 - w)
	goto f
a:
	Q = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, Q, 16803312)
	a = m.M
	goto e
q:
	if uint32(w) < 2 {
		goto a
	}
	A = -2147483648
	if f == A {
		B = A
		goto n
	}
	goto a
	goto a
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, O, f, g, n, P, c, t, h, Q, R, u, o, v, w, x int32
	var y, S, z, T, p, U, V, A, W, B, X, Y, Z, aa, q, ab int32
	var C, i, ac, ad, D, r, E, d, j, s, ae, af, F, G, H, I int32
	var ag, b, ah, l, ai, aj, ak, al, am, J, an, K, ao, ap, L, aq int32
	var ar, N, as, at, au, e int32
	_, _, _, _, _, _ = R, aa, ad, af, am, aq
	k = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l2 & 2147483647
	P = m.G0
	c = P - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	t = -1
	h = Fn2157(m, l0)
	a = m.M
	if h == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = Fn4103(m, Q, 16791827, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = t
		goto a
	}
	o = -1
	v = u + o
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		d = o
		goto a
	}
	Fn2144(m, h)
	a = m.M
	d = o
a:
	m.G0 = c + 48
	if d != 0 {
		e = k
		goto b
	}
	if n == 2 {
		goto f
	}
	j = Fn2157(m, l0)
	a = m.M
	if j == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	s = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = Fn4103(m, ae, 17029688, f)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = s
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		e = s
		goto b
	}
	Fn2144(m, j)
	a = m.M
	e = s
b:
	m.G0 = f + 16
	return e
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == y {
		goto c
	}
	S = Fn2627(m, x, y)
	a = m.M
	if S != 0 {
		goto c
	}
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == z {
		A = z
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+84)))
	A = V << 3 >> 31 & p
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = 12
	X = *(*int32)(unsafe.Add(a, uint32(W+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+B)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16997009
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aa = Fn4103(m, T, 16801503, c+32)
	a = m.M
	d = -1
	goto a
c:
	q = 0
	if l3 == q {
		d = q
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if ab == 0 {
		d = q
		goto a
	}
	C = -1
	i = Fn2157(m, l0)
	a = m.M
	if i == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = Fn4103(m, ac, 16806899, c+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = C
		goto a
	}
	r = -1
	E = D + r
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		d = r
		goto a
	}
	Fn2144(m, i)
	a = m.M
	d = r
	goto a
f:
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(H) <= uint32(f) {
		goto d
	}
	if uint32(f) < uint32(H+-16384) {
		goto d
	}
	I = 16799795
	ag = m.G0
	b = ag - 112
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(b) < uint32(ah) {
		goto h
	}
	l = g + 44
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		K = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	ak = base.I32_div_s(aj-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = Fn4108(m, g, al, 16857192, b+16)
	a = m.M
	J = -1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + J
	K = J
i:
	m.G0 = b + 112
	if K != 0 {
		e = k
		goto b
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if N == 0 {
		e = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	au = m.T0[N].(func(*base.Module, int32, int32) int32)(m, as, at)
	a = m.M
	e = au
	goto b
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	ap = base.I32_div_s(ao-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	L = b + 32
	aq = Fn12657(m, L, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1117(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto e
	}
	h = f
f:
	if h != e {
		goto g
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16863775
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn4103(m, v, 16976946, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905009
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4103(m, y, 16797031, b)
	a = m.M
	d = x
	goto a
b:
	k = j
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o < 1 {
		j = n
		goto b
	}
	i = g + 16
	p = o
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == e {
		goto j
	}
	q = p + -1
	if q == 0 {
		j = n
		goto b
	}
	i = i + 4
	p = q
	goto i
k:
	j = base.B2i32(e == 20217688)
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if l != 0 {
		h = l
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16905009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16902900
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		E = Fn4103(m, D, 16859100, b+16)
		a = m.M
		d = C
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	d = c
	goto a
}
func Fn1118(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto e
	}
	h = f
f:
	if h != e {
		goto g
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16863807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn4103(m, v, 16976946, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16905009
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4103(m, y, 16797031, b)
	a = m.M
	d = x
	goto a
b:
	k = j
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o < 1 {
		j = n
		goto b
	}
	i = g + 16
	p = o
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == e {
		goto j
	}
	q = p + -1
	if q == 0 {
		j = n
		goto b
	}
	i = i + 4
	p = q
	goto i
k:
	j = base.B2i32(e == 20217688)
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if l != 0 {
		h = l
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16905009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16902900
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		E = Fn4103(m, D, 16859100, b+16)
		a = m.M
		d = C
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	d = c
	goto a
}
func Fn1119(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	if f == e {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto e
	}
	h = f
f:
	if h != e {
		goto g
	}
	k = 1
d:
	if k != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16863807
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	w = Fn4103(m, v, 16976946, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16801820
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4103(m, y, 16797031, b)
	a = m.M
	d = x
	goto a
b:
	k = j
	goto d
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if o < 1 {
		j = n
		goto b
	}
	i = g + 16
	p = o
i:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t == e {
		goto j
	}
	q = p + -1
	if q == 0 {
		j = n
		goto b
	}
	i = i + 4
	p = q
	goto i
k:
	j = base.B2i32(e == 20217688)
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if l != 0 {
		h = l
		goto f
	}
	goto k
j:
	k = 1
	goto d
h:
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&8 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16801820
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16841824
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		E = Fn4103(m, D, 16859100, b+16)
		a = m.M
		d = C
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	d = c
	goto a
}
func Fn1132(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, v, w, b, c, g, x, y, z, h, i, j, k, e, l int32
	var A, n, B, o, p, f, q, d, r, s, C, D int32
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v == t {
		C = *(*int32)(unsafe.Add(a, _consts[12]))
		D = Fn12625(m, C)
		a = m.M
		Fn4723(m, D, 1, 16782654, 16796668, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		w = 0
		b = *(*int32)(unsafe.Add(a, _consts[13]))
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
		if c == w {
			o = b + 114812
			p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
			if 1073741823 < p {
				f = o
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15]))) = p + 1
				f = o
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c+12))) = 20309452
			g = c + 8
			x = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14]))) = x
			y = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16]))) = z + -1
			Fn2197(m, c)
			a = m.M
			h = *(*int32)(unsafe.Add(a, _consts[13]))
			i = *(*int32)(unsafe.Add(a, uint32(h+3836)))
			j = i + 4
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			e = c + -8
			*(*int32)(unsafe.Add(a, uint32(k))) = e
			l = c + -4
			A = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = k | A&3
			n = h + 3824
			B = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = i
			*(*int32)(unsafe.Add(a, uint32(j))) = e
			f = c
		}
		q = l0 + 88
		d = *(*int32)(unsafe.Add(a, uint32(q)))
		*(*int32)(unsafe.Add(a, uint32(q))) = f
		if d == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = s
				if s != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
		return 0
	}
}
func Fn1205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, ai, aj, ak, al, s, k, B, C, D, E, t, F, am, G, an int32
	var H, I, ao, l, n, ap, aq, J, d, K, L, N, O, P, u, Q int32
	var ar, R, as, S, b, f, o, at, g, T, au, v, av, aw, ax, w int32
	var U, V, ay, i, x, W, X, p, Y, Z, q, az, h, aa, aA, y int32
	var aB, aC, aD, z, ab, ac, aE, j, A, ad, ae, r, af, ag, ah, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if ai != 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aj == 0 {
		goto h
	}
g:
	if c == 0 {
		goto i
	}
	if c == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&32 != 0 {
		goto k
	}
j:
	Fn4147(m, 16960634, 4552)
	a = m.M
	I = 0
l:
	b = I
m:
	f = 0
	if b == f {
		e = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if o == 0 {
		goto d
	}
	at = m.G0
	g = at - 16
	m.G0 = g
	T = Fn3052(m, 16922543)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = T
	if T != 0 {
		goto n
	}
	p = -1
b:
	m.G0 = g + 16
	if -1 < p {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		e = f
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		e = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
h:
	if c != 0 {
		goto o
	}
	return 20198636
i:
	ao = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if n == ao {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17]))) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[18]))) = aq + -1
	Fn2197(m, n)
	a = m.M
	d = n
q:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[13]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	u = d + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = u
	Q = d + -4
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ar&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = K
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = K
	R = L + 3824
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	S = d
r:
	b = S
	goto m
k:
	s = 0
	k = Fn1844(m, c, s)
	a = m.M
	if k == s {
		H = s
		goto s
	}
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	t = k + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	F = k + -4
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | am&3
	G = B + 3824
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = an + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	H = k
s:
	I = H
	goto l
p:
	J = Fn4220(m, 20190240)
	a = m.M
	if J != 0 {
		d = J
		goto q
	}
	Fn1777(m, 20193444)
	a = m.M
	S = 0
	goto r
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != 0 {
		goto t
	}
	return b
n:
	au = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn3054(m, au, g+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if av&32 != 0 {
		goto u
	}
	if v == 20193232 {
		goto v
	}
	aw = Fn2627(m, v, 20193232)
	a = m.M
	if aw == 0 {
		goto w
	}
v:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ax, 16792923)
	a = m.M
	i = -1
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)+12))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		p = i
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = X
	if X != 0 {
		p = i
		goto b
	}
	Fn2144(m, x)
	a = m.M
	p = i
	goto b
u:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < U {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = U + 1
x:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
y:
	ay = Fn1792(m, b, w, o)
	a = m.M
	i = ay
	goto e
w:
	Fn4147(m, 16960634, 2799)
	a = m.M
	i = -1
	goto e
t:
	az = m.G0
	h = az - 16
	m.G0 = h
	aa = Fn3052(m, 16838803)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aa
	if aa != 0 {
		goto z
	}
	r = -1
c:
	m.G0 = h + 16
	if !(r <= -1) {
		return b
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < af {
		e = f
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	if ag != 0 {
		e = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
z:
	aA = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn3054(m, aA, h+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if aB&32 != 0 {
		goto A
	}
	if y == 20193232 {
		goto B
	}
	aC = Fn2627(m, y, 20193232)
	a = m.M
	if aC == 0 {
		goto C
	}
B:
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aD, 16792923)
	a = m.M
	j = -1
f:
	A = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ad {
		r = j
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ae
	if ae != 0 {
		r = j
		goto c
	}
	Fn2144(m, A)
	a = m.M
	r = j
	goto c
A:
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + 1
D:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
E:
	aE = Fn1792(m, b, z, q)
	a = m.M
	j = aE
	goto f
C:
	Fn4147(m, 16960634, 2799)
	a = m.M
	j = -1
	goto f
o:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
	e = c
	goto a
}
func Fn1239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, G, i, d, p, H, b, q, r, j, g, s, I, h, c int32
	var t, J, K, u, v, w, x, k, y, L, z, e, A, B, l, C int32
	var N, D, E, F, f int32
	n = l0 + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		d = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = Fn1218(m, G)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	if i != 0 {
		d = i
		goto d
	}
	return 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn1220(m, l0, H, d, l1)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	j = 0
	if b == j {
		f = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	c = Fn2625(m, 20179100, s)
	a = m.M
	if c == s {
		goto b
	}
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(b+t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&t != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = b
	u = Fn2572(m, 1, h)
	a = m.M
	if u != 0 {
		k = u
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	e = 0
i:
	m.G0 = h + 16
	if e != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		f = j
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	l = 0
	if B == l {
		F = l
		goto f
	}
	f = l
a:
	return f
f:
	Fn2144(m, b)
	a = m.M
	f = F
	goto a
j:
	C = 24
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+C))))
	*(*uint8)(unsafe.Add(a, uint32(e+C))) = uint8(N)
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D <= 1073741823 {
		goto k
	}
	return e
c:
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 1
l:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	*(*int32)(unsafe.Add(a, uint32(c+8))) = g
	L = Fn853(m, g)
	a = m.M
	if L != 0 {
		goto m
	}
	z = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = z
	e = c
	goto i
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		k = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	k = b
	goto c
m:
	z = 460
	goto n
k:
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		f = e
		goto a
	}
	F = e
	goto f
}
func Fn1247(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, z, A, B, i, C, D, E, F, b, l, G, c, f, n, o int32
	var H, I, J, j, p, q, d, K, r, L, N, O, P, s, t, Q int32
	var R, u, S, v, w, g, h, x, y, e int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	switch k + -4 {
	case 0:
		goto e
	case 1:
		e = 0
		goto a
	default:
	}
	if 2 < uint32((k+-1)&255) {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, A, 16921373)
	a = m.M
	return -1
a:
	return e
e:
	z = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, z, 16921304)
	a = m.M
	return -1
f:
	B = 5
	*(*uint8)(unsafe.Add(a, uint32(l0+35))) = uint8(B)
	i = l0 + 36
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C&-2+24))))
	if D&128 == 0 {
		goto g
	}
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	l = 1
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	c = Fn3430(m, G, 20283736, l)
	a = m.M
	if c == E {
		d = l
		goto b
	}
	f = Fn862(m, c, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	if f != 0 {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[20]))
	J = Fn4122(m, I)
	a = m.M
	d = base.B2i32(J == H)
b:
	K = Fn4117(m)
	a = m.M
	if K == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn4119(m, 16982927, b+32)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	r = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, _consts[20]))
	O = Fn3428(m, l0, N, b, 16949110, b+r)
	a = m.M
	if -1 < O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn4119(m, 16982927, b)
	a = m.M
d:
	m.G0 = b + 48
g:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = s + 64
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if Q != i {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	*(*int32)(unsafe.Add(a, uint32(t))) = R
	u = s + 68
	S = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = S + 1
j:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = v
	Fn4188(m, i)
	a = m.M
	w = l0 + 20
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	if g == v {
		e = P
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		e = h
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		e = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	e = h
	goto a
h:
	j = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		d = j
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		d = j
		goto b
	}
	Fn2144(m, f)
	a = m.M
	d = j
	goto b
}
func Fn1267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, j, d, y, z, A, B, k, C, D, E, F, l, n, e, G int32
	var H, c, I, J, K, o, L, N, g, p, q, b, r, O, P, Q int32
	var R, S, T, U, V, W, s, t, X, Y, h, u, v, w, i, f int32
	x = m.G0
	j = 16
	d = x - j
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	switch y {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = l1
	e = z
g:
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(e+34))) = uint8(G)
	H = Fn1254(m, e, n, d+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != 0 {
		b = c
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if I != 20180992 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4114(m, J)
	a = m.M
b:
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
	b = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto j
	}
	O = Fn4117(m)
	a = m.M
	if O != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	Fn4114(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	R = Fn4122(m, Q)
	a = m.M
	if R != 0 {
		goto l
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[22]))
	U = Fn4122(m, T)
	a = m.M
	if U == S {
		goto a
	}
l:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(r+33))) = uint8(V)
a:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(r+34))) = uint8(w)
	i = w
m:
	if i != 0 {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	f = 0
c:
	m.G0 = d + 16
	return f
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(k+34))))
	if C == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, E, 16903832)
	a = m.M
	f = D
	goto c
f:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, B, 17039950)
	a = m.M
	f = A
	goto c
n:
	if l1 == 0 {
		goto o
	}
	if l1 != 20198636 {
		l = l1
		goto p
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = F
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
	n = l
	e = k
	goto g
i:
	if c == 20198636 {
		K = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4114(m, K)
		a = m.M
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto q
	}
	L = Fn849(m, o)
	a = m.M
	g = L
r:
	if g == 0 {
		goto b
	}
	Fn4105(m, g)
	a = m.M
	goto b
q:
	N = Fn862(m, o, c)
	a = m.M
	g = N
	goto r
j:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W != 20181508 {
		i = b
		goto m
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t != 0 {
		goto s
	}
	X = Fn849(m, s)
	a = m.M
	h = X
t:
	if h == 0 {
		goto u
	}
	Fn4105(m, h)
	a = m.M
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
s:
	Y = Fn862(m, s, t)
	a = m.M
	h = Y
	goto t
}
func Fn1554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, d, r, s, L, t, N, u, g, O, P, e, c, Q, v, w int32
	var R, S, k, x, i, T, l, y, z, n, A, U, V, W, B, C int32
	var X, o, j, D, Y, b, p, E, Z, aa, ab, F, ac, h, G, ad int32
	var ae, q, H, f, af, ag, I, J int32
	_ = ag
	K = m.G0
	d = K - 32
	m.G0 = d
	r = Fn2161(m, l0, l1, 0, 1)
	a = m.M
	if r != 0 {
		goto b
	}
	s = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if t == s {
		u = s
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = N
g:
	if u != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	O = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if O != 20187136 {
		goto h
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Q != 20187136 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+788)))
	if uint32(w) <= uint32(e) {
		k = c
		goto d
	}
	if uint32(e) < uint32(w+-16384) {
		k = c
		goto d
	}
	R = Fn3723(m, v, 16789235)
	a = m.M
	if R != 0 {
		b = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = S
d:
	x = 0
	i = Fn1545(m, k)
	a = m.M
	if i == x {
		b = x
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	l = Fn3070(m, 16970236, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		b = l
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		b = l
		goto a
	}
	Fn2144(m, i)
	a = m.M
	b = l
a:
	m.G0 = e + 16
	if b != 0 {
		f = b
		goto c
	}
b:
	m.G0 = d + 32
	return r
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	af = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = Fn4103(m, af, 16980068, d)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p == 0 {
		goto e
	}
	E = 4
	Z = *(*int32)(unsafe.Add(a, uint32(p+E)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&E == 0 {
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ab < 1 {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
	F = d + 16
	ac = m.G0
	h = ac - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = F
	G = h + 12
	Fn2994(m, G)
	a = m.M
	ad = Fn3065(m, G, 17019303, F)
	a = m.M
	if -1 < ad {
		goto k
	}
	Fn2998(m, h+12)
	a = m.M
	q = 0
l:
	m.G0 = h + 48
	if q != 0 {
		f = q
		goto c
	}
	goto b
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n == 0 {
		goto f
	}
	A = 4
	U = *(*int32)(unsafe.Add(a, uint32(n+A)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&A == 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if W < 1 {
		goto f
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B <= 1073741823 {
		goto n
	}
	b = c
	goto a
f:
	C = 0
	X = *(*int32)(unsafe.Add(a, uint32(c+8)))
	o = Fn3159(m, c, 46, C, X, 1)
	a = m.M
	if o == -2 {
		b = C
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if -1 < o {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	b = j
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = B + 1
	b = c
	goto a
o:
	Y = Fn3181(m, j, 0, o)
	a = m.M
	b = Y
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		f = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = H + 1
	f = g
	goto c
k:
	ae = Fn3011(m, h+12)
	a = m.M
	q = ae
	goto l
}
func Fn1566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, b, g, h, i, e, j, p, k, q, r, l, n, o, s int32
	var f int32
	_ = r
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = d + 1
	if c < b {
		goto a
	}
	if c < 33 {
		goto d
	}
	if b < c>>1 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
b:
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(s+d<<2))) = l1
	f = 0
c:
	return f
a:
	g = -4
	h = (d + b>>3 + 7) & g
	if h-b < 1 {
		goto e
	}
	i = h
f:
	if b != 0 {
		goto g
	}
	e = 0
h:
	if 536870911 < uint32(e) {
		goto i
	}
	j = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn2364(m, p, e<<2)
	a = m.M
	if k != 0 {
		goto j
	}
i:
	if c <= b {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	goto b
e:
	i = d&g + 4
	goto f
g:
	e = i
	goto h
k:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = Fn1132(m, q)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		f = -1
		goto c
	}
	n = -1
	o = l + n
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	if o != 0 {
		f = n
		goto c
	}
	Fn2144(m, l1)
	a = m.M
	return -1
}
func Fn1605(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, B, C, D, i, d, E, F, G, j, e, f, H, I, k, l int32
	var g, n, o, J, K, p, q, b, r, L, c, s, t, u, v, w int32
	var h, x, N, y, O, z int32
	_, _ = C, G
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&2 == 0 {
		C = 0
		D = m.G0
		i = 16
		d = D - i
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16960581
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4055
		E = *(*int32)(unsafe.Add(a, _consts[0]))
		F = *(*int32)(unsafe.Add(a, _consts[1]))
		G = Fn4108(m, E, F, 16879944, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	if f == j {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = I + -1
	Fn2197(m, f)
	a = m.M
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
d:
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	x = c + -4
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | N&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	y = t + 3824
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = h
	z = c
e:
	return z
b:
	k = 20187952
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[25]))
	n = *(*int32)(unsafe.Add(a, _consts[26]))
	if g&4 == l {
		q = n
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[27]))
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	K = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = J + K
	q = n + p<<2 + (p+3)&-4 + 4
f:
	b = Fn4221(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = r + 1
g:
	Fn2197(m, b)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if L&4 == 0 {
		goto a
	}
	Fn1893(m, b, k)
	a = m.M
a:
	if b == 0 {
		z = j
		goto e
	}
	c = b
	goto c
}
func Fn1657(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, h, b, q, r, s, t, u, v, i, c, w, x, d, j int32
	var e, k, f, y, l, n, z, g int32
	_, _ = o, s
	if l0 != 0 {
		goto c
	}
	o = 0
	p = m.G0
	h = 16
	b = p - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 763
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn4108(m, q, r, 16879944, b)
	a = m.M
	m.G0 = b + h
a:
	g = -1
b:
	return g
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, v, 16951298)
		a = m.M
		goto a
	}
	i = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if !(uint32(i) < uint32(c&-5)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return w * (1 - c&3)
	}
	if c&3 == 2 {
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, x, 16791257)
		a = m.M
		goto a
	}
	d = int32(uint32(c) >> 3)
	j = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+8)))
	if uint32(c) < 16 {
		g = j
		goto b
	}
	e = d<<2 + l0 + 4
	k = d + -1
	f = j
d:
	if 3 < uint32(f) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y | f<<30
	n = k + -1
	if 0 < n {
		e = e + -4
		k = n
		f = l
		goto d
	}
	g = l
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, z, 16900796)
	a = m.M
	goto a
}
func Fn1729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, K, L, N, O, l, P, Q, n, o, b, d, R, p, q int32
	var r, s, t, g, u, v, w, x, S, y, z, A, B, C, D, E int32
	var F, G, h, H int32
	var i, T, j, U, e, I, f, k int64
	_ = O
	J = m.G0
	c = J - 16
	m.G0 = c
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&1 != 0 {
		goto g
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = Fn4103(m, N, 16976927, c)
	a = m.M
	H = -1
h:
	m.G0 = c + 16
	return H
g:
	l = c + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if l0 != 0 {
		goto i
	}
	Fn4147(m, 16960771, 1748)
	a = m.M
	k = -1
d:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if S != 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = 0
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+8))) = uint8(y)
	h = y
e:
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = h
	H = 0
	goto h
i:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	n = Q & 16777216
	if n != 0 {
		b = l0
		goto f
	}
	o = Fn507(m, l0)
	a = m.M
	if o != 0 {
		b = o
		goto f
	}
	k = -1
	goto d
f:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = base.I64_extend_i32_s(R * (1 - d&3))
a:
	if n != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	k = f
	goto d
k:
	p = 3
	q = int32(uint32(d) >> (uint(p) % 32))
	r = d & p
	s = 1 - r
	t = q<<2 + b
	T = int64(*(*uint32)(unsafe.Add(a, uint32(t+8))))
	g = t + 4
	u = q + -1
	j = T
l:
	if 17179869184 <= uint64(j) {
		goto c
	}
	U = int64(*(*uint32)(unsafe.Add(a, uint32(g))))
	e = j<<30 + U
	v = u + -1
	if 0 < v {
		g = g + -4
		u = v
		j = e
		goto l
	}
	if e < 0 {
		goto m
	}
	f = e * base.I64_extend_i32_s(s)
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	f = -1
	goto a
m:
	if uint32(r) < 2 {
		goto c
	}
	I = int64(-9223372036854775807 - 1)
	if e == I {
		f = I
		goto a
	}
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 0
	z = 12
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = l0 + z
	A = 8
	B = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	C = 3
	*(*uint8)(unsafe.Add(a, uint32(l1+A))) = uint8(base.B2i32(B&C == 2))
	D = int32(uint32(B) >> (uint(C) % 32))
	E = 1
	if uint32(E) < uint32(D) {
		goto n
	}
	F = E
o:
	*(*int32)(unsafe.Add(a, uint32(l1+z))) = F
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		h = l0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
	h = l0
	goto e
n:
	F = D
	goto o
}
func Fn1749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, o, p, q, r, s, t, e, f, g, u, h int32
	var v, w, i, x, j, y, z, A, B, b int32
	var C int64
	k = m.G0
	c = k - 16
	m.G0 = c
	d = 20199428
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&1 == 0 {
		b = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&1 == 0 {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if q&3 != 2 {
		goto b
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, s, 16790844)
	a = m.M
	b = r
a:
	m.G0 = c + 16
	return b
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t&3 == 1 {
		b = 20252432
		goto a
	}
	e = 0
	f = 8
	g = Fn1665(m, l1, c+f, f, 19)
	a = m.M
	if g < e {
		goto c
	}
	if uint32(g) < 9 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, u, 16803627)
	a = m.M
c:
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if i == h {
		j = h
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = x
e:
	y = Fn4118(m, j, v)
	a = m.M
	if y == 0 {
		b = e
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16870112)
	a = m.M
	b = z
	goto a
d:
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	B = Fn1703(m, l0, C)
	a = m.M
	b = B
	goto a
}
func Fn1788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, q, d, g, e, h, i, r, f, j, k, s, l, t, n int32
	var u, o, p int32
	b = l3
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	d = *(*int32)(unsafe.Add(a, uint32(q+b<<2+4)))
	if d != 0 {
		if c == 0 {
		} else {
			Fn1789(m, c, 1, l0, l1, l2)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		*(*int32)(unsafe.Add(a, uint32(u+b<<2+4))) = l2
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
		return
	}
	if c == 0 {
	} else {
		Fn1789(m, c, 0, l0, l1, l2)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = e + 4
	i = 2
	*(*int32)(unsafe.Add(a, uint32(h+b<<(uint(i)%32)))) = l2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = 1
	j = e + f
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(h+r<<(uint(i)%32)+k))) = uint8(b)
	s = k + f
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(s)
	l = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = t + f
	return
}
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var q, r, j, R, s, t, u, v, k, h, c, w, l, n, x, d int32
	var b, y, z, S, f, T, A, B, e, U, C, D, V, E, W, F int32
	var G, X, H, I, J, K, L, o, N, p, Y, Z, aa, g, O, P int32
	var Q, i int32
	_ = X
	q = 1
	if l4 < q {
		k = q
		goto d
	}
	r = l4
	j = l0
h:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	s = *(*int32)(unsafe.Add(a, uint32(R+4)))
	t = 20225472
	u = base.B2i32(s == t)
	if s != t {
		k = u
		goto d
	}
	v = r + -1
	if v != 0 {
		r = v
		j = j + l1<<2
		goto h
	}
	k = u
d:
	h = 0
	c = Fn1790(m, l4, k)
	a = m.M
	if c == h {
		i = h
		goto a
	}
	if l4 < 1 {
		goto e
	}
	w = 2
	l = l0
	n = l2
	x = l4
i:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 1
j:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
k:
	S = m.G0
	f = S - 16
	m.G0 = f
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if T != 20225472 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A != -1 {
		p = A
		goto f
	}
l:
	B = Fn2165(m, b)
	a = m.M
	if B != -1 {
		p = B
		goto f
	}
	e = Fn4125(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if U == C {
		goto m
	}
	Fn4105(m, e)
	a = m.M
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		g = -1
		goto b
	}
	o = -1
	N = L + o
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		g = o
		goto b
	}
	Fn2144(m, d)
	a = m.M
	g = o
b:
	m.G0 = f + 16
	if -1 < g {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		i = h
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		i = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
a:
	return i
e:
	i = c
	goto a
n:
	Q = x + -1
	if Q != 0 {
		l = l + l1<<(uint(w)%32)
		n = n + l3<<(uint(w)%32)
		x = Q
		goto i
	}
	goto e
f:
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if Y != 20193444 {
		goto o
	}
	Z = Fn1805(m, c, b, p, d)
	a = m.M
	g = Z
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if D != 20193232 {
		goto p
	}
	F = 17036955
	G = C
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	X = Fn4103(m, G, F, f)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
	goto c
p:
	V = Fn2627(m, D, 20193232)
	a = m.M
	if V != 0 {
		goto r
	}
	E = 17036996
s:
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	F = E
	G = W
	goto q
r:
	E = 17036955
	goto s
o:
	aa = Fn1806(m, c, b, p, d)
	a = m.M
	g = aa
	goto b
}
func Fn1821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, p, e, f, i, c, g, j, k, h, l, n, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != 0 {
		goto b
	}
	e = 0
	if l3 == e {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = e
a:
	m.G0 = d + 16
	return b
b:
	f = Fn1781(m, l0, l1, l2, d+12)
	a = m.M
	if f != -3 {
		goto c
	}
	i = -1
	if l3 == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = i
	goto a
c:
	if f == -1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto e
	}
d:
	g = 0
	if l3 == g {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	b = g
	goto a
e:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if j == 0 {
		goto f
	}
	Fn1789(m, j, 2, l0, l1, 0)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
g:
	Fn1815(m, l0, l2, f, c)
	a = m.M
	if l3 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		b = 1
		goto a
	}
	h = 1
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
	Fn2144(m, c)
	a = m.M
	b = h
	goto a
}
func Fn1827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, C, b, D, n, o, p, q, E, r, s, F, h, t, i, G int32
	var H, I, f, u, J, g, j, e, k, v, w, K, l, x, L, N int32
	var O, y, z, A, B, d int32
	c = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	D = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	n = base.I32_div_s(D*3+1, int32(2))
	o = 8
	if o < n {
		goto e
	}
	p = o
f:
	q = (32 - base.I32_clz(p+-1)) & 255
	E = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(E+4))))
	if uint32(r) < uint32(q) {
		goto g
	}
	s = r
h:
	F = Fn1830(m, l0, s, 0)
	a = m.M
	if F != 0 {
		goto i
	}
j:
	h = b + 12
	t = 4
	i = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	if i == 20213584 {
		goto b
	}
	if i == 20214160 {
		goto b
	}
	G = Fn2627(m, i, 20213584)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = Fn2627(m, H, 20214160)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3147)
	a = m.M
	l = -1
c:
	if l != 0 {
		goto k
	}
	d = l0
a:
	m.G0 = b + 16
	return d
d:
	Fn2144(m, l0)
	a = m.M
	d = c
	goto a
i:
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < A {
		d = c
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	if B != 0 {
		d = c
		goto a
	}
	goto d
e:
	p = n
	goto f
g:
	s = q
	goto h
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < y {
		d = c
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	if z != 0 {
		d = c
		goto a
	}
	goto d
k:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = Fn1806(m, l0, L, N, l2)
	a = m.M
	if O == 0 {
		goto j
	}
	goto l
b:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if u < f {
		v = f
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	g = J + f<<3
	j = f
o:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto p
	}
	if e != 20214372 {
		goto q
	}
p:
	k = j + 1
	if k <= u {
		g = g + 8
		j = k
		goto o
	}
	v = k
n:
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
	l = 0
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = j + 1
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	K = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(b+t))) = K
	l = 1
	goto c
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, c, S, s, t, d, T, u, b, U, v, V, W, w, i, x int32
	var y, k, z, l, n, A, B, C, o, D, X, E, p, q, F, Y int32
	var G, H, Z, I, J, K, aa, j, L, e, N, O, f, r, P, Q int32
	var ab, g, h int32
	_ = Z
	R = m.G0
	c = R - 16
	m.G0 = c
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if S != 20225472 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		K = s
		goto g
	}
j:
	t = Fn2165(m, l1)
	a = m.M
	if t != -1 {
		K = t
		goto g
	}
	d = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = T + 88
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if U == v {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	w = W + 88
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	if i == V {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
d:
	h = d
a:
	m.G0 = c + 16
	return h
g:
	aa = m.G0
	j = aa - 16
	m.G0 = j
	L = Fn1781(m, l0, l1, K, j+12)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if e == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < N {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = N + 1
h:
	if L == -3 {
		goto e
	}
	if L == -1 {
		goto l
	}
	if e != 0 {
		g = e
		goto b
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O == 20190240 {
		goto c
	}
	if O == 20193232 {
		goto c
	}
	f = Fn2628(m, l0, 20279876)
	a = m.M
	if f == 0 {
		goto m
	}
	r = Fn862(m, f, l1)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = r
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = r
		goto b
	}
	Fn2144(m, f)
	a = m.M
	g = r
b:
	m.G0 = j + 16
	h = g
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20193232 {
		goto n
	}
	G = 17036955
	H = v
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Z = Fn4103(m, H, G, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		h = d
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		h = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	h = d
	goto a
n:
	z = 20193232
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto p
	}
	n = k
q:
	if n != z {
		goto r
	}
	q = 1
i:
	if q != 0 {
		goto s
	}
	F = 17036996
t:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	G = F
	H = Y
	goto o
f:
	q = p
	goto i
p:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if C < 1 {
		p = B
		goto f
	}
	o = l + 16
	D = C
u:
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if X == z {
		goto v
	}
	E = D + -1
	if E == 0 {
		p = B
		goto f
	}
	o = o + 4
	D = E
	goto u
w:
	p = 0
	goto f
r:
	A = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if A != 0 {
		n = A
		goto q
	}
	goto w
v:
	q = 1
	goto i
s:
	F = 17036955
	goto t
e:
	g = 0
	goto b
c:
	Fn4112(m, l1)
	a = m.M
	goto e
m:
	ab = Fn4117(m)
	a = m.M
	if ab != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn1938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, h, t, i, j, u, v, w, k, x, V, y, l, n, o int32
	var z, A, B, p, q, b, C, W, D, E, F, G, H, I, J, r int32
	var K, X, L, Y, f, c, N, g, O, P, s, Q, R, S, T, d int32
	U = m.G0
	e = U - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 20192056 {
		goto g
	}
	t = 20192056
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto h
	}
	j = h
i:
	if j != t {
		goto j
	}
	n = 1
d:
	if n == 0 {
		p = l0
		goto k
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if z == 20193232 {
		goto l
	}
	A = l0
m:
	if z == 20190240 {
		goto n
	}
	B = A
o:
	p = B
k:
	q = 0
	b = Fn2624(m, 20213584, q)
	a = m.M
	if b == q {
		f = q
		goto b
	}
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = C
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if p == C {
		goto e
	}
	W = Fn2452(m, b, p)
	a = m.M
	if W == 0 {
		goto e
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		f = D
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		f = D
		goto b
	}
	Fn2144(m, b)
	a = m.M
	c = 0
p:
	if c != 0 {
		goto q
	}
	d = 0
a:
	m.G0 = e + 16
	return d
c:
	n = l
	goto d
h:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if w < 1 {
		l = v
		goto c
	}
	k = i + 16
	x = w
r:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == t {
		goto s
	}
	y = x + -1
	if y == 0 {
		l = v
		goto c
	}
	k = k + 4
	x = y
	goto r
t:
	l = 0
	goto c
j:
	u = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if u != 0 {
		j = u
		goto i
	}
	goto t
s:
	n = 1
	goto d
l:
	A = o
	goto m
n:
	B = o
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	N = 0
	g = Fn873(m, 20288068, e+8, -2147483646, N)
	a = m.M
	if g != 0 {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		d = N
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	s = 0
	if P == s {
		S = s
		T = c
		goto f
	}
	d = s
	goto a
b:
	c = f
	goto p
e:
	G = *(*int32)(unsafe.Add(a, _consts[13]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	r = b + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = r
	K = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | X&3
	L = G + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = r
	f = b
	goto b
f:
	Fn2144(m, T)
	a = m.M
	d = S
	goto a
u:
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(Q <= 1073741823) {
		d = c
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = R
	if R != 0 {
		d = c
		goto a
	}
	S = c
	T = g
	goto f
}
func Fn1961(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, D, i, j, k, l, E, F, n, G, H, b, o, p int32
	var c, q, r, I, s, e, t, u, J, v, w, f, x, K, y, L int32
	var z, N, O, A, P, Q, B, C int32
	g = 0
	h = -4
	d = l0 + h
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = D & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	F = *(*int32)(unsafe.Add(a, _consts[13]))
	n = F + 3824
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = G + -1
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = H & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == g {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
	} else {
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
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = 6
	if I&s != s {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		t = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = u
			if u != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(J+84)))
	w = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f == 0 {
	} else {
		x = -4
		K = *(*int32)(unsafe.Add(a, uint32(l0+x)))
		y = K & x
		*(*int32)(unsafe.Add(a, uint32(y))) = f
		L = 0
		*(*int32)(unsafe.Add(a, uint32(w))) = L
		z = f + 4
		N = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = N&3 | y
		O = *(*int32)(unsafe.Add(a, _consts[13]))
		A = O + 3824
		P = *(*int32)(unsafe.Add(a, uint32(A)))
		*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	}
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	B = Q + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
	}
	Fn2375(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	return
}
func Fn1964(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 20194160
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[30]))
		k = *(*int32)(unsafe.Add(a, _consts[31]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[32]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4221(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[33]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[33])) = p + 1
			}
			Fn2197(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
			if B&4 == 0 {
			} else {
				Fn1893(m, b, i)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 2
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b+28))) = f
			q = *(*int32)(unsafe.Add(a, uint32(c+32)))
			if q == f {
				g = f
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(q)))
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < r {
					g = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
					g = d
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b+24))) = g
			C = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(b+16))) = C
			D = *(*int32)(unsafe.Add(a, uint32(c+52)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < s {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
			}
			t = *(*int32)(unsafe.Add(a, _consts[13]))
			u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
			v = u + 4
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			h = b + -8
			*(*int32)(unsafe.Add(a, uint32(w))) = h
			x = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = w | E&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = c
			y = t + 3824
			F = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			return b
		}
		return 0
	}
	return 20198636
}
func Fn1967(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 20194160
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[30]))
		k = *(*int32)(unsafe.Add(a, _consts[31]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[32]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4221(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[33]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[33])) = p + 1
			}
			Fn2197(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
			if B&4 == 0 {
			} else {
				Fn1893(m, b, i)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 4
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b+28))) = f
			q = *(*int32)(unsafe.Add(a, uint32(c+32)))
			if q == f {
				g = f
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(q)))
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < r {
					g = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
					g = d
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b+24))) = g
			C = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(b+16))) = C
			D = *(*int32)(unsafe.Add(a, uint32(c+52)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < s {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
			}
			t = *(*int32)(unsafe.Add(a, _consts[13]))
			u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
			v = u + 4
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			h = b + -8
			*(*int32)(unsafe.Add(a, uint32(w))) = h
			x = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = w | E&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = c
			y = t + 3824
			F = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			return b
		}
		return 0
	}
	return 20198636
}
func Fn1989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 20194160
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[30]))
		k = *(*int32)(unsafe.Add(a, _consts[31]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[32]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4221(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[33]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[33])) = p + 1
			}
			Fn2197(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
			if B&4 == 0 {
			} else {
				Fn1893(m, b, i)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 3
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b+28))) = f
			q = *(*int32)(unsafe.Add(a, uint32(c+36)))
			if q == f {
				g = f
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(q)))
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < r {
					g = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
					g = d
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b+24))) = g
			C = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(b+16))) = C
			D = *(*int32)(unsafe.Add(a, uint32(c+52)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < s {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
			}
			t = *(*int32)(unsafe.Add(a, _consts[13]))
			u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
			v = u + 4
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			h = b + -8
			*(*int32)(unsafe.Add(a, uint32(w))) = h
			x = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = w | E&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = c
			y = t + 3824
			F = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			return b
		}
		return 0
	}
	return 20198636
}
func Fn1991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 20194160
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[30]))
		k = *(*int32)(unsafe.Add(a, _consts[31]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[32]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4221(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[33]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[33])) = p + 1
			}
			Fn2197(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[30])))
			if B&4 == 0 {
			} else {
				Fn1893(m, b, i)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 5
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b+28))) = f
			q = *(*int32)(unsafe.Add(a, uint32(c+36)))
			if q == f {
				g = f
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(q)))
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < r {
					g = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
					g = d
				}
			}
			*(*int32)(unsafe.Add(a, uint32(b+24))) = g
			C = *(*int32)(unsafe.Add(a, uint32(c+8)))
			*(*int32)(unsafe.Add(a, uint32(b+16))) = C
			D = *(*int32)(unsafe.Add(a, uint32(c+52)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = D
			s = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < s {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
			}
			t = *(*int32)(unsafe.Add(a, _consts[13]))
			u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
			v = u + 4
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			h = b + -8
			*(*int32)(unsafe.Add(a, uint32(w))) = h
			x = b + -4
			E = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = w | E&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = c
			y = t + 3824
			F = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = F + 1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			*(*int32)(unsafe.Add(a, uint32(v))) = h
			return b
		}
		return 0
	}
	return 20198636
}
func Fn2045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var i, d, o, e, f, N, O, p, b, q, r, s, P, t, u, v int32
	var w, x, j, y, Q, z, R, c, S, A, g, k, B, C, T, D int32
	var E, U, V, F, W, G, l, n, H, I, X, Y, J, Z, K, L int32
	var h int32
	i = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)))
	if -1 < d {
		goto g
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
c:
	if c == 0 {
		h = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	if S < 1 {
		goto b
	}
	if l4 == 0 {
		goto h
	}
	A = 0
	g = l1
	k = A
	B = A
i:
	C = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < 0 {
		D = g
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	D = T + C
j:
	E = Fn2009(m, l0, D, l5)
	a = m.M
	if E == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(U+k))) = E
	V = *(*int32)(unsafe.Add(a, uint32(l3)))
	F = B + 1
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < W {
		g = g + V
		k = k + 4
		B = F
		goto i
	}
b:
	h = c
a:
	return h
g:
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	if f == o {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = O + -1
	Fn2197(m, f)
	a = m.M
	b = f
l:
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
n:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	y = b + -4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | Q&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	z = u + 3824
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	c = b
	goto c
e:
	c = t
	goto c
k:
	p = Fn4220(m, 20187664)
	a = m.M
	if p == 0 {
		t = o
		goto e
	}
	b = p
	goto l
m:
	q = Fn2363(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = q
	if q != 0 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	P = Fn4137(m)
	a = m.M
	t = P
	goto e
d:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		h = i
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		h = i
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
h:
	G = 0
	l = l1
	n = G
	H = G
o:
	I = Fn2009(m, l0, l, l5)
	a = m.M
	if I == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = I
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	J = H + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J < Z {
		l = l + Y
		n = n + 4
		H = J
		goto o
	}
	goto b
	goto b
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, W, X, Y, Z, aa, u, l, v, ab, n, ac, ad, ae, w int32
	var x, af, o, k, ag, g, p, ah, ai, aj, ak, al, y, z, d, am int32
	var A, B, an, C, ao, D, E, ap, F, G, H, aq, c, ar, as, at int32
	var q, r, au, h, s, av, aw, ax, ay, az, I, J, e, aA, K, L int32
	var aB, N, aC, O, P, aD, Q, R, S, aE, i, j, T, U, V, f int32
	_, _, _, _ = aa, ap, ar, aD
	t = -1
	b = Fn2167(m, l0, 20277904)
	a = m.M
	if b == 0 {
		f = t
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+87))))
	if X&32 != 0 {
		goto k
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = Fn4103(m, Z, 16782876, Y)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		f = t
		goto a
	}
	l = -1
	v = u + l
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v == 0 {
		V = l
		goto f
	}
	f = l
a:
	return f
f:
	Fn2144(m, b)
	a = m.M
	f = V
	goto a
k:
	if l1 == 0 {
		goto l
	}
	ab = 20276988
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ac&32 != 0 {
		goto m
	}
	if n == 20193232 {
		goto n
	}
	ad = Fn2627(m, n, 20193232)
	a = m.M
	if ad == 0 {
		goto o
	}
n:
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ae, 16792923)
	a = m.M
	o = -1
g:
	q = o
p:
	if q != 0 {
		j = q
		goto h
	}
	r = 20276912
	au = m.G0
	h = au - 16
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if av&32 != 0 {
		goto q
	}
	if s == 20193232 {
		goto r
	}
	aw = Fn2627(m, s, 20193232)
	a = m.M
	if aw == 0 {
		goto s
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ax, 16879578)
	a = m.M
	i = -1
b:
	m.G0 = h + 16
	j = i >> 31
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		f = j
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		f = j
		goto a
	}
	V = j
	goto f
l:
	k = 20276988
	ag = m.G0
	g = ag - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if ah&32 != 0 {
		goto t
	}
	if p == 20193232 {
		goto u
	}
	ai = Fn2627(m, p, 20193232)
	a = m.M
	if ai == 0 {
		goto v
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aj, 16879578)
	a = m.M
	c = -1
c:
	m.G0 = g + 16
	if c != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[23]))
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, at, as, k)
	a = m.M
	j = -1
	goto h
m:
	w = *(*int32)(unsafe.Add(a, _consts[38]))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = w + 1
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
y:
	af = Fn1792(m, b, ab, l1)
	a = m.M
	o = af
	goto g
o:
	Fn4147(m, 16960634, 2799)
	a = m.M
	o = -1
	goto g
w:
	q = c & (c >> 31)
	goto p
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ak != 0 {
		goto z
	}
	c = 0
	goto c
v:
	Fn4147(m, 16960634, 3288)
	a = m.M
	c = -1
	goto c
z:
	al = *(*int32)(unsafe.Add(a, _consts[36]))
	if al != 20225472 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, _consts[37]))
	if y != -1 {
		H = y
		goto i
	}
A:
	z = Fn2165(m, k)
	a = m.M
	if z != -1 {
		H = z
		goto i
	}
	d = Fn4125(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == A {
		goto B
	}
	Fn4105(m, d)
	a = m.M
d:
	c = -1
	goto c
i:
	aq = Fn1821(m, b, k, H, 0)
	a = m.M
	c = aq
	goto c
B:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B != 20193232 {
		goto C
	}
	D = 17036955
	E = A
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ap = Fn4103(m, E, D, g)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
C:
	an = Fn2627(m, B, 20193232)
	a = m.M
	if an != 0 {
		goto E
	}
	C = 17036996
F:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	D = C
	E = ao
	goto D
E:
	C = 17036955
	goto F
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != 0 {
		goto G
	}
	i = 0
	goto b
s:
	Fn4147(m, 16960634, 3288)
	a = m.M
	i = -1
	goto b
G:
	az = *(*int32)(unsafe.Add(a, _consts[39]))
	if az != 20225472 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[40]))
	if I != -1 {
		S = I
		goto j
	}
H:
	J = Fn2165(m, r)
	a = m.M
	if J != -1 {
		S = J
		goto j
	}
	e = Fn4125(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	if aA == K {
		goto I
	}
	Fn4105(m, e)
	a = m.M
e:
	i = -1
	goto b
j:
	aE = Fn1821(m, b, r, S, 0)
	a = m.M
	i = aE
	goto b
I:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != 20193232 {
		goto J
	}
	O = 17036955
	P = K
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	aD = Fn4103(m, P, O, h)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
	goto e
J:
	aB = Fn2627(m, L, 20193232)
	a = m.M
	if aB != 0 {
		goto L
	}
	N = 17036996
M:
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	O = N
	P = aC
	goto K
L:
	N = 17036955
	goto M
}
func Fn2354(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, f, n, o, p, q, r, d, s, g, h, i, c, b, t int32
	var j int32
	var u, v, w, x, y, z, k int64
	_, _, _, _, _ = l, n, r, s, t
	l = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(f)
	if e != 0 {
		n = Fn4595(m, 20244008, -1, 1)
		a = m.M
	}
	switch l0 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
a:
	r = 968
	d = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	s = base.B2i32(d == 1)
	if d == 1 {
		goto i
	}
	g = d
j:
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(g)
	if d == 1 {
		goto b
	}
	h = 20244008
	i = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if i&1 == 0 {
		goto c
	}
	c = i
k:
	if c&2 == 0 {
		goto l
	}
	Fn4674(m, h, 1904, h)
	a = m.M
b:
	return
d:
	f = e
	goto e
h:
	q = *(*int32)(unsafe.Add(a, _consts[42]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	y = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	z = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto a
g:
	p = *(*int32)(unsafe.Add(a, _consts[45]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	w = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto a
f:
	o = *(*int32)(unsafe.Add(a, _consts[48]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o
	u = *(*int64)(unsafe.Add(a, _consts[49]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
	v = *(*int64)(unsafe.Add(a, _consts[50]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	goto a
i:
	g = 0
	goto j
c:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
l:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	t = base.B2i32(b == c&255)
	if b == c&255 {
		goto n
	}
	j = b
o:
	*(*uint8)(unsafe.Add(a, _consts[41])) = uint8(j)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto k
	}
	goto m
n:
	j = 0
	goto o
}
func Fn2379(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, g, k, l, n, o, h, p, q, r, c, s, t, u, v int32
	var w, x, y, i, z, A, B, d, e, C, D, E, F, G, H, I int32
	var f, J, K int32
	_, _, _, _, _, _ = C, E, F, G, H, I
	j = m.G0
	b = j - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-4))))
	if g != l1&255 {
		goto c
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-3))))
	if k != 253 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-2))))
	if l != 253 {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-1))))
	if n != 253 {
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-7))))
	h = 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-8))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-6))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-5))))
	c = l2 + (o<<(uint(h)%32)|p<<16|q)<<(uint(h)%32) + r
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if s != 253 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if t != 253 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if u != 253 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if v == 253 {
		goto d
	}
b:
	Fn2380(m, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = Fn12625(m, w)
	a = m.M
	Fn4723(m, x, 1, l0, 16912588, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return
a:
	Fn2380(m, l2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = Fn12625(m, J)
	a = m.M
	Fn4723(m, K, 1, l0, 16912610, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2380(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(g)
	y = m.G0
	i = y - 16
	m.G0 = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if z != 0 {
		goto e
	}
	A = 0
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[51])) = uint8(B)
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = Fn12625(m, d)
	a = m.M
	C = Fn5242(m, e, 17052848, 20)
	a = m.M
	if l0 == A {
		goto f
	}
	D = Fn12685(m, l0)
	a = m.M
	E = Fn5242(m, e, l0, D)
	a = m.M
	F = Fn5242(m, e, 17053073, 2)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	G = Fn12717(m, d, 17049063, b)
	a = m.M
	H = Fn12637(m, 10, d)
	a = m.M
	I = Fn12620(m, d)
	a = m.M
	f = 0
	Fn4723(m, e, f, f, f, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ax, b, F, G, H, ay, az, aA, j, i, q, I, J, K, L, k int32
	var c, N, O, aB, l, aC, r, s, aD, aE, P, d, Q, y, R, S int32
	var T, t, aF, aG, z, U, V, W, X, Y, Z, A, aa, aH, ab, aI int32
	var e, ac, n, aJ, ad, aK, o, aL, u, v, aM, aN, ae, f, af, B int32
	var ag, ah, ai, w, aO, aP, C, aj, ak, al, am, an, ao, D, ap, aQ int32
	var aq, aR, E, x, ar, as, g, h, at, au, av, aw, p int32
	ax = m.G0
	b = ax - 32
	m.G0 = b
	if l0 != 0 {
		goto j
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	H = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if H == F {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if ay != 0 {
		k = F
		goto a
	}
k:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, G, aA, 16920368)
	a = m.M
	c = az
d:
	if c != 0 {
		goto l
	}
	p = 0
b:
	m.G0 = b + 32
	return p
l:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	N = 1
	O = 16
	aB = m.G0
	l = aB - O
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b + O
	aC = 0
	r = *(*int32)(unsafe.Add(a, _consts[13]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52])))
	if s == aC {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[52]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[53]))) = aE + -1
	Fn2197(m, s)
	a = m.M
	d = s
n:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	Q = N
	y = d + 16
	R = 0
o:
	S = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = S + 4
	T = 1
	t = *(*int32)(unsafe.Add(a, uint32(S)))
	if R&T != 0 {
		z = T
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t+4)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF+85))))
	z = int32(uint32(aG&64) >> 6)
p:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
q:
	*(*int32)(unsafe.Add(a, uint32(y))) = t
	V = Q + -1
	if V != 0 {
		Q = V
		y = y + 4
		R = z
		goto o
	}
	if z == 0 {
		e = d
		goto e
	}
	W = *(*int32)(unsafe.Add(a, _consts[13]))
	X = *(*int32)(unsafe.Add(a, uint32(W+3836)))
	Y = X + 4
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	A = d + -8
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	aa = d + -4
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z | aH&3
	ab = W + 3824
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	*(*int32)(unsafe.Add(a, uint32(Y))) = A
	e = d
e:
	m.G0 = l + 16
	if e != 0 {
		goto r
	}
	ac = 0
	g = ac
	h = ac
c:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto f
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	if h == 0 {
		p = g
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		p = g
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		p = g
		goto b
	}
	Fn2144(m, h)
	a = m.M
	p = g
	goto b
a:
	c = k
	goto d
j:
	j = 0
	i = Fn1558(m, j)
	a = m.M
	if i == j {
		k = j
		goto a
	}
	q = Fn1575(m, i, l0)
	a = m.M
	if q != 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		k = j
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		k = j
		goto a
	}
	Fn2144(m, i)
	a = m.M
	c = 0
	goto d
s:
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, q)
	a = m.M
g:
	k = i
	goto a
r:
	n = Fn2703(m, l0, 0)
	a = m.M
	if n != 0 {
		goto t
	}
	x = 0
u:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		g = x
		h = n
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		g = x
		h = n
		goto c
	}
	Fn2144(m, e)
	a = m.M
	g = x
	h = n
	goto c
v:
	e = 0
	goto e
m:
	P = Fn4222(m, 20216096, N)
	a = m.M
	if P != 0 {
		d = P
		goto n
	}
	goto v
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ
	ad = 3
	aK = m.G0
	o = aK - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	aL = 0
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54])))
	if v == aL {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[54]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[55]))) = aN + -1
	Fn2197(m, v)
	a = m.M
	f = v
x:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	af = ad
	B = f + 16
	ag = 0
y:
	ah = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ah + 4
	ai = 1
	w = *(*int32)(unsafe.Add(a, uint32(ah)))
	if ag&ai != 0 {
		C = ai
		goto z
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+85))))
	C = int32(uint32(aP&64) >> 6)
z:
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
A:
	*(*int32)(unsafe.Add(a, uint32(B))) = w
	ak = af + -1
	if ak != 0 {
		af = ak
		B = B + 4
		ag = C
		goto y
	}
	if C == 0 {
		E = f
		goto h
	}
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	am = *(*int32)(unsafe.Add(a, uint32(al+3836)))
	an = am + 4
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	D = f + -8
	*(*int32)(unsafe.Add(a, uint32(ao))) = D
	ap = f + -4
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = ao | aQ&3
	aq = al + 3824
	aR = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = aR + 1
	*(*int32)(unsafe.Add(a, uint32(D))) = am
	*(*int32)(unsafe.Add(a, uint32(an))) = D
	E = f
h:
	m.G0 = o + 16
	x = E
	goto u
i:
	E = 0
	goto h
w:
	ae = Fn4222(m, 20216096, ad)
	a = m.M
	if ae != 0 {
		f = ae
		goto x
	}
	goto i
	goto i
}
func Fn2586(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, B, C, D, E, j, d, F, G, H, k, e, f, I, J, l int32
	var n, g, o, p, K, L, q, r, b, s, N, c, t, u, v, w int32
	var x, h, y, O, z, P, A int32
	_, _ = D, H
	i = 4
	B = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&i == 0 {
		D = 0
		E = m.G0
		j = 16
		d = E - j
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16960884
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1280
		F = *(*int32)(unsafe.Add(a, _consts[0]))
		G = *(*int32)(unsafe.Add(a, _consts[1]))
		H = Fn4108(m, F, G, 16879944, d)
		a = m.M
		m.G0 = d + j
		return 0
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[13]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = J + -1
	Fn2197(m, f)
	a = m.M
	c = f
c:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < t {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
d:
	u = *(*int32)(unsafe.Add(a, _consts[13]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = c + -4
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | O&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	z = u + 3824
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	A = c
e:
	return A
b:
	l = 20216384
	n = 0
	g = *(*int32)(unsafe.Add(a, _consts[57]))
	o = *(*int32)(unsafe.Add(a, _consts[58]))
	if g&4 == n {
		r = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[59]))
	K = *(*int32)(unsafe.Add(a, uint32(p+16)))
	L = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = K + L
	r = o + q<<2 + (q+3)&-4 + 4
f:
	b = Fn4221(m, r, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[60]))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[60])) = s + 1
g:
	Fn2197(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if N&4 == 0 {
		goto a
	}
	Fn1893(m, b, l)
	a = m.M
a:
	if b == 0 {
		A = k
		goto e
	}
	c = b
	goto c
}
func Fn2621(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, r, P, Q, s, j, t, u, R, v, w, k, l, n, S int32
	var c, o, T, U, V, x, y, d, W, z, A, X, B, Y, C, D int32
	var Z, E, F, G, aa, e, H, I, J, h, i, p, ab, ac, ad, f int32
	var ae, K, q, af, ag, L, ah, ai, aj, g, ak, al, N, am, an, ao int32
	_, _ = Z, ad
	O = m.G0
	b = O - 16
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if r&512 == 0 {
		goto h
	}
	if r&2 == 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, _consts[13]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = Q + -1
	j = P + s*28
	t = j + 91548
	if 10 < uint32(s) {
		goto j
	}
	u = j + 97240
k:
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if R == l0 {
		goto l
	}
	v = u
m:
	w = v + 16
n:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	l = 20279936
	n = b + 12
	S = m.G0
	c = S - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if o == 20193232 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if T&536870912 != 0 {
		goto b
	}
	U = Fn2627(m, o, 20193232)
	a = m.M
	if U != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
f:
	m.G0 = c + 16
	if p != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[23]))
	ad = Fn4103(m, ac, 16966638, ab)
	a = m.M
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return ao
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = Fn12685(m, f)
	a = m.M
	K = Fn12676(m, f, 46, ae+1)
	a = m.M
	if K == 0 {
		goto o
	}
	q = K - f
	if -1 < q {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ag, 16907809)
	a = m.M
	g = af
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[13]))
	N = b + 12
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	an = Fn3053(m, al, am, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N))) = an
	goto a
i:
	w = l0 + 132
	goto n
j:
	u = t
	goto k
l:
	v = t
	goto m
b:
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	if V != 20225472 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[64]))
	if x != -1 {
		G = x
		goto g
	}
q:
	y = Fn2165(m, l)
	a = m.M
	if y != -1 {
		G = y
		goto g
	}
	d = Fn4125(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if W == z {
		goto r
	}
	Fn4105(m, d)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto f
g:
	aa = Fn1781(m, k, l, G, c+12)
	a = m.M
	if aa != -3 {
		goto s
	}
	h = 0
	i = -1
e:
	*(*int32)(unsafe.Add(a, uint32(n))) = h
	p = i
	goto f
r:
	A = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if A != 20193232 {
		goto t
	}
	C = 17036955
	D = z
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	Z = Fn4103(m, D, C, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
t:
	X = Fn2627(m, A, 20193232)
	a = m.M
	if X != 0 {
		goto v
	}
	B = 17036996
w:
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	C = B
	D = Y
	goto u
v:
	B = 17036955
	goto w
s:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		H = 0
		h = H
		i = H
		goto e
	}
	I = 1
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		h = e
		i = I
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = J + 1
	h = e
	i = I
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20285136
	goto a
p:
	if f != 0 {
		L = 0
		ah = Fn3050(m, f, q, 1, L, L)
		a = m.M
		g = ah
		goto c
	}
	if q == 0 {
		g = 20275416
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aj, 16907861)
	a = m.M
	g = ai
	goto c
}
func Fn2634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, y, e, z, A, b, q, B, C, f, r, D, E, s, n, F int32
	var h, g, G, c, k, H, o, t, I, J, K, u, v, p, w, L int32
	var N, d, i, l, O, x int32
	_, _, _, _ = I, J, L, N
	j = 0
	y = m.G0
	e = y - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	z = Fn2635(m, l0, l1, e+12, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = A & -2
	if l2 == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(b == 20198636)
e:
	if b == 0 {
		i = j
		goto b
	}
	q = 0
	if base.B2i32(l2 == q)|base.B2i32(b != 20198636) == q {
		i = j
		goto b
	}
	if z == 0 {
		goto f
	}
	B = Fn862(m, b, l0)
	a = m.M
	i = B
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if l&1 != 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	x = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, l)
	a = m.M
c:
	m.G0 = e + 16
	return i
f:
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if D&8 == C {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(r+28)))
	s = *(*int32)(unsafe.Add(a, uint32(b+E)))
	if s != 0 {
		goto h
	}
g:
	n = 0
	F = Fn850(m, f, b, n, n, n)
	a = m.M
	i = F
	goto b
h:
	h = 0
	g = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, h, h, h)
	a = m.M
	G = m.G0
	c = G - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto i
	}
	if k == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if H != 0 {
		d = 0
		goto a
	}
j:
	o = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	I = Fn4108(m, f, t, 16878702, c+16)
	a = m.M
	d = o
a:
	m.G0 = c + 64
	i = d
	goto b
i:
	if k == 0 {
		d = g
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if K == 0 {
		d = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	L = Fn4133(m, f, w, 16797469, c+48)
	a = m.M
	d = p
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	J = Fn4108(m, f, t, 16878656, c)
	a = m.M
	d = o
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	N = Fn4133(m, f, w, 16797426, c+32)
	a = m.M
	d = p
	goto a
}
func Fn2732(m *base.Module, l0 int32) {
	a := m.M
	var f, g, e, t, h, i, j, k, u, v, l, w, x, b, n, o int32
	var c, p, q, d, r, s, y, z int32
	f = 0
	g = -4
	e = l0 + g
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	h = t & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = u&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	v = *(*int32)(unsafe.Add(a, _consts[13]))
	l = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = x & 1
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ac, u, b, v, ad, o, w, ae, af, ag, ah, g, ai, j, x, y int32
	var d, e, aj, ak, z, al, am, an, ao, ap, aq, A, B, p, C, D int32
	var E, q, r, ar, as, F, G, h, H, I, at, k, f, J, au, s int32
	var K, L, av, aw, ax, ay, N, az, aA, aB, i, O, P, c, Q, aC int32
	var R, aD, S, aE, T, U, V, l, W, aF, X, aG, Y, t, aH, aI int32
	var Z, aJ, aa, aK, ab, n int32
	_ = aB
	ac = m.G0
	u = 16
	b = ac - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	v = 2
	ad = m.G0
	o = ad - u
	m.G0 = o
	w = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&w != 0 {
		goto k
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ah, 16924280)
	a = m.M
	h = ag
a:
	m.G0 = o + 16
	if h != 0 {
		goto l
	}
	n = 0
c:
	m.G0 = b + 16
	return n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	at = m.G0
	k = at - 16
	m.G0 = k
	f = Fn507(m, H)
	a = m.M
	if f != 0 {
		goto m
	}
	c = -1
d:
	m.G0 = k + 16
	if c != -1 {
		goto n
	}
	Q = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if R == Q {
		S = Q
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(R+4)))
	S = aD
o:
	if S == 0 {
		goto f
	}
g:
	W = 0
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aF+88)))
	if X == W {
		Y = W
		goto p
	}
	aG = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aG
p:
	if Y == 0 {
		goto q
	}
	n = 0
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ai = Fn4245(m, 16965751, g, v, v)
	a = m.M
	if ai == 0 {
		h = 0
		goto a
	}
	j = 1
	if g < j {
		h = j
		goto a
	}
	x = g & 3
	if uint32(g) < 4 {
		C = 0
		D = b
		goto r
	}
	y = 0
	d = l1 + 28
	e = b
s:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	z = 4
	al = *(*int32)(unsafe.Add(a, uint32(e+z)))
	am = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	A = 16
	B = e + A
	p = y + z
	if g&2147483644 != p {
		y = p
		d = d + A
		e = B
		goto s
	}
	if x == 0 {
		h = j
		goto a
	}
	C = p
	D = B
r:
	E = x
	q = C<<2 + l1 + 16
	r = D
t:
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	F = 4
	G = E + -1
	if G != 0 {
		E = G
		q = q + F
		r = r + F
		goto t
	}
	h = j
	goto a
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aI = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, t, aH)
	a = m.M
	if aI != -1 {
		goto h
	}
	Z = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	aa = *(*int32)(unsafe.Add(a, uint32(aJ+88)))
	if aa == Z {
		ab = Z
		goto u
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aa+4)))
	ab = aK
u:
	if ab == 0 {
		goto h
	}
	n = 0
	goto c
f:
	aE = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aE+52)))
	if T == 0 {
		l = c
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U == 0 {
		l = c
		goto i
	}
	V = m.T0[U].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if V < 0 {
		goto g
	}
	l = V + c
i:
	if l != -1 {
		t = l
		goto e
	}
	goto g
n:
	if -1 < c {
		t = c
		goto e
	}
	goto f
m:
	J = Fn1656(m, f)
	a = m.M
	if J != -1 {
		i = J
		goto j
	}
	au = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if K == au {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if L == 0 {
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	ax = Fn4118(m, L, aw)
	a = m.M
	if ax == av {
		goto b
	}
	Fn4109(m, s)
	a = m.M
	if I != 0 {
		goto v
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ay&3 == 2 {
		goto w
	}
	N = 2147483647
x:
	i = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < O {
		c = i
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		c = i
		goto d
	}
	Fn2144(m, f)
	a = m.M
	c = i
	goto d
b:
	i = -1
	goto j
v:
	az = *(*int32)(unsafe.Add(a, uint32(H+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(az+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	aB = Fn4108(m, s, I, 16871016, k)
	a = m.M
	goto b
w:
	N = -2147483648
	goto x
q:
	t = -1
	goto e
h:
	n = 20198636
	goto c
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, d, ai, aj, b, ak, al, am, j, an, v, w, x, y, ao, p int32
	var q, z, ap, k, A, B, aq, C, l, D, E, F, ar, G, as, H int32
	var n, I, c, at, J, o, K, au, av, aw, ax, ay, az, aA, aB, e int32
	var r, L, aC, aD, aE, N, aF, aG, aH, O, aI, P, aJ, f, s, Q int32
	var R, S, aK, T, U, V, W, X, Y, Z, g, aa, ab, aL, ac, t int32
	var ad, aM, ae, af, h, u, aN, ag, aO, aP, i int32
	_ = ay
	ah = m.G0
	d = ah - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	if uint32(l2+-1) < 2 {
		goto e
	}
	ai = Fn4245(m, 16865381, l2, 1, 2)
	a = m.M
	if ai != 0 {
		goto e
	}
	i = 0
a:
	m.G0 = d + 16
	return i
e:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn507(m, aj)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4147(m, 16960771, 714)
	a = m.M
f:
	C = -1
n:
	l = C
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, b)
	a = m.M
h:
	if l != -1 {
		n = l
		goto i
	}
l:
	F = 0
	ar = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(ar+88)))
	if G == F {
		H = F
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = as
o:
	if H == 0 {
		goto p
	}
	i = 0
	goto a
i:
	if l2 < 2 {
		goto j
	}
	I = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	at = m.G0
	J = 16
	o = at - J
	m.G0 = o
	K = *(*int32)(unsafe.Add(a, uint32(c+I)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if au&J != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = Fn4103(m, ax, 16855450, o)
	a = m.M
	s = aw
k:
	m.G0 = o + 16
	if s != 0 {
		goto j
	}
	i = 0
	goto a
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+87))))
	if al&1 == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, am, 16951298)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		an = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = an * (1 - j&3)
		goto g
	}
	v = 3
	w = int32(uint32(j) >> (uint(v) % 32))
	x = j & v
	y = w<<2 + b
	ao = *(*int32)(unsafe.Add(a, uint32(y+8)))
	p = ao
	q = y + 4
	z = w + -1
r:
	if 3 < uint32(p) {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	k = ap | p<<30
	A = z + -1
	if 0 < A {
		p = k
		q = q + -4
		z = A
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - x)
	goto g
d:
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aq, 16803312)
	a = m.M
	goto f
s:
	if uint32(x) < 2 {
		goto d
	}
	B = -2147483648
	if k == B {
		C = B
		goto n
	}
	goto d
p:
	n = -1
	goto i
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if Q < n {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if R != 20225472 {
		goto u
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	if S <= 1073741823 {
		goto v
	}
	h = l0
b:
	i = h
	goto a
q:
	az = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if az != 1 {
		aA = 0
		aB = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, aB, 16900267)
		a = m.M
		s = aA
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if r == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	O = 28
A:
	P = c + O
B:
	aJ = *(*int32)(unsafe.Add(a, uint32(P)))
	f = aJ
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	s = 1
	goto k
x:
	if r == 0 {
		goto C
	}
	if e&64 != 0 {
		goto D
	}
	N = 28
E:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(c+N))))
	f = aF
	goto c
w:
	if r == 0 {
		goto F
	}
	if e&64 != 0 {
		goto G
	}
	L = 28
H:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(c+L))))
	f = aC
	goto c
F:
	aD = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	f = aE
	goto c
G:
	L = 20
	goto H
C:
	aG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(aG))))
	f = aH
	goto c
D:
	N = 20
	goto E
y:
	aI = *(*int32)(unsafe.Add(a, uint32(c+28)))
	P = aI
	goto B
z:
	O = 20
	goto A
t:
	u = n - Q
	aN = base.I32_div_s(u, int32(2))
	ag = aN + n&u&1
	aO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = Fn3260(m, l0, ag, u-ag, aO)
	a = m.M
	i = aP
	goto a
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if aK&16 != 0 {
		goto I
	}
	Fn4147(m, 16960939, 2441)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + 1
	h = l0
	goto b
I:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if U&64 != 0 {
		Z = 127
		goto J
	}
	V = 2
	W = int32(uint32(U)>>(uint(V)%32)) & 7
	if W == V {
		goto K
	}
	X = 1114111
L:
	if W == 1 {
		goto M
	}
	Y = X
N:
	Z = Y
J:
	g = Fn3042(m, T, Z)
	a = m.M
	if g != 0 {
		goto O
	}
	h = 0
	goto b
K:
	X = 65535
	goto L
M:
	Y = 255
	goto N
O:
	aa = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if aa&32 == 0 {
		goto P
	}
	if aa&64 != 0 {
		goto Q
	}
	ab = 28
R:
	ac = g + ab
S:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto T
	}
	if t&64 != 0 {
		goto U
	}
	ad = 28
V:
	ae = l0 + ad
W:
	af = int32(uint32(t)>>2) & 7 * T
	if af == 0 {
		goto X
	}
	base.MemoryCopy(m, ac, ae, af)
X:
	h = g
	goto b
P:
	aL = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ac = aL
	goto S
Q:
	ab = 20
	goto R
T:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ae = aM
	goto W
U:
	ad = 20
	goto V
}
func Fn3354(m *base.Module, l0 int32) {
	a := m.M
	var k, e, l, f, H, n, o, I, J, K, p, L, N, b, q, O int32
	var P, Q, R, r, g, s, t, S, u, T, h, c, U, i, v, d int32
	var w, x, y, V, z, A, j, B, W, C, X, D, Y, Z, E, aa int32
	var ab, F, G int32
	k = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
		goto c
	}
	l = -4
	f = l0 + l
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	n = H & l
	*(*int32)(unsafe.Add(a, uint32(n))) = e
	o = e + 4
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = I&3 | n
	J = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = *(*int32)(unsafe.Add(a, _consts[13]))
	p = K + 3824
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L + -1
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N & 1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20198636 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if -1 < O {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if P&2 == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[13]))
	R = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = R + -1
	g = Q + r*28
	s = g + 91548
	if 10 < uint32(r) {
		goto e
	}
	t = g + 97240
f:
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	if S == b {
		goto g
	}
	u = t
h:
	h = u + 24
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	if U != l0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 20198636
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i+24))) = c
k:
	if c == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = i
l:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
d:
	v = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if d == w {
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
	Fn2144(m, d)
	a = m.M
a:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(V+84)))
	A = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto m
	}
	B = -4
	W = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	C = W & B
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	X = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = X
	D = j + 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Y&3 | C
	Z = *(*int32)(unsafe.Add(a, _consts[13]))
	E = Z + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + -1
m:
	ab = *(*int32)(unsafe.Add(a, _consts[13]))
	F = ab + 3752
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + -1
n:
	Fn2375(m, l0+(z<<17>>31-base.B2i32(z&24 != 0))<<3)
	a = m.M
	return
b:
	T = *(*int32)(unsafe.Add(a, uint32(q+104)))
	h = b + T
	goto i
e:
	t = s
	goto f
g:
	u = s
	goto h
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, b, q, e, c, j, f, k, g, l, r, s, h, i, t, n int32
	var u, o, v, w, x, y, z, d int32
	_ = z
	p = m.G0
	b = p - 16
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	e = q + l2
b:
	c = 0
	j = Fn4244(m, l1, l2, c, l3, 20232604, 1, 2, c, c, b+8)
	a = m.M
	if j == c {
		d = c
		goto a
	}
	f = j
	k = e
d:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == 1 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if l != 20198636 {
		goto f
	}
e:
	r = Fn2634(m, g, 20281064, 0)
	a = m.M
	h = r
g:
	if h != 0 {
		d = h
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if n == i {
		o = i
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = u
h:
	if o != 0 {
		d = i
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4103(m, y, 16943458, b)
	a = m.M
	d = x
a:
	m.G0 = b + 16
	return d
c:
	if l1 == 0 {
		e = l2
		goto b
	}
	if 2 <= uint32(l2+-1) {
		e = l2
		goto b
	}
	f = l1
	k = l2
	goto d
f:
	s = Fn2637(m, g, 20281064, l, 0)
	a = m.M
	h = s
	goto g
}
func Fn3900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, n, c, C, D, E, o, d, F, G, p, H, I, q, g, J int32
	var K, L, r, N, h, s, t, O, P, i, u, Q, R, e, S, v int32
	var b, w, j, T, U, x, V, y, z, f, k, A, l int32
	var W, X, Y, Z, aa int64
	_ = I
	B = m.G0
	n = 16
	c = B - n
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(C+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l2+n)))
	o = D + E
	d = o + 1
	F = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if d <= F {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	p = Fn2364(m, G, d<<2)
	a = m.M
	if p != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = Fn1132(m, H)
	a = m.M
	l = -1
b:
	m.G0 = c + 16
	return l
a:
	P = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	i = *(*int32)(unsafe.Add(a, uint32(P+28)))
	u = 8
	Q = *(*int32)(unsafe.Add(a, uint32(l2+u)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+o<<2)))
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = X
	e = -1
	S = m.G0
	v = 16
	b = S - v
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
	w = i + u
	Y = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	j = i + v
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	U = Fn3828(m, b, T+1)
	a = m.M
	if U == e {
		k = e
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = V
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = y + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z == 0 {
		k = e
		goto c
	}
	f = x + y*44
	*(*int32)(unsafe.Add(a, uint32(f))) = l3
	*(*int32)(unsafe.Add(a, uint32(f+4))) = R
	Z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f+8))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f+16))) = aa
	k = 0
c:
	m.G0 = b + 16
	if k == -1 {
		goto e
	}
	A = 0
f:
	l = A
	goto b
d:
	q = l2 + 8
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	g = l2 + 12
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	if d <= J {
		goto a
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	L = *(*int32)(unsafe.Add(a, uint32(K+28)))
	r = L + 20
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	h = N + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	if h == -1 {
		l = -1
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = s + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(O+s<<2))) = h
	if t < d {
		goto g
	}
	goto a
e:
	A = e
	goto f
}
func Fn3962(m *base.Module) int32 {
	a := m.M
	var j, d, e, E, F, k, l, g, n, o, G, H, p, q, c, r int32
	var I, b, h, s, t, u, v, w, x, y, z, A, i, B, J, C int32
	var K, f int32
	var D int64
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if e == j {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = F + -1
	Fn2197(m, e)
	a = m.M
	b = e
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = D
	*(*int64)(unsafe.Add(a, uint32(b+8))) = D
	h = *(*int32)(unsafe.Add(a, _consts[13]))
	s = h + 114792
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70]))) = t + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	if s != 0 {
		goto f
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		f = u
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		f = u
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return f
c:
	k = 20233072
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[66]))
	n = *(*int32)(unsafe.Add(a, _consts[67]))
	if g&4 == l {
		q = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[68]))
	G = *(*int32)(unsafe.Add(a, uint32(o+16)))
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = G + H
	q = n + p<<2 + (p+3)&-4 + 4
g:
	c = Fn4221(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = r + 1
h:
	Fn2197(m, c)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if I&4 == 0 {
		goto b
	}
	Fn1893(m, c, k)
	a = m.M
b:
	if c == 0 {
		f = j
		goto a
	}
	b = c
	goto d
f:
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	B = b + -4
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | J&3
	C = x + 3824
	K = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = i
	f = b
	goto a
}
func Fn3995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, c, f, r, g, e, h, i, j, k, s int32
	var t, u, v, d int32
	_ = q
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20233416 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		r = Fn4294(m, c, l1, b+12)
		a = m.M
		g = r + -1
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if e == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
		k = 0
		if g < k {
			d = k
		} else {
			if g != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(b)+12))
				d = v
			} else {
				s = 0
				t = *(*int32)(unsafe.Add(a, _consts[72]))
				u = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4107(m, u, t, l1)
				a = m.M
				d = s
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[6]))
		q = Fn4103(m, p, 16981179, b)
		a = m.M
		d = o
	}
	m.G0 = b + 16
	return d
}
func Fn4164(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, q, f, d, r, s, g, h, t, b, i, j, k, l, u int32
	var n, v, o, w, x, y, p int32
	_ = y
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if e < 1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+12)))
	f = q + e<<5 + -32
	if f == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[73])))
	if r&8 != 0 {
		goto a
	}
	if uint32(d+-103) < 2 {
		goto a
	}
	if d == 33 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if s != -1 {
		goto a
	}
	return 0
c:
	return p
a:
	b = Fn2363(m, 1, 56)
	a = m.M
	if b == 0 {
		goto d
	}
	i = 4
	j = b + i
	k = -1
	*(*int32)(unsafe.Add(a, uint32(j))) = k
	l = l0 + 12
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	n = l0 + i
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(n))) = b
	o = l0 + 8
	w = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	*(*int32)(unsafe.Add(a, uint32(w+16))) = b
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == -1 {
		p = 0
		goto c
	}
	h = c + 4
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != -1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = -1
	return 0
d:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Fn1132(m, x)
	a = m.M
	p = -1
	goto c
}
func Fn4170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, f, g, k, l, n, o, e, h, p, d, q, r, i, b int32
	_ = l
	j = m.G0
	c = j - 16
	m.G0 = c
	switch l0 + -80 {
	case 0:
		goto b
	case 1:
		goto c
	default:
	case 13:
		goto d
	}
e:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, r, 16794598)
	a = m.M
	b = q
a:
	m.G0 = c + 16
	return b
f:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	b = d
	goto a
g:
	p = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d = *(*int32)(unsafe.Add(a, uint32(p+l1<<2)))
	if d != 0 {
		goto f
	}
	goto e
b:
	o = *(*int32)(unsafe.Add(a, _consts[13]))
	e = *(*int32)(unsafe.Add(a, uint32(o+l1<<2)+uint32(_consts[74])))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto a
d:
	n = Fn1648(m, l1)
	a = m.M
	b = n
	goto a
c:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l1 < f {
		goto h
	}
	if l1 < g {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	l = Fn4103(m, k, 17033223, c)
	a = m.M
	b = f
	goto a
}
func Fn4290(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, B, i, f, j, k, C, D, l, n, b, o, E, p, q, r int32
	var s, t, g, u, F, v, G, c, w, d, x, y, e, z, A int32
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	i = 20235716
	f = *(*int32)(unsafe.Add(a, _consts[75]))
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if f&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[77]))
		C = *(*int32)(unsafe.Add(a, uint32(k+16)))
		D = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = C + D
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4221(m, n, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[78]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[78])) = o + 1
		}
		Fn2197(m, b)
		a = m.M
		E = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
		if E&4 == 0 {
		} else {
			Fn1893(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		p = 0
		base.MemoryFill(m, b+8, p, int32(128))
		q = *(*int32)(unsafe.Add(a, _consts[13]))
		r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
		s = r + 4
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(t))) = g
		u = b + -4
		F = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = t | F&3
		*(*int32)(unsafe.Add(a, uint32(b+136))) = B
		v = q + 3824
		G = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = r
		*(*int32)(unsafe.Add(a, uint32(s))) = g
		c = p
		for {
			w = l0 + c
			d = *(*int32)(unsafe.Add(a, uint32(w+8)))
			if d == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < x {
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = x + 1
				}
			}
			y = b + c
			*(*int32)(unsafe.Add(a, uint32(y+8))) = d
			e = *(*int32)(unsafe.Add(a, uint32(w+12)))
			if e == 0 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < z {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(y+12))) = e
			A = c + 8
			if A != 128 {
				c = A
				continue
			}
			break
			break
		}
	}
	return b
}
func Fn4360(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, p, G, d, H, j, I, J, K, k, q, L, f, r, s, l int32
	var N, h, t, u, b, v, g, w, x, y, i, n, c, z, A, B int32
	var C, o, O, D, P, E, Q, R, e int32
	F = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	j = *(*int32)(unsafe.Add(a, uint32(H+3848)))
	if j != 0 {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4115(m, p, J, 16844668)
	a = m.M
	b = I
b:
	m.G0 = d + 16
	if b == 0 {
		e = F
		goto a
	}
	v = 0
	g = Fn3353(m, 20228184, b, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	if g == 0 {
		e = v
		goto a
	}
	y = 0
	i = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if i == 20198636 {
		c = y
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if n < 1 {
		c = y
		goto f
	}
	if 1073741823 < uint32(n) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
i:
	c = i
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto g
	}
	Fn2144(m, g)
	a = m.M
g:
	if c == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		e = c
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		e = c
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return c
a:
	return e
h:
	K = Fn508(m, j, l0, d+12)
	a = m.M
	if K < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if q == 20198044 {
		b = k
		goto b
	}
	L = Fn2627(m, q, 20198044)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L != 0 {
		b = f
		goto b
	}
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	l = Fn2091(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	if l == 0 {
		goto c
	}
	N = Fn510(m, j, l0, l)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if N == 0 {
		b = h
		goto b
	}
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
	b = 0
	goto b
j:
	o = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if D == o {
		E = o
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = P
k:
	if E != 0 {
		e = o
		goto a
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, R, 16923374)
	a = m.M
	e = Q
	goto a
}
func Fn4387(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, S, e, s, T, U, b, t, u, p, v, w, x, c, y, V int32
	var z, n, A, B, q, W, f, C, X, Y, g, h, D, Z, i, aa int32
	var E, F, G, H, I, ab, J, o, K, L, l, N, ac, j, ad, O int32
	var P, ae, af, r, ag, ah, Q, R, d int32
	_ = ah
	k = 0
	S = m.G0
	e = S - 32
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = m.G0
	b = U - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s + T
	t = Fn1558(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == k {
		c = k
	} else {
		u = Fn4621(m, b+12)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+40))
		v = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = w
			if w != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if x == 0 {
			c = u
		} else {
			Fn2365(m, x)
			a = m.M
			c = u
		}
	}
	m.G0 = b + 48
	if c != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if ae != 20157512 {
			af = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
			r = 0
			ag = *(*int32)(unsafe.Add(a, _consts[6]))
			ah = Fn4103(m, ag, 16801038, e+16)
			a = m.M
			Q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < Q {
				d = r
			} else {
				R = Q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = R
				if R != 0 {
					d = r
				} else {
					Fn2144(m, c)
					a = m.M
					d = r
				}
			}
		} else {
			d = c
		}
	} else {
		y = 0
		V = *(*int32)(unsafe.Add(a, _consts[0]))
		z = V + 88
		n = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = y
		if n == y {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(n)))
			if 1073741823 < A {
			} else {
				B = A + -1
				*(*int32)(unsafe.Add(a, uint32(n))) = B
				if B != 0 {
				} else {
					Fn2144(m, n)
					a = m.M
				}
			}
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(e))) = q
		W = m.G0
		f = W - 48
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = e
		C = f + 12
		Fn2994(m, C)
		a = m.M
		X = Fn3065(m, C, 16945859, e)
		a = m.M
		if -1 < X {
			Y = Fn3011(m, f+12)
			a = m.M
			g = Y
		} else {
			Fn2998(m, f+12)
			a = m.M
			g = 0
		}
		m.G0 = f + 48
		if g == 0 {
			I = 0
			ab = *(*int32)(unsafe.Add(a, _consts[0]))
			J = ab + 88
			o = *(*int32)(unsafe.Add(a, uint32(J)))
			*(*int32)(unsafe.Add(a, uint32(J))) = I
			if o == I {
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < K {
				} else {
					L = K + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = L
					if L != 0 {
					} else {
						Fn2144(m, o)
						a = m.M
					}
				}
			}
			l = 0
			N = *(*int32)(unsafe.Add(a, _consts[0]))
			ac = *(*int32)(unsafe.Add(a, _consts[79]))
			j = Fn4143(m, N, ac, l, q, l, l)
			a = m.M
			if j == l {
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(j+4)))
				Fn4107(m, N, ad, j)
				a = m.M
				O = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < O {
				} else {
					P = O + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = P
					if P != 0 {
					} else {
						Fn2144(m, j)
						a = m.M
					}
				}
			}
			d = l
		} else {
			h = 0
			D = *(*int32)(unsafe.Add(a, _consts[0]))
			Z = *(*int32)(unsafe.Add(a, _consts[79]))
			i = Fn4143(m, D, Z, g, q, h, h)
			a = m.M
			if i == h {
			} else {
				aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
				Fn4107(m, D, aa, i)
				a = m.M
				E = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < E {
				} else {
					F = E + -1
					*(*int32)(unsafe.Add(a, uint32(i))) = F
					if F != 0 {
					} else {
						Fn2144(m, i)
						a = m.M
					}
				}
			}
			G = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < G {
				d = h
			} else {
				H = G + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = H
				if H != 0 {
					d = h
				} else {
					Fn2144(m, g)
					a = m.M
					d = h
				}
			}
		}
	}
	m.G0 = e + 32
	return d
}
func Fn4424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, f, g, O, P, p, d, q, r, s, t, i, u, Q, v int32
	var R, b, S, w, j, k, x, T, U, y, V, c, z, A, B, W int32
	var X, C, Y, D, l, Z, aa, n, E, F, G, H, I, J, K, L int32
	var N, e int32
	h = 0
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	if g == o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = P + -1
	Fn2197(m, g)
	a = m.M
	d = g
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[13]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = d + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = d + -4
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | Q&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = h
	*(*int32)(unsafe.Add(a, uint32(d+8))) = h
	v = q + 3824
	R = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	b = d
j:
	if b == 0 {
		e = h
		goto a
	}
	S = 0
	w = *(*int32)(unsafe.Add(a, _consts[80]))
	if w == S {
		goto b
	}
	j = w
	k = 20429508
k:
	x = Fn12685(m, j)
	a = m.M
	if -1 < x {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, U, 16900328)
	a = m.M
	c = T
m:
	if c != 0 {
		goto n
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		e = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		J = b
		goto c
	}
	e = z
a:
	return e
o:
	b = o
	goto j
h:
	p = Fn4220(m, 20187664)
	a = m.M
	if p == 0 {
		goto o
	}
	d = p
	goto i
b:
	e = b
	goto a
p:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if N != 0 {
		j = N
		k = k + 4
		goto k
	}
	goto b
c:
	Fn2144(m, J)
	a = m.M
	return 0
n:
	if c == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+84)))
	if X&33554432 == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = C + 1
q:
	Y = *(*int32)(unsafe.Add(a, uint32(b+16)))
	D = b + 8
	l = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y <= l {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = l + 1
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(Z+l<<2))) = c
	n = 0
f:
	if -1 < n {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		e = G
		goto a
	}
	J = c
	goto c
l:
	y = 0
	V = Fn3050(m, j, x, 1, y, y)
	a = m.M
	c = V
	goto m
e:
	Fn4147(m, 16960581, 569)
	a = m.M
	n = -1
	goto f
r:
	aa = Fn1566(m, b, c)
	a = m.M
	n = aa
	goto f
}
func Fn4573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, t, u, j, f, v, g, w, k, x, l, y, n, c, o int32
	var p, h, z, A, q, d, r, s, b int32
	e = 0
	i = -1
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = m.G0
	j = 16
	f = u - j
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	v = Fn5018(m, t, 16925528, e, e)
	a = m.M
	m.G0 = f + j
	if v < 0 {
		b = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))))
	if w == 4 {
		goto c
	}
	k = 0
	x = Fn4604(m, g+114052, 1888, k)
	a = m.M
	if x < k {
		b = i
		goto a
	}
c:
	l = l0 + 72
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = l1
	n = l0 + 80
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = o + 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = 0
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82]))) = base.B2i32(l1 != h) - base.B2i32(y != h) + z
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	if A != 0 {
		goto d
	}
	q = h
e:
	d = Fn4511(m, 6, q)
	a = m.M
	if c == 0 {
		b = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		b = d
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		b = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	b = d
a:
	return b
d:
	q = 24607
	goto e
}
func Fn4648(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var i, j, k, e, a, b, g, o, c, d, h, l, n int32
	i = int32(*(*uint8)(unsafe.Add(f, uint32(l0))))
	j = l1 & 255
	if i == j {
		n = 0
		goto c
	}
	k = 0
	e = l0 + 1
	a = k
	b = k
	g = i
b:
	switch g & 255 {
	case 0:
		goto d
	default:
	case 9, 32, 35, 38, 44, 58:
		c = a
		d = b
		goto a
	case 40, 91, 123:
		goto e
	case 41, 93, 125:
		goto f
	}
	c = a
	d = b + base.B2i32(a == 0)
a:
	h = int32(*(*uint8)(unsafe.Add(f, uint32(e))))
	l = e + 1
	if 0 < c {
		e = l
		a = c
		b = d
		g = h
		goto b
	}
	if h&255 != j {
		e = l
		a = c
		b = d
		g = h
		goto b
	}
	n = d
c:
	return n
f:
	c = a + -1
	d = b
	goto a
e:
	c = a + 1
	d = b + base.B2i32(a == 0)
	goto a
d:
	o = *(*int32)(unsafe.Add(f, _consts[1]))
	Fn4116(m, o, 16802932)
	f = m.M
	return -1
}
func Fn4728(m *base.Module, l0 int32) {
	a := m.M
	var d, aL, aM, y, aN, G, H, aO, z, I, J, f, K, g, L, N int32
	var O, h, P, Q, c, i, R, S, j, T, U, k, V, W, l, X int32
	var Y, n, Z, aa, o, ab, ac, p, ad, ae, q, r, af, ag, s, ah int32
	var ai, aj, aP, aQ, ak, A, aR, aS, aT, t, aU, al, B, am, an, aV int32
	var ao, e, ap, aq, ar, C, aW, as, u, at, au, aX, av, aY, aZ, aw int32
	var a0, a1, a2, ax, a3, b, a4, a5, v, a6, ay, az, D, E, w, aA int32
	var aB, aC, a7, a8, a9, ba, aD, F, aE, bb, x, aF, aG, aH, bc, aI int32
	var bd, be, bf, bg int32
	var aJ, aK int64
	_, _, _ = aU, aV, a7
	d = l0 + 8
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	aM = *(*int32)(unsafe.Add(a, _consts[83]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn4086(m, y+5524, 0)
	a = m.M
	aN = Fn4809(m)
	a = m.M
	if y != aN {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(y+3720)))
		H = G + 956
		aO = *(*int32)(unsafe.Add(a, uint32(H)))
		if aO == 0 {
		} else {
			z = 0
			*(*int32)(unsafe.Add(a, uint32(H))) = z
			I = G + 964
			J = *(*int32)(unsafe.Add(a, uint32(I)))
			*(*int32)(unsafe.Add(a, uint32(I))) = z
			if J == z {
			} else {
				f = J
				for {
					K = *(*int32)(unsafe.Add(a, uint32(f+4)))
					g = *(*int32)(unsafe.Add(a, uint32(f+12)))
					if g == 0 {
					} else {
						L = *(*int32)(unsafe.Add(a, uint32(g)))
						if 1073741823 < L {
						} else {
							N = L + -1
							*(*int32)(unsafe.Add(a, uint32(g))) = N
							if N != 0 {
							} else {
								Fn2144(m, g)
								a = m.M
							}
						}
					}
					Fn2361(m, f)
					a = m.M
					if K != 0 {
						f = K
						continue
					}
					break
					break
				}
			}
		}
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84])))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84]))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Q
			if Q != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85])))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87])))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = W
			if W != 0 {
			} else {
				Fn2144(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = Y
			if Y != 0 {
			} else {
				Fn2144(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aa
			if aa != 0 {
			} else {
				Fn2144(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ac
			if ac != 0 {
			} else {
				Fn2144(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ae
			if ae != 0 {
			} else {
				Fn2144(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92])))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[92]))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ag
			if ag != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93]))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = ai
			if ai != 0 {
			} else {
				Fn2144(m, s)
				a = m.M
			}
		}
	}
	aj = l0 + 8
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn4412(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn4759(m, aQ, l0)
	a = m.M
	if aL != aM {
	} else {
		if l0 == 0 {
		} else {
			ak = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			A = *(*int32)(unsafe.Add(a, uint32(ak+3720)))
			aR = *(*int32)(unsafe.Add(a, uint32(A+908)))
			if aR != l0 {
			} else {
				aS = Fn4789(m, ak)
				a = m.M
				aT = *(*int32)(unsafe.Add(a, uint32(aS+152)))
				if aT == 0 {
				} else {
					Fn5015(m, 17054074, 0)
					a = m.M
				}
				t = 0
				aU = Fn5017(m, l0, 16837749, t, t)
				a = m.M
				Fn4109(m, l0)
				a = m.M
				al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94])))
				*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[94]))) = t
				if al == t {
				} else {
					B = al
					for {
						am = *(*int32)(unsafe.Add(a, uint32(B)))
						Fn2361(m, B)
						a = m.M
						if am != 0 {
							B = am
							continue
						}
						break
						break
					}
				}
			}
		}
		an = *(*int32)(unsafe.Add(a, _consts[95]))
		if an < 0 {
		} else {
			aV = Fn12338(m, an)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[95])) = -1
		}
		ao = *(*int32)(unsafe.Add(a, _consts[96]))
		if ao == 0 {
		} else {
			e = ao
			for {
				ap = e + 40
				aq = *(*int32)(unsafe.Add(a, uint32(ap)))
				ar = 0
				*(*int32)(unsafe.Add(a, uint32(ap))) = ar
				C = e + 20
				aW = *(*int32)(unsafe.Add(a, uint32(C)))
				if aW == ar {
				} else {
					as = e + 36
					u = *(*int32)(unsafe.Add(a, uint32(as)))
					if u == 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(as))) = 0
						at = *(*int32)(unsafe.Add(a, uint32(u)))
						if 1073741823 < at {
						} else {
							au = at + -1
							*(*int32)(unsafe.Add(a, uint32(u))) = au
							if au != 0 {
							} else {
								Fn2144(m, u)
								a = m.M
							}
						}
					}
				}
				aX = *(*int32)(unsafe.Add(a, uint32(e)))
				if aX == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e+8))) = 0
				}
				aJ = 0
				*(*int64)(unsafe.Add(a, uint32(C))) = aJ
				*(*int64)(unsafe.Add(a, uint32(C)+8)) = aJ
				av = 0
				*(*uint8)(unsafe.Add(a, uint32(e+16))) = uint8(av)
				*(*int32)(unsafe.Add(a, uint32(e+12))) = av
				if aq != 0 {
					e = aq
					continue
				}
				break
				break
			}
		}
		*(*int32)(unsafe.Add(a, _consts[96])) = 0
		aY = *(*int32)(unsafe.Add(a, _consts[97]))
		if aY != 0 {
		} else {
			aZ = 0
			aw = *(*int32)(unsafe.Add(a, _consts[98]))
			if aw == aZ {
			} else {
				Fn2361(m, aw)
				a = m.M
				a0 = 0
				*(*int32)(unsafe.Add(a, _consts[98])) = a0
			}
		}
		a1 = *(*int32)(unsafe.Add(a, _consts[99]))
		if a1 != 0 {
		} else {
			a2 = 0
			ax = *(*int32)(unsafe.Add(a, _consts[100]))
			if ax == a2 {
			} else {
				Fn2361(m, ax)
				a = m.M
				a3 = 0
				*(*int32)(unsafe.Add(a, _consts[100])) = a3
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2679(m, b)
	a = m.M
	Fn2682(m, b, 20226272)
	a = m.M
	Fn2682(m, b, 20227008)
	a = m.M
	Fn2682(m, b, 20227220)
	a = m.M
	Fn2548(m, b, 20537820)
	a = m.M
	Fn2548(m, b, 20537608)
	a = m.M
	Fn2548(m, b, 20538032)
	a = m.M
	Fn2548(m, b, 20538244)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101])))
	if a4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = 0
		Fn2682(m, b, 20234412)
		a = m.M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102])))
	if a5 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = 0
		Fn2682(m, b, 20234200)
		a = m.M
	}
	Fn1144(m, b)
	a = m.M
	Fn2548(m, b, 20515860)
	a = m.M
	Fn2548(m, b, 20516072)
	a = m.M
	Fn2548(m, b, 20538456)
	a = m.M
	Fn2548(m, b, 20536832)
	a = m.M
	v = 476
	for {
		if v == 432 {
		} else {
			a6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
			Fn2682(m, b, a6)
			a = m.M
		}
		ay = -4
		az = v + ay
		if az != ay {
			v = az
			continue
		}
		break
		break
	}
	D = 0
	for {
		E = b + D
		w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[104])))
		*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[105]))) = 0
		if w == 0 {
		} else {
			aA = *(*int32)(unsafe.Add(a, uint32(w)))
			if 1073741823 < aA {
			} else {
				aB = aA + -1
				*(*int32)(unsafe.Add(a, uint32(w))) = aB
				if aB != 0 {
				} else {
					Fn2144(m, w)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[106]))) = 0
		aC = D + 12
		if aC != 49152 {
			D = aC
			continue
		}
		break
		break
	}
	Fn3212(m, b)
	a = m.M
	a7 = Fn4809(m)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107])))
	Fn2361(m, a8)
	a = m.M
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = aK
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108])))
	Fn2361(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = aK
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
	if ba < 1 {
	} else {
		aD = 0
		F = aD
		aE = aD
		for {
			bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
			x = *(*int32)(unsafe.Add(a, uint32(bb+F)))
			if x == 0 {
			} else {
				aF = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < aF {
				} else {
					aG = aF + -1
					*(*int32)(unsafe.Add(a, uint32(x))) = aG
					if aG != 0 {
					} else {
						Fn2144(m, x)
						a = m.M
					}
				}
			}
			aH = aE + 1
			bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110])))
			if aH < bc {
				F = F + 4
				aE = aH
				continue
			}
			break
			break
		}
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = aI
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111])))
	Fn2365(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = aI
	be = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn2156(m, be+5792, 1)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn5217(m, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2371(m, bg)
	a = m.M
	return
}
func Fn4840(m *base.Module) {
	a := m.M
	var ak, al, b, y, z, am, A, s, an, B, c, ao, ap, aq, ar, as int32
	var at, au, av, C, aw, t, D, ax, E, d, F, G, H, e, ay, f int32
	var g, I, J, h, K, az, L, i, N, O, u, P, Q, R, v, aA int32
	var S, j, aB, aC, aD, aE, aF, aG, aH, aI, T, aJ, w, U, aK, V int32
	var k, W, X, Y, l, aL, n, o, Z, aa, p, ab, aM, ac, q, ad int32
	var ae, x, af, ag, ah, r, ai, aj int32
	_, _ = as, aF
	ak = 0
	al = m.G0
	b = al - 16
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = y + 88
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	A = 20299796
	s = b + 8
	an = m.G0
	B = 16
	c = an - B
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, _consts[112]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&B != 0 {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[0]))
		av = *(*int32)(unsafe.Add(a, uint32(au+8)))
		C = *(*int32)(unsafe.Add(a, uint32(av+3840)))
		if C != 0 {
			aw = Fn1799(m, C, A, s)
			a = m.M
			t = aw
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = 0
			t = at
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[6]))
		as = Fn4103(m, ar, 17050044, c)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = aq
		t = -1
	}
	m.G0 = c + 16
	if -1 < t {
	} else {
		D = 0
		ax = *(*int32)(unsafe.Add(a, _consts[0]))
		E = ax + 88
		d = *(*int32)(unsafe.Add(a, uint32(E)))
		*(*int32)(unsafe.Add(a, uint32(E))) = D
		if d == D {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < F {
			} else {
				G = F + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = G
				if G != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
	} else {
		e = 0
		ay = m.G0
		f = ay - 16
		m.G0 = f
		*(*int32)(unsafe.Add(a, uint32(f)+12)) = H
		g = Fn873(m, 20290124, f+12, -2147483647, e)
		a = m.M
		if g != 0 {
			I = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < I {
				h = e
			} else {
				J = I + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = J
				if J != 0 {
					h = e
				} else {
					Fn2144(m, g)
					a = m.M
					h = e
				}
			}
		} else {
			h = -1
		}
		m.G0 = f + 16
		if -1 < h {
		} else {
			K = 0
			az = *(*int32)(unsafe.Add(a, _consts[0]))
			L = az + 88
			i = *(*int32)(unsafe.Add(a, uint32(L)))
			*(*int32)(unsafe.Add(a, uint32(L))) = K
			if i == K {
			} else {
				N = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < N {
				} else {
					O = N + -1
					*(*int32)(unsafe.Add(a, uint32(i))) = O
					if O != 0 {
					} else {
						Fn2144(m, i)
						a = m.M
					}
				}
			}
		}
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		P = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(u))) = Q
			if Q != 0 {
			} else {
				Fn2144(m, u)
				a = m.M
			}
		}
	}
	R = 20299852
	v = b + 12
	aA = m.G0
	S = 16
	j = aA - S
	m.G0 = j
	aB = *(*int32)(unsafe.Add(a, _consts[113]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&S != 0 {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[0]))
		aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
		T = *(*int32)(unsafe.Add(a, uint32(aI+3840)))
		if T != 0 {
			aJ = Fn1799(m, T, R, v)
			a = m.M
			w = aJ
		} else {
			*(*int32)(unsafe.Add(a, uint32(v))) = 0
			w = aG
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = R
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[6]))
		aF = Fn4103(m, aE, 17050044, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = aD
		w = -1
	}
	m.G0 = j + 16
	if -1 < w {
	} else {
		U = 0
		aK = *(*int32)(unsafe.Add(a, _consts[0]))
		V = aK + 88
		k = *(*int32)(unsafe.Add(a, uint32(V)))
		*(*int32)(unsafe.Add(a, uint32(V))) = U
		if k == U {
		} else {
			W = *(*int32)(unsafe.Add(a, uint32(k)))
			if 1073741823 < W {
			} else {
				X = W + -1
				*(*int32)(unsafe.Add(a, uint32(k))) = X
				if X != 0 {
				} else {
					Fn2144(m, k)
					a = m.M
				}
			}
		}
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y == 0 {
	} else {
		l = 0
		aL = m.G0
		n = aL - 16
		m.G0 = n
		*(*int32)(unsafe.Add(a, uint32(n)+12)) = Y
		o = Fn873(m, 20290124, n+12, -2147483647, l)
		a = m.M
		if o != 0 {
			Z = *(*int32)(unsafe.Add(a, uint32(o)))
			if 1073741823 < Z {
				p = l
			} else {
				aa = Z + -1
				*(*int32)(unsafe.Add(a, uint32(o))) = aa
				if aa != 0 {
					p = l
				} else {
					Fn2144(m, o)
					a = m.M
					p = l
				}
			}
		} else {
			p = -1
		}
		m.G0 = n + 16
		if -1 < p {
		} else {
			ab = 0
			aM = *(*int32)(unsafe.Add(a, _consts[0]))
			ac = aM + 88
			q = *(*int32)(unsafe.Add(a, uint32(ac)))
			*(*int32)(unsafe.Add(a, uint32(ac))) = ab
			if q == ab {
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(q)))
				if 1073741823 < ad {
				} else {
					ae = ad + -1
					*(*int32)(unsafe.Add(a, uint32(q))) = ae
					if ae != 0 {
					} else {
						Fn2144(m, q)
						a = m.M
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		af = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(x))) = ag
			if ag != 0 {
			} else {
				Fn2144(m, x)
				a = m.M
			}
		}
	}
	ah = y + 88
	r = *(*int32)(unsafe.Add(a, uint32(ah)))
	*(*int32)(unsafe.Add(a, uint32(ah))) = am
	if r == 0 {
	} else {
		ai = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < ai {
		} else {
			aj = ai + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = aj
			if aj != 0 {
			} else {
				Fn2144(m, r)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn4898(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var r, s, D, c, d, t, e, u, j, v, k int32
	var E, l, f, n, o, w, g, x, h, i, p, y, z, b, q, A int64
	var B, C int64
	r = 8
	s = l0 + r
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	E = *(*int64)(unsafe.Add(a, uint32(D+r)))
	if !(1 <= l1-E) {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	l = *(*int64)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if d == 0 {
		b = l
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d == 1 {
		i = l
		v = 0
		goto b
	}
	e = t
	f = l
	u = 0
c:
	n = *(*int64)(unsafe.Add(a, uint32(e+64)))
	o = *(*int64)(unsafe.Add(a, uint32(e)))
	if o-f < 0 {
		goto d
	}
	w = f
e:
	if o != 0 {
		goto f
	}
	g = f
g:
	if n-g < 0 {
		goto h
	}
	x = g
i:
	if n != 0 {
		goto j
	}
	h = g
k:
	j = u + 2
	if d&-2 != j {
		e = e + 128
		f = h
		u = j
		goto c
	}
	if d&1 == 0 {
		b = h
		goto a
	}
	i = h
	v = j
b:
	p = *(*int64)(unsafe.Add(a, uint32(t+v<<6)))
	if p-i < 0 {
		goto l
	}
	y = i
m:
	if p != 0 {
		goto n
	}
	z = i
o:
	b = z
a:
	k = c + 8
	q = *(*int64)(unsafe.Add(a, uint32(k)))
	if q-b < 0 {
		goto p
	}
	C = q
q:
	return base.B2i32(l1-C < 1)
d:
	w = o
	goto e
f:
	g = w
	goto g
h:
	x = n
	goto i
j:
	h = x
	goto k
l:
	y = p
	goto m
n:
	z = y
	goto o
p:
	A = *(*int64)(unsafe.Add(a, uint32(k)))
	if A == q {
		goto r
	}
	B = A
s:
	*(*int64)(unsafe.Add(a, uint32(k))) = B
	C = b
	goto q
r:
	B = b
	goto s
}
func Fn4922(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, e, b, h, i, j, c, k, l, n, f, o, p int32
	g = m.G0
	d = g - 16
	m.G0 = d
	e = l0 & -2
	b = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b != 20150792 {
		goto c
	}
	c = 211
a:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(c)
	k = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(k)
d:
	m.G0 = d + 16
	return
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[114]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	f = l1 + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o&7<<1)+uint32(_consts[115]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	goto d
c:
	if b == 20189268 {
		c = 212
		goto a
	}
	if b == 20187664 {
		c = 213
		goto a
	}
	if e == 20198636 {
		c = 214
		goto a
	}
	if b == 20225472 {
		c = 215
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if h&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = Fn2672(m, b, 1917, d+12)
	a = m.M
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = j
	c = 210
	goto a
}
func Fn4970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, G, H, k, d, l, I, n, J, o, K, e, p int32
	var f, q, L, r, N, s, O, g, t, P, Q, R, u, S, b, v int32
	var T, U, w, V, W, X, Y, Z, x, y, z, A, h, B, aa, C int32
	var ab, ac, i, ad, ae, j int32
	var af, ag int64
	D = m.G0
	c = D - 16
	m.G0 = c
	if l2&134 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	switch l4 + -2 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	if uint32(l2) < 1024 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(S+36)))
	if b == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if v == 20213584 {
		goto l
	}
	T = Fn2627(m, v, 20213584)
	a = m.M
	if T == 0 {
		goto m
	}
l:
	U = Fn2470(m, b, l1)
	a = m.M
	i = U
d:
	if i < 0 {
		j = 0
		goto e
	}
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ag
	ae = Fn4969(m, l0, l1, l2, ad, c)
	a = m.M
	j = ae
e:
	m.G0 = c + 16
	return j
f:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4116(m, Q, t)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4157(m, R, H, F+u, G, E+u)
	a = m.M
	j = P
	goto e
k:
	p = 16966298
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if q&64 == f {
		g = f
		goto g
	}
	L = Fn12685(m, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if L != r {
		g = f
		goto g
	}
	if q&32 == 0 {
		goto n
	}
	s = l1 + 20
o:
	O = Fn12675(m, s, p, r)
	a = m.M
	g = base.B2i32(O == 0)
g:
	if g == 0 {
		goto a
	}
	t = 16966284
	goto f
j:
	k = 16966298
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l&64 == d {
		e = d
		goto h
	}
	I = Fn12685(m, k)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if I != n {
		e = d
		goto h
	}
	if l&32 == 0 {
		goto p
	}
	o = l1 + 20
q:
	K = Fn12675(m, o, k, n)
	a = m.M
	e = base.B2i32(K == 0)
h:
	if e == 0 {
		goto a
	}
	t = 16966257
	goto f
p:
	J = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	o = J
	goto q
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	s = N
	goto o
m:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if w == 20214160 {
		goto r
	}
	V = Fn2627(m, w, 20214160)
	a = m.M
	if V == 0 {
		goto i
	}
r:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if W != 1 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if X != 20214160 {
		goto b
	}
	Y = Fn4225(m, b)
	a = m.M
	if Y != 0 {
		goto b
	}
	Z = Fn4225(m, l1)
	a = m.M
	if Z == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[13]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	B = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | aa&3
	C = x + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = h
b:
	ac = Fn2470(m, b, l1)
	a = m.M
	i = ac
	goto d
i:
	Fn4147(m, 16960608, 3121)
	a = m.M
	i = -1
	goto d
}
func Fn4986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var d, u, v, e int32
	_, _, _, _ = i, l, o, q
	f = m.G0
	b = f - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c+40)))
	switch g + -3 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		e = 1
	}
f:
	m.G0 = b + 64
	return e
a:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l2+20)))
	t = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	d = 1
	u = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	v = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	Fn4157(m, r, s, t+d, u, v+d)
	a = m.M
	e = 0
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[116]))
	q = Fn4103(m, p, 16959491, b+48)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[116]))
	o = Fn4103(m, n, 16847336, b+32)
	a = m.M
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, _consts[116]))
	l = Fn4103(m, k, 16858603, b+16)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, _consts[116]))
	i = Fn4103(m, h, 16880957, b)
	a = m.M
	goto a
}
func Fn5005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, b, i, z, f, j, c, k, l, n, o, d, p, q, g, r int32
	var A, s, B, t, C, h, D, E, F, u, v, G, H, w, x, I int32
	var e int32
	var J, K int64
	y = m.G0
	b = y - 32
	m.G0 = b
	i = 1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if z < i {
		e = i
		goto a
	}
	f = l1 + 8
	j = 0
d:
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	l = *(*int32)(unsafe.Add(a, uint32(c+20)))
	n = 16
	o = *(*int32)(unsafe.Add(a, uint32(c+n)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(c+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	q = 16966298
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+n)))
	if r&64 == g {
		h = g
		goto b
	}
	A = Fn12685(m, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if A != s {
		h = g
		goto b
	}
	if r&32 == 0 {
		goto e
	}
	t = d + 20
f:
	C = Fn12675(m, t, q, s)
	a = m.M
	h = base.B2i32(C == 0)
b:
	if h == 0 {
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[116]))
	Fn4116(m, E, 16966257)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4157(m, F, k, o+u, l, p+u)
	a = m.M
	e = D
a:
	m.G0 = b + 32
	return e
c:
	e = 0
	goto a
g:
	v = 4
	G = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	H = Fn4969(m, l0, d, v, G, b)
	a = m.M
	if H == 0 {
		goto c
	}
	w = 1
	x = j + w
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if I <= x {
		e = w
		goto a
	}
	f = f + 4
	j = x
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(d+28)))
	t = B
	goto f
	goto c
}
func Fn5137(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, z, G, r, aC, t, u, aD, aE, H, g, I, J, K, L, N int32
	var A, O, aF, P, aG, e, B, aH, b, h, C, i, s, v, D, Q int32
	var aI, R, S, n, o, p, q, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, c, af, ag, ah, ai, aj, w, ak, al, x, d, am int32
	var aJ, aK, aL, aM, j, an, ao, k, ap, aq, aN, ar, as, at, au, E int32
	var av, l, aO, F, aw, y, ax, ay, az, aA int32
	_ = aN
	aB = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	G = z + 88
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	aC = 0
	t = *(*int32)(unsafe.Add(a, _consts[13]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	if u == aC {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[18]))) = aE + -1
	Fn2197(m, u)
	a = m.M
	g = u
u:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[13]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	A = g + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = A
	O = g + -4
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aF&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = I
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(g+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = I
	P = J + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(A))) = K
	*(*int32)(unsafe.Add(a, uint32(L))) = A
	e = g
v:
	if e == 0 {
		goto b
	}
	B = 0
	aH = m.G0
	b = aH - 64
	m.G0 = b
	h = Fn2567(m, B)
	a = m.M
	if h == B {
		f = B
		goto c
	}
	C = 0
	i = Fn3052(m, l0)
	a = m.M
	if i == C {
		goto i
	}
	s = Fn3107(m, l1)
	a = m.M
	if s == 0 {
		goto i
	}
	v = Fn740(m, 17086986, 8)
	a = m.M
	if v == 0 {
		R = s
		goto j
	}
	D = Fn740(m, 17086994, 2)
	a = m.M
	if D != 0 {
		goto w
	}
	n = v
	o = s
	p = C
	q = 0
k:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		goto l
	}
	Fn2144(m, h)
	a = m.M
l:
	if i == 0 {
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
	Fn2144(m, i)
	a = m.M
d:
	if o == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = Y
	if Y != 0 {
		goto e
	}
	Fn2144(m, o)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto f
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto f
	}
	Fn2144(m, n)
	a = m.M
f:
	if q == 0 {
		f = p
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		f = p
		goto c
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ac
	if ac != 0 {
		f = p
		goto c
	}
	Fn2144(m, q)
	a = m.M
	f = p
c:
	m.G0 = b + 64
	if f != 0 {
		goto x
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	if r == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	av = E + 88
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	if l != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = r
m:
	return
t:
	H = Fn4220(m, 20190240)
	a = m.M
	if H != 0 {
		g = H
		goto u
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto v
x:
	c = Fn1402(m, z, f, e, 0)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		goto n
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto n
	}
	Fn2144(m, e)
	a = m.M
n:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto o
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto o
	}
	Fn2144(m, f)
	a = m.M
o:
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = l2
	aj = z + 88
	w = *(*int32)(unsafe.Add(a, uint32(aj)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = r
	if w == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto g
	}
	Fn2144(m, w)
	a = m.M
g:
	x = Fn4125(m)
	a = m.M
	d = Fn1098(m, x)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	aK = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if d == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 20429180 {
		goto A
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aM == 20184124 {
		goto B
	}
A:
	Fn4147(m, 16961259, 86)
	a = m.M
	k = 0
p:
	if d == 0 {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto h
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	if k != 0 {
		goto C
	}
	Fn4131(m, x)
	a = m.M
D:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto q
	}
	Fn2144(m, c)
	a = m.M
q:
	return
j:
	S = 0
	n = S
	o = R
	p = C
	q = S
	goto k
i:
	R = 0
	goto j
w:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	Q = 20268832
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aI = Fn921(m, b)
	a = m.M
	n = v
	o = s
	p = aI
	q = D
	goto k
B:
	j = Fn4220(m, 20429180)
	a = m.M
	if j == 0 {
		k = 0
		goto p
	}
	if d == 0 {
		goto r
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
r:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = d
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
E:
	*(*int32)(unsafe.Add(a, uint32(j+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(j+16))) = aK - aJ&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(j+12))) = c
	Fn4215(m, j)
	a = m.M
	k = j
	goto p
C:
	aN = Fn1099(m, x, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		goto s
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = as
	if as != 0 {
		goto s
	}
	Fn2144(m, k)
	a = m.M
s:
	Fn4105(m, x)
	a = m.M
	goto D
a:
	goto m
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if aO == 0 {
		goto F
	}
	F = E + 88
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aw
	Fn1104(m, l, r)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	if y == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto a
	}
	Fn2144(m, y)
	a = m.M
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(E+88))) = r
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, l)
	a = m.M
	goto a
}
func Fn5238(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, ai, b, s, I, aj, t, ak, al, am, J, l, an, ao, g, u int32
	var K, L, ap, aq, N, O, P, Q, R, n, h, v, w, S, x, y int32
	var z, A, B, T, U, V, ar, C, o, D, E, as, at, au, W, av int32
	var F, X, aw, G, c, ax, ay, az, Y, p, k, aA, aB, i, Z, q int32
	var aC, aa, d, ab, aD, j, ac, r, aE, ad, e, aF, f int32
	var ae, af, ag, ah int64
	_, _ = aw, aF
	H = 0
	ai = m.G0
	b = ai - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	s = 16
	I = b + s
	aj = m.G0
	t = aj - s
	m.G0 = t
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	al = Fn5018(m, ak, 16889973, 16897676, I)
	a = m.M
	m.G0 = t + s
	if al < 0 {
		f = H
		goto a
	}
	am = m.G0
	J = 16
	l = am - J
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l1
	an = Fn12606(m, b+34, l+12, 10, 0)
	a = m.M
	m.G0 = l + J
	if uint32(an) < 10 {
		goto l
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	f = ao
a:
	m.G0 = b + 48
	return f
l:
	g = 0
	u = b + 44
	K = 1
	L = 2
	ap = *(*int32)(unsafe.Add(a, _consts[118]))
	if ap < 1 {
		goto m
	}
	aq = Fn3128(m, l0, u, g, g, K, L)
	a = m.M
	o = aq
d:
	if o != 0 {
		f = g
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if D == 0 {
		f = g
		goto a
	}
	E = b + 34
	as = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	at = Fn12674(m, 16961944, as, 4)
	a = m.M
	if at != 0 {
		goto n
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	c = au
o:
	Fn2361(m, D)
	a = m.M
	if c == 0 {
		f = g
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if -1 < ax {
		goto p
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+56))
	p = ay
h:
	if -1 < p {
		k = p
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 8
	k = -1
q:
	aA = 0
	aB = m.G0
	i = aB - 32
	m.G0 = i
	switch aA {
	case 0:
		d = 1
		goto b
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	default:
	case 6, 7, 8:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
e:
	d = -1
b:
	m.G0 = i + 32
	if d < 0 {
		goto i
	}
	ab = d | 1
	if ab != d {
		goto v
	}
	f = c
	goto a
f:
	o = C
	goto d
j:
	Fn2361(m, h)
	a = m.M
	C = -2
	goto f
w:
	ar = Fn5228(m, l0, u, g, g, K, L)
	a = m.M
	C = ar
	goto f
m:
	N = *(*int32)(unsafe.Add(a, _consts[119]))
	if N != -1 {
		P = N
		goto x
	}
	O = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = O
	P = O
x:
	if P == 0 {
		goto w
	}
	Q = 1
	switch Q {
	case 0:
		goto y
	case 1:
		R = Q
	default:
		C = -3
		goto f
	}
z:
	n = Fn12700(m, l0)
	a = m.M
	h = Fn2358(m, n+1)
	a = m.M
	if h != 0 {
		goto A
	}
	o = -1
	goto d
y:
	R = 0
	goto z
A:
	if n == 0 {
		U = h
		goto B
	}
	if R != 0 {
		goto C
	}
	v = l0
	w = 0
D:
	S = *(*int32)(unsafe.Add(a, uint32(v)))
	if 127 < S {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(h+w))) = uint8(S)
	x = w + 1
	if n != x {
		v = v + 4
		w = x
		goto D
	}
	T = x
E:
	U = h + T
B:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	o = V
	goto d
C:
	y = l0
	z = 0
F:
	A = *(*int32)(unsafe.Add(a, uint32(y)))
	if A < 128 {
		goto G
	}
	if A&2147483520 != 56448 {
		goto j
	}
G:
	*(*uint8)(unsafe.Add(a, uint32(h+z))) = uint8(A)
	B = z + 1
	if n != B {
		y = y + 4
		z = B
		goto F
	}
	T = B
	goto E
n:
	W = 0
	av = Fn12627(m, E)
	a = m.M
	F = Fn12421(m, D, av)
	a = m.M
	if F < W {
		G = W
		goto k
	}
	X = Fn12608(m, F, E)
	a = m.M
	if X != 0 {
		G = X
		goto k
	}
	aw = Fn12338(m, F)
	a = m.M
	G = 0
k:
	c = G
	goto o
i:
	aF = Fn12617(m, c)
	a = m.M
	f = 0
	goto a
p:
	az = Fn12614(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az == 0 {
		p = Y
		goto h
	}
	Fn12615(m, c)
	a = m.M
	p = Y
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[117])) = 58
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	aC = *(*int32)(unsafe.Add(a, 0))
	aa = Fn12347(m, k, aC&4095)
	a = m.M
	if aa != 0 {
		goto H
	}
	d = 0
	goto b
s:
	Z = Fn12346(m, k, i+8)
	a = m.M
	if Z == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = Z
	goto e
r:
	d = 0
	goto b
I:
	ae = *(*int64)(unsafe.Add(a, uint32(i)+16))
	af = ae & 64
	q = int32(*(*uint16)(unsafe.Add(a, uint32(i)+10)))
	if ae&16386 == 0 {
		goto J
	}
	if af == 0 {
		goto K
	}
	d = q | 335544320
	goto b
J:
	if af == 0 {
		goto L
	}
	d = q | 268435456
	goto b
K:
	d = q | 67108864
	goto b
L:
	d = q | 134217728
	goto b
H:
	*(*int32)(unsafe.Add(a, _consts[117])) = aa
	goto e
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	aD = m.G0
	j = aD - 32
	m.G0 = j
	switch int32(1) {
	case 0:
		e = 2
		goto c
	case 1:
		goto M
	case 2:
		goto N
	case 3:
		goto O
	default:
	case 6, 7, 8:
		goto P
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
g:
	e = -1
c:
	m.G0 = j + 32
	if e <= -1 {
		goto i
	}
	f = c
	goto a
P:
	*(*int32)(unsafe.Add(a, _consts[117])) = 58
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = Fn12347(m, k, aE&4095)
	a = m.M
	if ad != 0 {
		goto Q
	}
	e = 0
	goto c
N:
	ac = Fn12346(m, k, j+8)
	a = m.M
	if ac == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = ac
	goto g
M:
	e = 0
	goto c
R:
	ag = *(*int64)(unsafe.Add(a, uint32(j)+16))
	ah = ag & 64
	r = int32(*(*uint16)(unsafe.Add(a, uint32(j)+10)))
	if ag&16386 == 0 {
		goto S
	}
	if ah == 0 {
		goto T
	}
	e = r | 335544320
	goto c
S:
	if ah == 0 {
		goto U
	}
	e = r | 268435456
	goto c
T:
	e = r | 67108864
	goto c
U:
	e = r | 134217728
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[117])) = ad
	goto g
}
func Fn5243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, aw, b, s, N, O, ax, ay, P, Q, R, S, T, j, c, t int32
	var u, U, v, w, x, y, z, V, W, X, az, A, k, B, Y, aA int32
	var C, Z, aa, aB, aC, h, e, D, ab, f, ac, aD, aE, aF, ad, ae int32
	var af, aG, ag, ah, d, E, F, G, H, ai, aj, ak, al, l, I, J int32
	var am, an, aH, n, o, ao, p, q, aI, ap, K, L, r, aq, aJ, ar int32
	var as, at, au, av, aK, aL, g int32
	_, _ = aJ, aK
	i = 0
	aw = m.G0
	b = aw - 4128
	m.G0 = b
	s = b + 16
	N = 1
	O = 2
	ax = *(*int32)(unsafe.Add(a, _consts[118]))
	if ax < 1 {
		goto j
	}
	ay = Fn3128(m, l0, s, i, i, N, O)
	a = m.M
	k = ay
c:
	if k != 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if B != 0 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	g = -1
a:
	m.G0 = b + 4128
	return g
l:
	Y = 16
	aA = m.G0
	C = aA - Y
	m.G0 = C
	Z = Fn12405(m, B, C+12, 20539868, 20539872, 1)
	a = m.M
	aa = -1
	if Z != aa {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 44
	h = aa
n:
	m.G0 = C + 16
	Fn2361(m, B)
	a = m.M
	if h == -1 {
		g = h
		goto a
	}
	if h != 4096 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	g = -1
	goto a
d:
	k = A
	goto c
g:
	Fn2361(m, c)
	a = m.M
	A = -2
	goto d
p:
	az = Fn5228(m, l0, s, i, i, N, O)
	a = m.M
	A = az
	goto d
j:
	P = *(*int32)(unsafe.Add(a, _consts[119]))
	if P != -1 {
		R = P
		goto q
	}
	Q = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = Q
	R = Q
q:
	if R == 0 {
		goto p
	}
	S = 1
	switch S {
	case 0:
		goto r
	case 1:
		T = S
	default:
		A = -3
		goto d
	}
s:
	j = Fn12700(m, l0)
	a = m.M
	c = Fn2358(m, j+1)
	a = m.M
	if c != 0 {
		goto t
	}
	k = -1
	goto c
r:
	T = 0
	goto s
t:
	if j == 0 {
		W = c
		goto u
	}
	if T != 0 {
		goto v
	}
	t = l0
	u = 0
w:
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 127 < U {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(c+u))) = uint8(U)
	v = u + 1
	if j != v {
		t = t + 4
		u = v
		goto w
	}
	V = v
x:
	W = c + V
u:
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(X)
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	k = X
	goto c
v:
	w = l0
	x = 0
y:
	y = *(*int32)(unsafe.Add(a, uint32(w)))
	if y < 128 {
		goto z
	}
	if y&2147483520 != 56448 {
		goto g
	}
z:
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(y)
	z = x + 1
	if j != z {
		w = w + 4
		x = z
		goto y
	}
	V = z
	goto x
m:
	aB = *(*int32)(unsafe.Add(a, _consts[120]))
	aC = Fn12383(m, Z, aB, b+Y, 4096)
	a = m.M
	h = aC
	goto n
o:
	e = b + 16
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(e+h))) = uint8(D)
	ab = b + 4124
	f = b + 12
	ac = 2
	aD = *(*int32)(unsafe.Add(a, _consts[118]))
	if aD < 1 {
		goto A
	}
	aE = Fn12685(m, e)
	a = m.M
	aF = Fn3126(m, e, aE, ab, f, D, ac)
	a = m.M
	p = aF
e:
	if p != 0 {
		goto B
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121])))
	if q != 0 {
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	g = -1
	goto a
C:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aI) < uint32(l2) {
		goto D
	}
	Fn2361(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
	g = -1
	goto a
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if f == ao {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = (o - d) >> 2
E:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[121]))) = d
	p = 0
	goto e
b:
	p = n
	goto e
F:
	aH = Fn5220(m, e, ab, f, D, ac)
	a = m.M
	n = aH
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, _consts[119]))
	if ad != -1 {
		af = ad
		goto G
	}
	ae = Fn5222(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = ae
	af = ae
G:
	if af == 0 {
		goto F
	}
	aG = Fn12685(m, e)
	a = m.M
	switch int32(1) {
	case 0:
		goto H
	case 1:
		ag = 0
	default:
		n = -3
		goto b
	}
I:
	ah = aG + 1
	if uint32(ah) <= 536870911 {
		goto J
	}
	p = -1
	goto e
H:
	ag = 1
	goto I
J:
	d = Fn2358(m, ah<<2)
	a = m.M
	if d == 0 {
		n = -1
		goto b
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if E == 0 {
		o = d
		goto f
	}
	if ag != 0 {
		goto K
	}
	F = b + 17
	G = d
	H = E
L:
	ai = H & 255
	if base.I32_extend8_s(H) < 0 {
		goto M
	}
	aj = ai
N:
	*(*int32)(unsafe.Add(a, uint32(G))) = aj
	ak = G + 4
	al = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if al != 0 {
		F = F + 1
		G = ak
		H = al
		goto L
	}
	o = ak
	goto f
K:
	l = 0
	I = d
	J = E
O:
	if base.I32_extend8_s(J) < 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J & 255
	am = I + 4
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b+17+l))))
	if an == 0 {
		o = am
		goto f
	}
	l = l + 1
	I = am
	J = an
	goto O
M:
	aj = ai | 56320
	goto N
P:
	Fn2361(m, d)
	a = m.M
	if f == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
Q:
	n = -2
	goto b
D:
	ap = 0
	if l2 == ap {
		au = ap
		av = l1
		goto h
	}
	K = q
	L = l2
	r = l1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if aq != 0 {
		goto S
	}
	aJ = Fn12710(m, r, 0, L)
	a = m.M
T:
	Fn2361(m, q)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = aL
	goto a
h:
	aK = Fn12710(m, av, 0, au)
	a = m.M
	goto T
i:
	au = 0
	av = as
	goto h
S:
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	ar = 4
	as = r + ar
	at = L + -1
	if at != 0 {
		K = K + ar
		L = at
		r = as
		goto R
	}
	goto i
	goto i
}
func Fn5303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, q, b, r, s, f, o, i, d, t, u, e, v, j, w, k int32
	var x, y, z, A, c, g, B, l, C, D, h, E, F, p int32
	_, _ = D, F
	n = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	s = Fn516(m, r, b+36, n)
	a = m.M
	if s == -1 {
		goto c
	}
	f = l1 + 8
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	i = *(*int32)(unsafe.Add(a, uint32(b)+44))
	d = -2
	if f == 0 {
		c = d
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if t == 0 {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if u == 0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if e == 0 {
		c = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if v != f {
		c = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 31 < uint32(j+-16180) {
		c = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if w == 0 {
		goto f
	}
	if j == 16190 {
		goto d
	}
	c = d
a:
	g = c
g:
	Fn515(m, b+36)
	a = m.M
	if g == 0 {
		p = n
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if g == -6 {
		goto i
	}
	l = B
j:
	if l != 0 {
		h = l
		goto b
	}
	switch g + 5 {
	case 0:
		h = 16892430
		goto b
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	D = Fn4103(m, C, 16859088, b)
	a = m.M
c:
	p = -1
h:
	m.G0 = b + 80
	return p
e:
	A = Fn8096(m, f, o+i, i)
	a = m.M
	if A == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16210
	g = -4
	goto g
d:
	k = 0
	x = Fn8073(m, k, k, k)
	a = m.M
	y = Fn8073(m, x, o, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if y != z {
		c = -3
		goto a
	}
	goto e
f:
	if j != 16190 {
		goto e
	}
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	c = 0
	goto a
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16798153
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	F = Fn4103(m, E, 16855065, b+16)
	a = m.M
	goto c
i:
	l = 16899531
	goto j
l:
	h = 16914299
	goto b
k:
	h = 16962193
	goto b
}
func Fn5306(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, v, j, k, w, x, y, l, z, A, B, C int32
	var c, n, o, d, p, q, e, r, s, D, t, u int32
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		j = v & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w&3 | j
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, _consts[13]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+73))))
	if B != 1 {
	} else {
		C = Fn8079(m, l0+8)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if c == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5310(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, v, j, k, w, x, y, l, z, A, B, C int32
	var c, n, o, d, p, q, e, r, s, D, t, u int32
	_ = C
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		j = v & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w&3 | j
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, _consts[13]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+73))))
	if B != 1 {
	} else {
		C = Fn8097(m, l0+8)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if c == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[D].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, b, l, A, n, c, o, p, B, C, D, E, F, G, H, I int32
	var J, K, k, q, L, r, s, g, t, h, N, i, O, u, P, Q int32
	var R, S, d, f, T, U, v, w, V, x, y, W, X, Y, e int32
	var j, Z int64
	_, _, _, _, _, _, _, _, _, _, _ = F, J, K, L, N, O, S, V, W, X, Y
	z = m.G0
	b = z - 64
	m.G0 = b
	if l0 != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	if l != 0 {
		goto g
	}
	Fn4734(m, 16797927, 16865884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 64
	return e
c:
	if l2 == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+3672)))
	if T == 0 {
		goto i
	}
h:
	if l1 == 0 {
		e = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+3664)))
	if U == 5 {
		e = f
		goto a
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	V = Fn4103(m, w, 16865946, b)
	a = m.M
	e = v
	goto a
f:
	A = m.G0
	n = 48
	c = A - n
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+n)))
	if p == 0 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+132)))
	if B != 0 {
		goto l
	}
k:
	C = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4103(m, E, 16855859, c)
	a = m.M
	d = D
b:
	m.G0 = c + 48
	if d != 0 {
		f = d
		goto c
	}
	e = 0
	goto a
g:
	f = l
	goto c
l:
	j = Fn1671(m, l0)
	a = m.M
	if j != -1 {
		goto m
	}
	G = Fn4117(m)
	a = m.M
	if G == 0 {
		goto d
	}
	d = 0
	goto b
n:
	K = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if k != 0 {
		goto o
	}
	q = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(q)
	if k == 0 {
		goto q
	}
	L = Fn4595(m, 20243960, -1, 0)
	a = m.M
q:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	if s == r {
		h = r
		goto e
	}
	g = s
r:
	Z = *(*int64)(unsafe.Add(a, uint32(g+3648)))
	if j != Z {
		goto s
	}
	h = g
e:
	N = 920
	i = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	O = base.B2i32(i == 1)
	if i == 1 {
		goto t
	}
	u = i
u:
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(u)
	if i == 1 {
		goto v
	}
	Fn4611(m, 20243960)
	a = m.M
v:
	if h != 0 {
		d = h
		goto b
	}
	P = Fn4117(m)
	a = m.M
	if P == 0 {
		goto w
	}
	d = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = Fn4103(m, I, 16980910, c+16)
	a = m.M
	d = H
	goto b
m:
	if -1 < j {
		goto n
	}
	goto d
o:
	q = k
	goto p
x:
	h = 0
	goto e
s:
	t = *(*int32)(unsafe.Add(a, uint32(g+3644)))
	if t != 0 {
		g = t
		goto r
	}
	goto x
t:
	u = 0
	goto u
w:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[125]))
	S = Fn4103(m, R, 16945370, c+32)
	a = m.M
	d = Q
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Y = Fn4103(m, w, 16981939, b+16)
	a = m.M
	e = v
	goto a
i:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[122]))
	if l0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
		W = Fn4103(m, y, 17023206, b+32)
		a = m.M
		e = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	X = Fn4103(m, y, 17023248, b+48)
	a = m.M
	e = x
	goto a
}
func Fn5367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, c, d, o, p, q, e, A, B, b, r, f, C, D, E, F int32
	var G, H, I, J, K, L, N, O, P, g, Q, R, s, S, t, h int32
	var u, v, T, j, U, k, i, V, w, W, x, l int32
	var X, Y, n, y, Z int64
	_, _, _, _, _ = H, J, P, R, V
	z = m.G0
	c = z - 32
	m.G0 = c
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		q = l1
		goto g
	}
b:
	d = 0
	o = 1
	p = Fn4244(m, l1, l2, d, l3, 20434472, o, o, d, d, c+12)
	a = m.M
	if p == d {
		l = d
		goto c
	}
	q = p
g:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	X = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[127]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	B = m.G0
	b = B - 64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if r != 0 {
		goto h
	}
	f = 16992139
i:
	C = Fn559(m, e)
	a = m.M
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	n = Fn1673(m, e, b+60)
	a = m.M
	if n != -1 {
		goto k
	}
	D = Fn4117(m)
	a = m.M
	if D != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+32))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 9223372036854775807
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn4103(m, G, 16981156, b+16)
	a = m.M
	g = F
a:
	m.G0 = b + 64
	if g == 0 {
		l = A
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, _consts[128]))
	R = Fn4595(m, Q, -1, 0)
	a = m.M
	s = -14
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[129]))
	if t == S {
		j = s
		goto f
	}
	h = t
l:
	Z = *(*int64)(unsafe.Add(a, uint32(h+8)))
	if Z == y {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if u != 0 {
		h = u
		goto l
	}
	j = s
f:
	U = 0
	k = *(*int32)(unsafe.Add(a, _consts[128]))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	V = base.B2i32(i == 1)
	if i == 1 {
		goto n
	}
	w = i
o:
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(w)
	if i == 1 {
		goto p
	}
	Fn4611(m, k)
	a = m.M
p:
	W = Fn5359(m, j, l0, y)
	a = m.M
	if W != 0 {
		goto q
	}
	x = 20198636
r:
	l = x
c:
	m.G0 = c + 32
	return l
h:
	f = r
	goto i
j:
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn4103(m, O, 16855829, b)
	a = m.M
	g = N
	goto a
s:
	*(*int64)(unsafe.Add(a, uint32(c+24))) = n
	g = 1
	goto a
d:
	g = 0
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	J = Fn4103(m, I, 16980872, b+48)
	a = m.M
	goto d
k:
	if -1 < n {
		goto s
	}
	goto e
m:
	v = h + 16
	T = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = T + 1
	j = 0
	goto f
n:
	w = U
	goto o
q:
	x = 0
	goto r
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, o, p, q, c, r, d, e, f, s, g, b, h int32
	var t, i, u, v int32
	_ = v
	j = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if j < 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 != k {
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, l, 16811542)
		a = m.M
		return -1
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n < l1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1+16 <= o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
		return 0
	}
a:
	if l1 == 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, q)
		a = m.M
		c = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		return c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	d = 4
	e = *(*int32)(unsafe.Add(a, uint32(r+d)))
	f = 7
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f < s {
		goto d
	}
	g = 3
e:
	b = l1>>(uint(d)%32) + l1 + g
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(e)*base.I64_extend_i32_u(b))>>32)) != 0 {
		goto b
	}
	h = b * e
	if h < 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = Fn2364(m, t, h)
	a = m.M
	if i != 0 {
		goto f
	}
b:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = Fn1132(m, u)
	a = m.M
	return -1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i
	return 0
d:
	g = f
	goto e
}
func Fn5536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, q, Y, h, r, d, y, z, A, B, Z, aa, ab, C, ac, c int32
	var D, ad, ae, af, s, E, ag, F, ah, ai, aj, ak, al, i, am, G int32
	var H, I, J, an, t, u, K, ao, j, L, N, ap, O, k, v, aq int32
	var P, ar, Q, b, as, l, n, at, au, f, av, R, o, S, T, e int32
	var aw, U, V, w, x, W, g, p int32
	_, _, _, _, _ = aa, ae, ai, av, aw
	X = m.G0
	q = X - 16
	m.G0 = q
	if l3 == 0 {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	r = Y
d:
	d = 0
	y = Fn4244(m, l1, l2, d, l3, 20437876, d, 1, d, d, q+12)
	a = m.M
	if y == d {
		p = d
		goto b
	}
	z = y
	A = r
k:
	if l2 != 0-A {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 20198044 {
		goto e
	}
	Z = Fn2627(m, B, 20198044)
	a = m.M
	if Z != 0 {
		goto e
	}
	aa = Fn4136(m)
	a = m.M
	C = 0
m:
	ac = *(*int32)(unsafe.Add(a, uint32(C+20)))
	b = ac
f:
	if 1029 < uint32(b+5) {
		goto n
	}
	g = b<<4 + 20252432
a:
	p = g
b:
	m.G0 = q + 16
	return p
j:
	h = 0
	if l1 == h {
		r = h
		goto d
	}
	if uint32(l2) < 2 {
		z = l1
		A = h
		goto k
	}
	r = h
	goto d
l:
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if D == 20198044 {
		goto g
	}
	ad = Fn2627(m, D, 20198044)
	a = m.M
	if ad != 0 {
		goto g
	}
	ae = Fn4136(m)
	a = m.M
	s = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if c == 0 {
		b = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ag == 20189268 {
		goto p
	}
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = Fn4103(m, ah, 16870331, F)
	a = m.M
	p = F
	goto b
e:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = ab
	goto m
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	s = af
	goto o
p:
	if c != 0 {
		goto q
	}
	Fn4147(m, 16960771, 714)
	a = m.M
h:
	O = -1
r:
	k = O
i:
	if k != -1 {
		goto s
	}
	v = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if P == v {
		Q = v
		goto t
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = ar
t:
	if Q != 0 {
		p = v
		goto b
	}
s:
	*(*int32)(unsafe.Add(a, uint32(s+20))) = k
	b = E
	goto f
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&1 == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, al, 16951298)
		a = m.M
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(i)) {
		am = *(*int32)(unsafe.Add(a, uint32(c+12)))
		k = am * (1 - i&3)
		goto i
	}
	G = 3
	H = int32(uint32(i) >> (uint(G) % 32))
	I = i & G
	J = H<<2 + c
	an = *(*int32)(unsafe.Add(a, uint32(J+8)))
	t = an
	u = J + 4
	K = H + -1
u:
	if 3 < uint32(t) {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	j = ao | t<<30
	L = K + -1
	if 0 < L {
		t = j
		u = u + -4
		K = L
		goto u
	}
	if j < 0 {
		goto v
	}
	k = j * (1 - I)
	goto i
c:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ap, 16803312)
	a = m.M
	goto h
v:
	if uint32(I) < 2 {
		goto c
	}
	N = -2147483648
	if j == N {
		O = N
		goto r
	}
	goto c
n:
	if 2147483646 < uint32(b+1073741823) {
		goto w
	}
	as = 0
	l = *(*int32)(unsafe.Add(a, _consts[13]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	if n == as {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = au + -1
	Fn2197(m, n)
	a = m.M
	o = n
y:
	S = b >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = b ^ S - S
	T = 8
	*(*int32)(unsafe.Add(a, uint32(o+T))) = int32(uint32(b)>>30)&2 | T
	g = o
	goto a
w:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto z
	}
	aw = Fn4137(m)
	a = m.M
	g = 0
	goto a
x:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		av = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	R = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = R + 1
A:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto y
z:
	U = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	V = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = V + 1
B:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	w = e + 12
	x = b ^ U - U
C:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	W = int32(uint32(x) >> 30)
	if W != 0 {
		w = w + 4
		x = W
		goto C
	}
	g = e
	goto a
}
func Fn5710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, e, f, s, t, c, k, g, h, i, l, d, n, o, p int32
	var q, r int32
	_ = t
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if 536870911 < uint32(j) {
		goto c
	}
	e = j << 2
	f = Fn2362(m, e)
	a = m.M
	if f != 0 {
		goto d
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = Fn1132(m, s)
	a = m.M
	return 0
d:
	if e == 0 {
		goto e
	}
	base.MemoryFill(m, f, int32(0), e)
e:
	c = *(*int32)(unsafe.Add(a, uint32(b+24)))
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	k = b + 12
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	if g == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h+-1 < 0 {
		goto g
	}
	i = h<<2 + g + -4
	l = h
h:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	p = l + -1
	if 0 < p {
		i = i + -4
		l = p
		goto h
	}
g:
	Fn2365(m, g)
	a = m.M
f:
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	return 20198636
}
func Fn5767(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, aB, i, I, J, aC, aD, o, aE, K, L, N, aF, O, p, q int32
	var r, P, aG, aH, Q, aI, R, s, t, u, S, aJ, aK, T, U, V int32
	var W, aL, aM, aN, v, X, Y, Z, aa, f, aO, j, k, aP, aQ, g int32
	var aR, ab, l, ac, b, aS, ad, w, x, ae, h, aT, aU, af, ag, n int32
	var y, z, ah, ai, aj, ak, aV, al, A, B, C, am, aW, aX, an, aY int32
	var ao, D, E, F, ap, aZ, a0, aq, ar, as, at, a1, a2, a3, G, au int32
	var av, aw, ax, ay, az, a4, a5, a6, c int32
	var d, aA, H int64
	_, _, _, _ = aR, aS, aU, a6
	e = 0
	aB = m.G0
	i = aB - 16
	m.G0 = i
	I = 8
	J = Fn1665(m, l1, i+I, I, 31)
	a = m.M
	if J < e {
		o = e
		goto c
	}
	if uint32(J) < 9 {
		o = 1
		goto c
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aD, 16803591)
	a = m.M
	o = aC
c:
	if o == 0 {
		c = e
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if d != 0 {
		goto d
	}
	aE = Fn1648(m, 0)
	a = m.M
	c = aE
a:
	m.G0 = i + 16
	return c
d:
	if 32 < uint64(d) {
		goto e
	}
	K = l0 + 12
	L = l0 + 8
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	if N < 624 {
		v = N
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(K)))
	O = aF
	p = 0
g:
	q = l0 + p
	r = *(*int32)(unsafe.Add(a, uint32(q+16)))
	P = 1
	aG = *(*int32)(unsafe.Add(a, uint32(r&P<<2)+uint32(_consts[133])))
	aH = *(*int32)(unsafe.Add(a, uint32(q+1600)))
	*(*int32)(unsafe.Add(a, uint32(q+12))) = aG ^ aH ^ int32(uint32(O&-2147483648|r&2147483646)>>(uint(P)%32))
	Q = p + 4
	if Q != 908 {
		O = r
		p = Q
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0+920)))
	R = aI
	s = 0
h:
	t = l0 + s
	u = *(*int32)(unsafe.Add(a, uint32(t+924)))
	S = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(u&S<<2)+uint32(_consts[133])))
	aK = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*int32)(unsafe.Add(a, uint32(t+920))) = aJ ^ aK ^ int32(uint32(R&-2147483648|u&2147483646)>>(uint(S)%32))
	T = s + 4
	if T != 1584 {
		R = u
		s = T
		goto h
	}
	U = l0 + 2504
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = 1
	aL = *(*int32)(unsafe.Add(a, uint32(V&W<<2)+uint32(_consts[133])))
	aM = *(*int32)(unsafe.Add(a, uint32(l0+1596)))
	aN = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aL ^ aM ^ int32(uint32(V&2147483646|aN&-2147483648)>>(uint(W)%32))
	v = 0
f:
	*(*int32)(unsafe.Add(a, uint32(L))) = v + 1
	X = *(*int32)(unsafe.Add(a, uint32(K+v<<2)))
	Y = int32(uint32(X)>>11) ^ X
	Z = Y<<7&-1658038656 ^ Y
	aa = Z<<15&-272236544 ^ Z
	f = int32(uint32(int32(uint32(aa)>>18)^aa) >> (uint(32-base.I32_wrap_i64(d)) % 32))
	if 1024 < uint32(f) {
		goto i
	}
	h = f<<4 + 20252432
b:
	c = h
	goto a
e:
	aA = d + -1
	if uint64(aA) < 17179869152 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[0]))
	aU = Fn1132(m, aT)
	a = m.M
	c = e
	goto a
i:
	if 1073741823 < uint32(f) {
		goto k
	}
	aO = 0
	j = *(*int32)(unsafe.Add(a, _consts[13]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	if k == aO {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = aQ + -1
	Fn2197(m, k)
	a = m.M
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = f
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(l+ac))) = ac
	h = l
	goto b
k:
	b = Fn2372(m, 20)
	a = m.M
	if b != 0 {
		goto n
	}
	aS = Fn4137(m)
	a = m.M
	h = 0
	goto b
l:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		aR = Fn4137(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	ab = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < ab {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = ab + 1
o:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20189268
	ad = *(*int32)(unsafe.Add(a, _consts[132]))
	if 1073741823 < ad {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[132])) = ad + 1
p:
	Fn2197(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	w = f
	x = b + 12
q:
	*(*int32)(unsafe.Add(a, uint32(x))) = w & 1073741823
	ae = int32(uint32(w) >> 30)
	if ae != 0 {
		w = ae
		x = x + 4
		goto q
	}
	h = b
	goto b
j:
	af = base.I32_wrap_i64(int64(uint64(aA) >> 5))
	ag = af<<2 + 4
	n = Fn2362(m, ag)
	a = m.M
	if n == 0 {
		goto r
	}
	y = n
	z = 32 - base.I32_wrap_i64(d)
	H = d
	ah = af + 1
s:
	ai = l0 + 12
	aj = l0 + 8
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak < 624 {
		G = ak
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	al = aV
	A = 0
u:
	B = l0 + A
	C = *(*int32)(unsafe.Add(a, uint32(B+16)))
	am = 1
	aW = *(*int32)(unsafe.Add(a, uint32(C&am<<2)+uint32(_consts[133])))
	aX = *(*int32)(unsafe.Add(a, uint32(B+1600)))
	*(*int32)(unsafe.Add(a, uint32(B+12))) = aW ^ aX ^ int32(uint32(al&-2147483648|C&2147483646)>>(uint(am)%32))
	an = A + 4
	if an != 908 {
		al = C
		A = an
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+920)))
	ao = aY
	D = 0
v:
	E = l0 + D
	F = *(*int32)(unsafe.Add(a, uint32(E+924)))
	ap = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(F&ap<<2)+uint32(_consts[133])))
	a0 = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(E+920))) = aZ ^ a0 ^ int32(uint32(ao&-2147483648|F&2147483646)>>(uint(ap)%32))
	aq = D + 4
	if aq != 1584 {
		ao = F
		D = aq
		goto v
	}
	ar = l0 + 2504
	as = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	at = 1
	a1 = *(*int32)(unsafe.Add(a, uint32(as&at<<2)+uint32(_consts[133])))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+1596)))
	a3 = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = a1 ^ a2 ^ int32(uint32(as&2147483646|a3&-2147483648)>>(uint(at)%32))
	G = 0
t:
	*(*int32)(unsafe.Add(a, uint32(aj))) = G + 1
	au = *(*int32)(unsafe.Add(a, uint32(ai+G<<2)))
	av = int32(uint32(au)>>11) ^ au
	aw = av<<7&-1658038656 ^ av
	ax = aw<<15&-272236544 ^ aw
	if uint64(H) < 32 {
		goto w
	}
	ay = 0
x:
	*(*int32)(unsafe.Add(a, uint32(y))) = int32(uint32(int32(uint32(ax)>>18)^ax) >> (uint(ay) % 32))
	az = ah + -1
	if az != 0 {
		y = y + 4
		z = z + 32
		H = H + -32
		ah = az
		goto s
	}
	a4 = Fn1661(m, n, ag, 1, 0)
	a = m.M
	Fn2365(m, n)
	a = m.M
	c = a4
	goto a
r:
	a5 = *(*int32)(unsafe.Add(a, _consts[0]))
	a6 = Fn1132(m, a5)
	a = m.M
	c = e
	goto a
w:
	ay = z
	goto x
}
func Fn5802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, y, f, g, c, h, i, j, k, z, l int32
	var n, o, A, B, p, C, q, D, E, F, G, r, H, s, I, J int32
	var K, t, L, d int32
	_, _ = H, L
	u = m.G0
	b = u - 32
	m.G0 = b
	e = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 != 0 {
		goto d
	}
	x = Fn559(m, l2)
	a = m.M
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, y, 16870139)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if p == o {
		q = o
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = C
j:
	D = Fn4118(m, q, A)
	a = m.M
	if D == 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	r = 32 - F<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	H = Fn4103(m, E, 16942763, b)
	a = m.M
	d = e
a:
	m.G0 = b + 32
	return d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 4294967039 < uint32(s+-128) {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	t = 32 - J<<3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(base.Ui32(int32(2147483647)) >> (uint(t) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(-2147483648) >> (uint(t) % 32)
	L = Fn4103(m, I, 16942763, b+16)
	a = m.M
	d = -1
	goto a
b:
	h = Fn1654(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto l
	}
	z = Fn4117(m)
	a = m.M
	if z != 0 {
		l = k
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	n = 0
	goto h
e:
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto b
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
	d = 0
	goto a
}
func Fn5815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, d, r, e, s, f, g, c, h, i, j, k int32
	var t, u, v, l int32
	_ = v
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&1 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	d = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if d != 0 {
		goto e
	}
	e = 0
f:
	if e != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, s, 16870139)
	a = m.M
b:
	l = -1
h:
	m.G0 = b + 32
	return l
a:
	h = 1
	i = Fn1664(m, c, l1, 8, h, h, 0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	if -1 < i {
		l = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = Fn4103(m, t, 16945403, b)
	a = m.M
	goto b
g:
	g = Fn507(m, l2)
	a = m.M
	if g == 0 {
		goto b
	}
	c = g
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(d+132)))
	e = base.B2i32(r != 0)
	goto f
}
func Fn5836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, o, p, q, d, r, e, s, f, g, c, h, i, j, k int32
	var t, u, v, l int32
	_ = v
	n = m.G0
	b = n - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&1 != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	d = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if d != 0 {
		goto e
	}
	e = 0
f:
	if e != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, s, 16870139)
	a = m.M
b:
	l = -1
h:
	m.G0 = b + 32
	return l
a:
	h = 0
	i = Fn1664(m, c, l1, 8, h, 1, h)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	if -1 < i {
		l = i
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 9223372036854775807
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(-9223372036854775807 - 1)
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = Fn4103(m, t, 16945403, b)
	a = m.M
	goto b
g:
	g = Fn507(m, l2)
	a = m.M
	if g == 0 {
		goto b
	}
	c = g
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(d+132)))
	e = base.B2i32(r != 0)
	goto f
}
func Fn5850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, e, v, w, x, y, f, g, c, h, i, j, k, z, l int32
	var n, o, A, B, p, C, q, D, E, F, G, r, H, s, I, J int32
	var K, t, L, d int32
	_, _ = H, L
	u = m.G0
	b = u - 32
	m.G0 = b
	e = -1
	v = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 != 0 {
		goto d
	}
	x = Fn559(m, l2)
	a = m.M
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, y, 16870139)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if p == o {
		q = o
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = C
j:
	D = Fn4118(m, q, A)
	a = m.M
	if D == 0 {
		d = e
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	r = 32 - F<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	H = Fn4103(m, E, 16942763, b)
	a = m.M
	d = e
a:
	m.G0 = b + 32
	return d
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 4294901759 < uint32(s+-32768) {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	J = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	K = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	t = 32 - J<<3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = int32(base.Ui32(int32(2147483647)) >> (uint(t) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(-2147483648) >> (uint(t) % 32)
	L = Fn4103(m, I, 16942763, b+16)
	a = m.M
	d = -1
	goto a
b:
	h = Fn1654(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto l
	}
	z = Fn4117(m)
	a = m.M
	if z != 0 {
		l = k
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = h
	n = 0
	goto h
e:
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto b
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(s)
	d = 0
	goto a
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, c, B, C, D, g, E, h, F, i, j, b, G, e, H, I int32
	var J, k, l, K, n, o, p, L, q, r, s, N, t, O, u, v int32
	var w, P, Q, x, R, y, S, T, U, V, f int32
	var W, z, d int64
	_ = V
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 != 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	g = *(*int32)(unsafe.Add(a, uint32(D+48)))
	if g != 0 {
		goto h
	}
	h = 0
i:
	if h != 0 {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, F, 16870139)
	a = m.M
c:
	v = -1
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if x == w {
		y = w
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = R
k:
	S = Fn4118(m, y, P)
	a = m.M
	if S == 0 {
		f = v
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = Fn4103(m, T, 16786916, c)
	a = m.M
	f = v
d:
	m.G0 = c + 16
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = d
	f = 0
	goto d
a:
	G = m.G0
	e = G - 16
	m.G0 = e
	if b != 0 {
		goto l
	}
	Fn4147(m, 16960771, 1635)
	a = m.M
	d = -1
b:
	m.G0 = e + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if d != -1 {
		goto e
	}
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if t == s {
		u = s
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = O
m:
	if u == 0 {
		goto e
	}
	goto c
j:
	j = Fn507(m, l2)
	a = m.M
	if j == 0 {
		goto c
	}
	b = j
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		b = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = i + 1
	b = l2
	goto a
h:
	E = *(*int32)(unsafe.Add(a, uint32(g+132)))
	h = base.B2i32(E != 0)
	goto i
l:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&1 == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, J, 16951298)
		a = m.M
		d = -1
		goto b
	}
	k = 8
	l = *(*int32)(unsafe.Add(a, uint32(b+k)))
	if !(uint32(k) < uint32(l&-5)) {
		K = *(*int32)(unsafe.Add(a, uint32(b+12)))
		d = base.I64_extend_i32_u(K * (1 - l&3))
		goto b
	}
	n = 8
	o = 1
	p = 0
	L = Fn1664(m, b, e+n, n, o, p, o)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if L < p {
		goto n
	}
	z = W
o:
	d = z
	goto b
n:
	z = -1
	goto o
}
func Fn5978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, s, O, x, P, y, z, t, Q, c, i, R, S, T int32
	var j, U, k, u, A, B, C, v, V, d, l, W, X, Y, n, D int32
	var E, F, w, Z, e, o, aa, ab, ac, p, q int32
	var ad, G, H, f, g, I, r float64
	var h, J, K int64
	L = m.G0
	b = L - 48
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 20182860 {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	f = ad
i:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_copysign(float64(0), f)
	z = 17035134
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4648(m, z, t)
	a = m.M
	if i < t {
		j = t
		goto a
	}
	if i != 0 {
		goto k
	}
	j = 20198636
a:
	m.G0 = c + 16
	q = j
b:
	m.G0 = b + 48
	return q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
	D = 17035134
	E = 16
	F = b + E
	w = 0
	Z = m.G0
	e = Z - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	o = Fn4648(m, D, w)
	a = m.M
	if o < w {
		p = w
		goto c
	}
	if o != 0 {
		goto m
	}
	p = 20198636
c:
	m.G0 = e + 16
	q = p
	goto b
f:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = U
	k = b + 32 | 8
	h = base.I64_reinterpret_f64(g)
	u = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	A = u + -1023
	if uint32(u) < 1075 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(k))) = g
	if h&4503599627370495 == 0 {
		goto o
	}
	if A == 1024 {
		I = g
		goto g
	}
o:
	r = base.F64_reinterpret_i64(h & int64(-9223372036854775807-1))
d:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	B = 17035134
	C = b + 32
	v = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	l = Fn4648(m, B, v)
	a = m.M
	if l < v {
		n = v
		goto e
	}
	if l != 0 {
		goto p
	}
	n = 20198636
e:
	m.G0 = d + 16
	q = n
	goto b
h:
	G = float64(-1)
	H = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(H, G) != 0 {
		f = H
		goto i
	}
	s = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if x == s {
		y = s
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = P
q:
	if y == 0 {
		g = G
		goto f
	}
	q = s
	goto b
j:
	if base.F64_ne(f, f) != 0 {
		goto l
	}
	g = f
	goto f
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	if i == 1 {
		S = Fn4649(m, c+8, c+4)
		a = m.M
		j = S
		goto a
	}
	T = Fn4650(m, c+8, c+4, 0, i)
	a = m.M
	j = T
	goto a
g:
	r = I
	goto d
n:
	if !(1022 < uint32(u)) {
		*(*int64)(unsafe.Add(a, uint32(k))) = h & int64(-9223372036854775807-1)
		r = g
		goto d
	}
	J = base.I64_extend_i32_u(A)
	if h<<(uint(J)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(k))) = g
		r = base.F64_reinterpret_i64(h & int64(-9223372036854775807-1))
		goto d
	}
	K = int64(-4503599627370496) >> (uint(J) % 64) & h
	*(*int64)(unsafe.Add(a, uint32(k))) = K
	I = base.F64_sub(g, base.F64_reinterpret_i64(K))
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if l == 1 {
		X = Fn4649(m, d+8, d+4)
		a = m.M
		n = X
		goto e
	}
	Y = Fn4650(m, d+8, d+4, 0, l)
	a = m.M
	n = Y
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if o == 1 {
		ab = Fn4649(m, e+8, e+4)
		a = m.M
		p = ab
		goto c
	}
	ac = Fn4650(m, e+8, e+4, 0, o)
	a = m.M
	p = ac
	goto c
}
func Fn6005(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, c, k, x, d, l, n, y, i, z, o, A, p, q, r int32
	var B, C, D, E, f, j, F, G, g, H, s, e, t, h int32
	var I, J, K, L, N, O, P, Q int64
	var R, S, T, U, u, v float64
	w = m.G0
	b = w - 80
	m.G0 = b
	c = b + 64
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	x = Fn2627(m, k, 20158236)
	a = m.M
	if x == 0 {
		goto f
	}
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
a:
	U = *(*float64)(unsafe.Add(a, uint32(b)+72))
	u = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if o == i {
		p = i
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = A
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = q
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = u
	v = base.F64_neg(U)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = v
	Fn6006(m, b+48, b+16)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L ^ int64(-9223372036854775807-1)
	r = *(*int32)(unsafe.Add(a, _consts[117]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, C, 16862517)
	a = m.M
	h = B
b:
	m.G0 = b + 80
	return h
f:
	d = Fn974(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	R = *(*float64)(unsafe.Add(a, uint32(d+16)))
	S = *(*float64)(unsafe.Add(a, uint32(d+8)))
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
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(c))) = S
	goto a
j:
	y = Fn4117(m)
	a = m.M
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	T = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = T
	goto a
i:
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	E = 0
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	if j == E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = G + -1
	e = j
d:
	Fn2197(m, e)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = Q
	t = e
l:
	h = t
	goto b
h:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		H = Fn4137(m)
		a = m.M
		t = H
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = s + 1
	e = g
	goto d
}
func Fn6020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, f, A, P, g, B, C, Q, r, R, D, S, E, F, s int32
	var T, U, V, G, W, t, X, Y, u, H, I, l, h, n, J, v int32
	var Z, c, o, aa, ab, ac, p, ad, ae, i int32
	var af, ag, ah, ai, K, w int64
	var aj, ak, al, e, j, x, L, am, y, N, q, an, ao, ap, k, aq float64
	var z, d float64
	_ = Y
	O = m.G0
	b = O - 48
	m.G0 = b
	f = b + 32
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 20158236 {
		goto i
	}
	P = Fn2627(m, A, 20158236)
	a = m.M
	if P == 0 {
		goto j
	}
i:
	af = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ag
c:
	r = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if D == r {
		E = r
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = S
k:
	if E != 0 {
		i = r
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	F = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = F
	e = *(*float64)(unsafe.Add(a, uint32(b)+40))
	j = *(*float64)(unsafe.Add(a, uint32(b)+32))
	s = b + 16
	x = *(*float64)(unsafe.Add(a, uint32(s)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(x)<<1) {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if uint64(base.I64_reinterpret_f64(L)<<1) < 18437736874454810624 {
		goto m
	}
l:
	if base.F64_ne(base.F64_abs(x), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto n
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = T
	q = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	G = *(*int32)(unsafe.Add(a, _consts[117]))
	switch G {
	case 0:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17:
		goto p
	case 18:
		goto q
	default:
	}
	if G == 68 {
		goto r
	}
p:
	t = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = Fn4139(m, X, t, t)
	a = m.M
	i = t
b:
	m.G0 = b + 48
	return i
j:
	g = Fn974(m, l1)
	a = m.M
	if g == 0 {
		goto s
	}
	aj = *(*float64)(unsafe.Add(a, uint32(g+16)))
	ak = *(*float64)(unsafe.Add(a, uint32(g+8)))
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(f))) = ak
	goto c
s:
	Q = Fn4117(m)
	a = m.M
	if Q != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(f))) = -4616189618054758400
		goto c
	}
	al = Fn1341(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(f))) = al
	goto c
g:
	q = N
	goto d
m:
	y = Fn12582(m, x, L)
	a = m.M
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 68
	q = y
	goto d
n:
	am = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if base.F64_ne(base.F64_abs(am), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		N = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = U
	q = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
t:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = V
	N = y
	goto g
r:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, ae, 16862776)
	a = m.M
	i = ad
	goto b
o:
	*(*float64)(unsafe.Add(a, uint32(b))) = q
	if base.F64_eq(j, j)&base.F64_eq(e, e) != 0 {
		goto u
	}
	d = base.F64_add(e, j)
a:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = d
	J = 16954995
	v = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	o = Fn4648(m, J, v)
	a = m.M
	if o < v {
		p = v
		goto e
	}
	if o != 0 {
		goto v
	}
	p = 20198636
e:
	m.G0 = c + 16
	i = p
	goto b
q:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, W, 16862517)
	a = m.M
	i = F
	goto b
u:
	K = base.I64_reinterpret_f64(j)
	u = base.I32_wrap_i64(int64(uint64(K) >> 32))
	H = base.I32_wrap_i64(K)
	if u+-1072693248|H == 0 {
		an = Fn12557(m, e)
		a = m.M
		d = an
		goto a
	}
	I = int32(uint32(u)>>30) & 2
	w = base.I64_reinterpret_f64(e)
	l = I | base.I32_wrap_i64(int64(uint64(w)>>63))
	h = base.I32_wrap_i64(int64(uint64(w)>>32)) & 2147483647
	if h|base.I32_wrap_i64(w) != 0 {
		goto w
	}
	switch l {
	default:
		z = e
	case 2:
		goto x
	case 3:
		goto y
	}
h:
	d = z
	goto a
z:
	aq = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[137])))
	z = aq
	goto h
A:
	if h == 2146435072 {
		goto B
	}
	if uint32(h) <= uint32(n+67108864) {
		goto C
	}
B:
	d = base.F64_copysign(float64(1.5707963267948966), e)
	goto a
y:
	d = float64(-3.141592653589793)
	goto a
x:
	d = float64(3.141592653589793)
	goto a
w:
	n = u & 2147483647
	if n|H == 0 {
		d = base.F64_copysign(float64(1.5707963267948966), e)
		goto a
	}
	if n != 2146435072 {
		goto A
	}
	if h != 2146435072 {
		goto z
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[138])))
	d = ao
	goto a
C:
	if I == 0 {
		goto D
	}
	if uint32(h+67108864) < uint32(n) {
		k = float64(0)
		goto E
	}
D:
	ap = Fn12557(m, base.F64_abs(base.F64_div(e, j)))
	a = m.M
	k = ap
E:
	switch l {
	default:
		z = k
		goto h
	case 1:
		goto F
	case 2:
		goto G
	case 3:
	}
	d = base.F64_add(base.F64_add(k, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
G:
	d = base.F64_sub(float64(3.141592653589793), base.F64_add(k, float64(-1.2246467991473532e-16)))
	goto a
F:
	d = base.F64_neg(k)
	goto a
v:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	if o == 1 {
		ab = Fn4649(m, c+8, c+4)
		a = m.M
		p = ab
		goto e
	}
	ac = Fn4650(m, c+8, c+4, 0, o)
	a = m.M
	p = ac
	goto e
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, S, t, n, u, v, T, U, w, x, b, y, V, o, z int32
	var h, W, A, B, C, D, E, X, F, Y, c, p, G, Z, i, aa int32
	var f, q, ab, ac, r, H, ad, j, I, k, d, s, ae, af, l, ag int32
	var J, K, g, e, ah, L, ai, N, O, aj, ak, P int32
	var al, am int64
	_, _, _, _ = Z, af, ag, ah
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if Q == 0 {
		goto a
	}
h:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, S, 16805622)
	a = m.M
	return R
a:
	t = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n&4 == t {
		x = u
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1+444)))
	T = *(*int32)(unsafe.Add(a, uint32(v+16)))
	U = *(*int32)(unsafe.Add(a, uint32(v+12)))
	w = T + U
	x = u + w<<2 + (w+3)&-4 + 4
i:
	b = Fn4221(m, x, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != t))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y + 1
j:
	Fn2197(m, b)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if V&4 == 0 {
		goto b
	}
	Fn1893(m, b, l1)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b+20))) = o
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	z = b + 12
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	h = b + -8
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if W == o {
		goto k
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	c = l0 + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if p != 0 {
		goto m
	}
	G = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(G)
	if p != 0 {
		Z = Fn4595(m, c, -1, 1)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aa = m.G0
	f = aa - 16
	m.G0 = f
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 6 <= uint32((q+-8)&255) {
		goto o
	}
	al = *(*int64)(unsafe.Add(a, uint32(i)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = 0
	H = q + 248
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H&255)+uint32(_consts[139]))))
	j = Fn12727(m, ad, 1)
	a = m.M
	if j == r {
		s = r
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H&255)+uint32(_consts[139]))))
	if I == 0 {
		goto p
	}
	base.MemoryCopy(m, j, ab, I)
p:
	k = Fn12727(m, 25, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, k, ac, int32(200))
	d = Fn12722(m, 24)
	a = m.M
	if d == 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(d))) = q & 255
	s = d
c:
	m.G0 = f + 16
	*(*int32)(unsafe.Add(a, uint32(z))) = s
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ag = base.B2i32(l == 1)
	if l == 1 {
		goto r
	}
	J = l
s:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(J)
	if l == 1 {
		goto e
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if K&1 == 0 {
		goto f
	}
	g = K
t:
	if g&2 == 0 {
		goto u
	}
	Fn4674(m, c, 1904, c)
	a = m.M
e:
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if ai != 0 {
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto g
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn1132(m, aj)
	a = m.M
	return ak
k:
	A = *(*int32)(unsafe.Add(a, _consts[13]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = h
	E = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | X&3
	F = A + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = h
	goto l
m:
	G = p
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961452
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	af = Fn12634(m, ae, 17055801, f)
	a = m.M
	Fn12462(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn12725(m, j)
	a = m.M
	s = r
	goto c
q:
	Fn12725(m, k)
	a = m.M
	goto d
r:
	J = 0
	goto s
f:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	goto f
u:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ah = base.B2i32(e == g&255)
	if e == g&255 {
		goto x
	}
	L = e
y:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(L)
	if e == g&255 {
		goto e
	}
	if e&1 != 0 {
		g = e
		goto t
	}
	goto w
x:
	L = 0
	goto y
v:
	P = 16
	am = *(*int64)(unsafe.Add(a, uint32(l0+P)))
	*(*int64)(unsafe.Add(a, uint32(b+P))) = am
	return b
}
func Fn6156(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, f, d, r, s, g, t, h, i, u, e, b, j, k, l, v int32
	var n, o, p, w, x, c int32
	_ = x
	q = m.G0
	f = 16
	d = q - f
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&f == 0 {
		goto b
	}
	g = Fn3114(m, l1, 0)
	a = m.M
	if g == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn4337(m, t, g)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
	i = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	e = 0
	b = Fn873(m, u, d+i, -2147483647, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	j = Fn3114(m, b, 0)
	a = m.M
	if j != 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
a:
	m.G0 = d + 16
	return c
c:
	c = 0
	goto a
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	x = Fn4103(m, w, 16978854, d)
	a = m.M
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn4337(m, v, j)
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
	Fn2144(m, b)
	a = m.M
d:
	if n != 0 {
		c = n
		goto a
	}
	goto b
	goto b
}
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, o, f, t, u, v, p, V, w, W, x, X, y, z, q, g int32
	var Y, h, Z, l, aa, A, B, ab, ac, ad, ae, af, r, C, D, E int32
	var F, n, ag, d, ah, ai, aj, ak, e, al, c, G, H, i, am, I int32
	var J, j, an, K, L, k, ao, N, O, ap, P, Q, s int32
	var aq, ar float64
	var R, b float32
	var S, T int64
	_ = ae
	U = m.G0
	o = U - 16
	m.G0 = o
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		v = l2
		goto l
	}
d:
	f = 0
	t = 1
	u = Fn4244(m, l2, l3, f, l4, 20456836, t, t, f, f, o+12)
	a = m.M
	if u == f {
		s = f
		goto e
	}
	v = u
l:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 20182860 {
		goto m
	}
	aq = *(*float64)(unsafe.Add(a, uint32(p+8)))
	b = base.F32_demote_f64(aq)
f:
	z = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	g = 0
	if q == g {
		h = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q+516)))
	if Y != 0 {
		h = g
		goto b
	}
	if base.F32_ne(b, b) != 0 {
		h = g
		goto b
	}
	if base.F32_lt(b, float32(1)) != 0 {
		h = g
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(q+580))) = b
	h = 1
b:
	if h != 1 {
		goto n
	}
	s = 20198636
e:
	m.G0 = o + 16
	return s
g:
	s = 0
	goto e
m:
	ar = Fn1341(m, p)
	a = m.M
	R = base.F32_demote_f64(ar)
	if base.F32_ne(R, float32(-1)) != 0 {
		b = R
		goto f
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if x == w {
		y = w
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = X
o:
	if y != 0 {
		goto g
	}
	b = float32(-1)
	goto f
n:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aa&2 != 0 {
		goto p
	}
	B = 16917258
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, B, l)
	a = m.M
	r = ac
r:
	m.G0 = l + 16
	C = 41
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	S = Fn8309(m, D)
	a = m.M
	T = Fn8311(m, D)
	a = m.M
	E = 17002905
	if base.F32_lt(b, float32(1)) != 0 {
		goto s
	}
	F = 16867538
t:
	if base.F32_ne(b, b) != 0 {
		goto u
	}
	n = F
v:
	ag = m.G0
	d = ag - 32
	m.G0 = d
	if n != 0 {
		goto w
	}
	ah = Fn8315(m, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = Fn3070(m, 16786889, d)
	a = m.M
	e = ai
x:
	if e == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn862(m, al, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if c == 0 {
		goto c
	}
	i = Fn1648(m, C)
	a = m.M
	if i == 0 {
		goto a
	}
	am = Fn2171(m, c, 20286924, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	if am == -1 {
		goto a
	}
	j = Fn1650(m, S)
	a = m.M
	if j == 0 {
		goto a
	}
	an = Fn2170(m, c, 16876008, j)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	if an == -1 {
		goto a
	}
	k = Fn1650(m, T)
	a = m.M
	if k == 0 {
		goto a
	}
	ao = Fn2170(m, c, 16796873, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	if ao == -1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4111(m, ap, c)
	a = m.M
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	m.G0 = d + 32
	goto g
y:
	af = *(*int32)(unsafe.Add(a, uint32(A+12)))
	r = af
	goto r
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if A != 0 {
		goto y
	}
	B = 16923433
	goto q
s:
	F = E
	goto t
u:
	n = E
	goto v
w:
	aj = Fn12685(m, n)
	a = m.M
	ak = Fn3049(m, n, aj)
	a = m.M
	e = ak
	goto x
}
func Fn6280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var U, o, f, t, u, v, p, V, w, W, x, X, y, z, q, g int32
	var Y, h, Z, l, aa, A, B, ab, ac, ad, ae, af, r, C, D, E int32
	var F, n, ag, d, ah, ai, aj, ak, e, al, c, G, H, i, am, I int32
	var J, j, an, K, L, k, ao, N, O, ap, P, Q, s int32
	var aq, ar float64
	var R, b float32
	var S, T int64
	_ = ae
	U = m.G0
	o = U - 16
	m.G0 = o
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		v = l2
		goto l
	}
d:
	f = 0
	t = 1
	u = Fn4244(m, l2, l3, f, l4, 20456924, t, t, f, f, o+12)
	a = m.M
	if u == f {
		s = f
		goto e
	}
	v = u
l:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 20182860 {
		goto m
	}
	aq = *(*float64)(unsafe.Add(a, uint32(p+8)))
	b = base.F32_demote_f64(aq)
f:
	z = l0 + 8
	q = *(*int32)(unsafe.Add(a, uint32(z)))
	g = 0
	if q == g {
		h = g
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q+516)))
	if Y != 0 {
		h = g
		goto b
	}
	if base.F32_ne(b, b) != 0 {
		h = g
		goto b
	}
	if base.F32_lt(b, float32(1)) != 0 {
		h = g
		goto b
	}
	*(*float32)(unsafe.Add(a, uint32(q+604))) = b
	h = 1
b:
	if h != 1 {
		goto n
	}
	s = 20198636
e:
	m.G0 = o + 16
	return s
g:
	s = 0
	goto e
m:
	ar = Fn1341(m, p)
	a = m.M
	R = base.F32_demote_f64(ar)
	if base.F32_ne(R, float32(-1)) != 0 {
		b = R
		goto f
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if x == w {
		y = w
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = X
o:
	if y != 0 {
		goto g
	}
	b = float32(-1)
	goto f
n:
	Z = m.G0
	l = Z - 16
	m.G0 = l
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if aa&2 != 0 {
		goto p
	}
	B = 16917258
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4103(m, ad, B, l)
	a = m.M
	r = ac
r:
	m.G0 = l + 16
	C = 41
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	S = Fn8309(m, D)
	a = m.M
	T = Fn8311(m, D)
	a = m.M
	E = 17002905
	if base.F32_lt(b, float32(1)) != 0 {
		goto s
	}
	F = 16867538
t:
	if base.F32_ne(b, b) != 0 {
		goto u
	}
	n = F
v:
	ag = m.G0
	d = ag - 32
	m.G0 = d
	if n != 0 {
		goto w
	}
	ah = Fn8315(m, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = Fn3070(m, 16786889, d)
	a = m.M
	e = ai
x:
	if e == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn862(m, al, e)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
h:
	if c == 0 {
		goto c
	}
	i = Fn1648(m, C)
	a = m.M
	if i == 0 {
		goto a
	}
	am = Fn2171(m, c, 20286924, i)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto i
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto i
	}
	Fn2144(m, i)
	a = m.M
i:
	if am == -1 {
		goto a
	}
	j = Fn1650(m, S)
	a = m.M
	if j == 0 {
		goto a
	}
	an = Fn2170(m, c, 16876008, j)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto j
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto j
	}
	Fn2144(m, j)
	a = m.M
j:
	if an == -1 {
		goto a
	}
	k = Fn1650(m, T)
	a = m.M
	if k == 0 {
		goto a
	}
	ao = Fn2170(m, c, 16796873, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < N {
		goto k
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = O
	if O != 0 {
		goto k
	}
	Fn2144(m, k)
	a = m.M
k:
	if ao == -1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4111(m, ap, c)
	a = m.M
a:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	m.G0 = d + 32
	goto g
y:
	af = *(*int32)(unsafe.Add(a, uint32(A+12)))
	r = af
	goto r
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if A != 0 {
		goto y
	}
	B = 16923433
	goto q
s:
	F = E
	goto t
u:
	n = E
	goto v
w:
	aj = Fn12685(m, n)
	a = m.M
	ak = Fn3049(m, n, aj)
	a = m.M
	e = ak
	goto x
}
func Fn6556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var v, b, d, j, k, l, w, x, f, y, n, o, z, A, B, C int32
	var D, p, E, h, e, F, q, g, r, s, i, t, u, c int32
	_ = C
	v = m.G0
	b = v - 16
	m.G0 = b
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		l = l2
		goto d
	}
b:
	d = 0
	j = 1
	k = Fn4244(m, l2, l3, d, l4, 20461512, j, j, d, d, b+4)
	a = m.M
	if k == d {
		c = d
		goto a
	}
	l = k
d:
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	x = m.G0
	f = x - 16
	m.G0 = f
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if y&2 != 0 {
		goto e
	}
	o = 16917258
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	C = Fn4103(m, B, o, f)
	a = m.M
	p = A
g:
	m.G0 = f + 16
	E = *(*int32)(unsafe.Add(a, uint32(p+20)))
	h = 0
	e = Fn6529(m, l0, w, h)
	a = m.M
	if e == h {
		c = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = 0
	g = Fn873(m, E, b+8, -2147483646, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	if g == 0 {
		c = q
		goto a
	}
	i = 20198636
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = i
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		c = i
		goto a
	}
	Fn2144(m, g)
	a = m.M
	c = i
a:
	m.G0 = b + 16
	return c
h:
	D = *(*int32)(unsafe.Add(a, uint32(n+12)))
	p = D
	goto g
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if n != 0 {
		goto h
	}
	o = 16923433
	goto f
}
func Fn6610(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, W, X, Y, q, u, v, Z, aa, o, w, ab, ac, ad, x, r int32
	var c, y, ae, p, z, af, ag, A, ah, ai, B, aj, ak, al, am, d int32
	var e, an, C, D, s, E, f, ao, F, G, g, ap, H, I, h, aq int32
	var J, K, i, ar, L, N, j, as, O, P, k, at, Q, R, l, au int32
	var S, T, n, av, U, V, b int32
	_, _ = X, al
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20198044 {
		goto l
	}
	W = Fn2627(m, t, 20198044)
	a = m.M
	if W != 0 {
		goto l
	}
	X = Fn4136(m)
	a = m.M
	q = 0
n:
	u = 16915345
	v = Fn12685(m, u)
	a = m.M
	if -1 < v {
		goto o
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, aa, 16900328)
	a = m.M
	r = Z
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	c = -1
	if r == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[140]))
	ae = m.G0
	p = ae - 16
	m.G0 = p
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 20198044 {
		goto m
	}
	af = Fn2627(m, z, 20198044)
	a = m.M
	if af != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ag, 16923486)
	a = m.M
	d = -1
b:
	m.G0 = p + 16
	if d < 0 {
		b = c
		goto a
	}
	e = Fn1648(m, 4096)
	a = m.M
	an = Fn4654(m, l0, 16988981, e)
	a = m.M
	if e == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	if an < 0 {
		b = c
		goto a
	}
	s = 0
	E = Fn2642(m, s, 20462788, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+4))) = E
	if E == 0 {
		b = c
		goto a
	}
	f = Fn1648(m, 1)
	a = m.M
	ao = Fn4654(m, l0, 16985659, f)
	a = m.M
	if f == 0 {
		goto d
	}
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
d:
	if ao < 0 {
		b = c
		goto a
	}
	g = Fn1648(m, 512)
	a = m.M
	ap = Fn4654(m, l0, 16987595, g)
	a = m.M
	if g == 0 {
		goto e
	}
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
e:
	if ap < 0 {
		b = c
		goto a
	}
	h = Fn1648(m, 2)
	a = m.M
	aq = Fn4654(m, l0, 16971140, h)
	a = m.M
	if h == 0 {
		goto f
	}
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
f:
	if aq < 0 {
		b = c
		goto a
	}
	i = Fn1648(m, 4096)
	a = m.M
	ar = Fn4654(m, l0, 16979099, i)
	a = m.M
	if i == 0 {
		goto g
	}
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
g:
	if ar < 0 {
		b = c
		goto a
	}
	j = Fn1648(m, 8192)
	a = m.M
	as = Fn4654(m, l0, 16984123, j)
	a = m.M
	if j == 0 {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto h
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	if as < 0 {
		b = c
		goto a
	}
	k = Fn1648(m, 16384)
	a = m.M
	at = Fn4654(m, l0, 16986943, k)
	a = m.M
	if k == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto i
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto i
	}
	Fn2144(m, k)
	a = m.M
i:
	if at < 0 {
		b = c
		goto a
	}
	l = Fn1648(m, 1)
	a = m.M
	au = Fn4654(m, l0, 16985901, l)
	a = m.M
	if l == 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto j
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto j
	}
	Fn2144(m, l)
	a = m.M
j:
	if au < 0 {
		b = c
		goto a
	}
	n = Fn1648(m, 2)
	a = m.M
	av = Fn4654(m, l0, 16985890, n)
	a = m.M
	if n == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < U {
		goto k
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = V
	if V != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	b = av >> 31
a:
	return b
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = Y
	goto n
o:
	o = 0
	w = Fn3050(m, u, v, 1, o, o)
	a = m.M
	if w == o {
		x = o
		goto q
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[13]))
	ad = Fn3053(m, ac, w, ab)
	a = m.M
	x = ad
q:
	r = x
	goto p
m:
	if y != 0 {
		goto r
	}
	A = -1
	ah = Fn4117(m)
	a = m.M
	if ah != 0 {
		d = A
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, ai, 16986391)
	a = m.M
	d = A
	goto b
r:
	B = Fn2105(m, l0)
	a = m.M
	if B == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		ak = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = ak
		al = Fn4103(m, aj, 16964383, p)
		a = m.M
		d = -1
		goto b
	}
	am = Fn1870(m, B, 16862873, y)
	a = m.M
	d = am
	goto b
}
func Fn6630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, d, h, q, r, s, t, u, v, i, j, w, x int32
	var y, z, A, B, C, e, f, D, E, k, F, G, l, H, n, c int32
	_, _ = B, E
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 48
	g = 16
	p = m.G0
	d = p - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + g
	h = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&h != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		v = Fn4230(m, l1, l1+16, u, 16873812, d+12, 0)
		a = m.M
		i = v
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, t, 16924329)
		a = m.M
		i = s
	}
	m.G0 = d + 16
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if j != 1 {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[5]))
			B = Fn4103(m, A, 16956767, b)
			a = m.M
			Fn515(m, b+48)
			a = m.M
			c = z
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+56))
			if w == 4 {
				C = *(*int32)(unsafe.Add(a, uint32(b)+48))
				e = Fn12468(m, 1, C, b+32, 16)
				a = m.M
				if e != 0 {
					Fn515(m, b+48)
					a = m.M
					k = Fn12685(m, e)
					a = m.M
					if -1 < k {
						l = 0
						H = Fn3050(m, e, k, 1, l, l)
						a = m.M
						n = H
					} else {
						F = 0
						G = *(*int32)(unsafe.Add(a, _consts[8]))
						Fn4116(m, G, 16900328)
						a = m.M
						n = F
					}
					c = n
				} else {
					f = 0
					D = *(*int32)(unsafe.Add(a, _consts[140]))
					E = Fn4139(m, D, f, f)
					a = m.M
					Fn515(m, b+48)
					a = m.M
					c = f
				}
			} else {
				x = 0
				y = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4116(m, y, 16902015)
				a = m.M
				Fn515(m, b+48)
				a = m.M
				c = x
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 96
	return c
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, c, h, i, f, o, g, p, j, q, r, d, k, s, t int32
	var u, l, e int32
	_, _ = r, u
	n = m.G0
	b = n - 32
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	if l2 != 2 {
		goto b
	}
	if l3 == 0 {
		f = l1
		goto c
	}
b:
	c = 0
	h = 2
	i = Fn4244(m, l1, l2, c, l3, 20464720, h, h, c, c, b+24)
	a = m.M
	if i == c {
		e = c
		goto a
	}
	f = i
c:
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(g+804)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	q = *(*int32)(unsafe.Add(a, _consts[19]))
	r = Fn4103(m, q, 16874056, b+16)
	a = m.M
	e = o
a:
	m.G0 = b + 32
	return e
d:
	d = *(*int32)(unsafe.Add(a, uint32(f+4)))
	k = *(*int32)(unsafe.Add(a, uint32(g+808)))
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[19]))
		u = Fn4103(m, t, 17016752, b)
		a = m.M
		e = s
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 1
e:
	*(*int32)(unsafe.Add(a, uint32(g+808))) = d
	e = 20198636
	goto a
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var L, h, N, O, i, e, q, j, k, P, r, s, Q, t, R, S int32
	var u, v, T, w, x, l, y, n, U, f, g, V, W, z, A, b int32
	var B, C, D, E, F, o, G, X, H, Y, c, p, I, J, d int32
	var K int64
	L = m.G0
	h = L - 16
	m.G0 = h
	if l4 == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	i = N + l3
b:
	e = 0
	q = 1
	j = Fn4244(m, l2, l3, e, l4, 20466016, q, q, e, e, h+8)
	a = m.M
	if j == e {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == 1 {
		t = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	r = *(*int32)(unsafe.Add(a, uint32(P+12)))
	s = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if s == 0 {
		u = k
		v = r
		goto d
	}
	Q = Fn6697(m, r, l0, k, s)
	a = m.M
	d = Q
a:
	m.G0 = h + 16
	return d
d:
	T = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w+136)))
	if x != 0 {
		y = x
		goto g
	}
	l = Fn3962(m)
	a = m.M
	if l == 0 {
		A = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w+136))) = l
	y = l
g:
	n = *(*int32)(unsafe.Add(a, uint32(y+12)))
	U = 0
	f = *(*int32)(unsafe.Add(a, _consts[13]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65])))
	if g == U {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = W + -1
	Fn2197(m, g)
	a = m.M
	b = g
i:
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = K
	*(*int64)(unsafe.Add(a, uint32(b+8))) = K
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = B + 1
j:
	C = *(*int32)(unsafe.Add(a, _consts[13]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	G = b + -4
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | X&3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = n
	H = C + 3824
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	c = b
k:
	if c != 0 {
		goto l
	}
	d = 0
	goto a
c:
	R = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	u = t
	v = S
	goto d
f:
	if l2 == 0 {
		i = l3
		goto b
	}
	if l3 != 1 {
		i = l3
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = O
	goto c
l:
	p = Fn6697(m, v, l0, u, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		d = p
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		d = p
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = p
	goto a
e:
	c = A
	goto k
h:
	z = Fn4220(m, 20233072)
	a = m.M
	if z != 0 {
		b = z
		goto i
	}
	A = 0
	goto e
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, d, s, N, O, P, h, Q, R, S, i, t, T, u, U, v int32
	var j, V, e, W, X, w, x, b, y, Y, z, k, Z, A, B, C int32
	var D, aa, E, ab, F, ac, ad, G, l, ae, af, n, H, I, o, ag int32
	var ah, f, p, J, ai, aj, ak, al, am, an, q, r, ao, ap, c int32
	var aq, K, g int64
	_ = ap
	L = m.G0
	d = L - 16
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	s = 2
	N = Fn4245(m, 16915026, l2, s, s)
	a = m.M
	if N != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = d + 16
	return c
c:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = m.G0
	h = P - 16
	m.G0 = h
	Q = Fn1653(m, O, h+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R == 0 {
		i = Q
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S, 16791302)
	a = m.M
	i = -1
j:
	m.G0 = h + 16
	if i != -1 {
		goto k
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if u == t {
		v = t
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = U
l:
	if v != 0 {
		c = 0
		goto a
	}
k:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = m.G0
	e = V - 16
	m.G0 = e
	if j != 0 {
		goto m
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	g = -1
d:
	m.G0 = e + 16
	D = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(aa+88)))
	if E == D {
		F = D
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ab
n:
	if F == 0 {
		goto o
	}
	c = 0
	goto a
m:
	W = *(*int32)(unsafe.Add(a, uint32(j+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+84)))
	w = X & 16777216
	if w != 0 {
		b = j
		goto e
	}
	x = Fn507(m, j)
	a = m.M
	if x != 0 {
		b = x
		goto e
	}
	g = -1
	goto d
e:
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(y) {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_s(Y * (1 - y&3))
	A = 0
q:
	if w != 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	aq = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if A != 0 {
		goto r
	}
	K = aq
s:
	g = K
	goto d
p:
	z = 8
	k = 1
	Z = Fn1664(m, b, e+z, z, k, k, k)
	a = m.M
	A = int32(uint32(Z) >> 31)
	goto q
r:
	K = -1
	goto s
o:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	ac = 0
	ad = m.G0
	G = 16
	l = ad - G
	m.G0 = l
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	af = Fn5018(m, ae, 16915036, 16888742, d)
	a = m.M
	m.G0 = l + G
	if af < 0 {
		c = ac
		goto a
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, n)
	a = m.M
	if 0 <= g {
		goto u
	}
	I = 28
v:
	*(*int32)(unsafe.Add(a, _consts[117])) = I
	o = -1
w:
	if n != 0 {
		goto x
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if o != 0 {
		goto y
	}
	c = 20198636
	goto a
z:
	c = 0
	goto a
u:
	H = Fn12349(m, i, g)
	a = m.M
	if H != 0 {
		I = H
		goto v
	}
	o = 0
	goto w
A:
	if o == 0 {
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, _consts[117]))
	if ag != 27 {
		goto f
	}
	ah = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	p = f + 12
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J&16 == ah {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ai & -17
	Fn4219(m, f)
	a = m.M
B:
	if J&8 == 0 {
		goto g
	}
	aj = Fn4282(m, f)
	a = m.M
	if 0 <= aj {
		goto g
	}
	q = -1
h:
	if q == 0 {
		goto t
	}
	goto z
x:
	Fn4781(m, n)
	a = m.M
	goto A
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f+8)))
	al = Fn4829(m)
	a = m.M
	if al == 0 {
		goto i
	}
	am = Fn4809(m)
	a = m.M
	if ak != am {
		goto i
	}
	an = Fn6924(m, f)
	a = m.M
	if !(0 <= an) {
		q = -1
		goto h
	}
i:
	q = 0
	goto h
y:
	r = 0
	ao = *(*int32)(unsafe.Add(a, _consts[140]))
	ap = Fn4139(m, ao, r, r)
	a = m.M
	c = r
	goto a
}
func Fn6869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, c, h, i, j, u, v, k, b, w, l, x, n, y, z int32
	var A, d, B, C, D, e, f, E, o, F, p, g, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 == 0 {
		goto e
	}
	c = Fn2166(m, l0, l3)
	a = m.M
	if c != 0 {
		goto f
	}
	return 0
a:
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if l != 0 {
		goto g
	}
	n = 0
h:
	if n != 0 {
		goto i
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, z, 16811188)
	a = m.M
	g = y
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	return g
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		b = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
f:
	h = Fn504(m, c, l1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if h != 0 {
		b = h
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, v, 16922086)
	a = m.M
	return u
i:
	A = m.G0
	d = A - 16
	m.G0 = d
	B = Fn1653(m, b, d+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		e = B
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16791302)
	a = m.M
	e = -1
j:
	m.G0 = d + 16
	if e != -1 {
		goto k
	}
	f = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if o == f {
		p = f
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = F
l:
	if p != 0 {
		g = f
		goto b
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	g = 1
	goto b
g:
	x = *(*int32)(unsafe.Add(a, uint32(l+132)))
	n = base.B2i32(x != 0)
	goto h
}
func Fn6970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, U, y, r, V, b, l, W, X, Y, c, s, n, o, Z, aa int32
	var z, d, A, B, C, D, E, t, F, ab, G, ac, e, f, ad, i int32
	var H, ae, u, af, ag, ah, v, I, J, ai, j, w, K, L, p, N int32
	var O, P, x, aj, ak, g, h, Q, R, S, T, k int32
	q = 0
	U = m.G0
	y = 16
	r = U - y
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l3
	V = m.G0
	b = V - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	l = Fn4648(m, l2, q)
	a = m.M
	if l < q {
		c = q
		goto b
	}
	if l != 0 {
		goto h
	}
	c = 20198636
b:
	m.G0 = b + 16
	if c != 0 {
		goto i
	}
	k = 0
a:
	m.G0 = r + 16
	return k
i:
	if l1 != 0 {
		goto j
	}
	x = 0
k:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = Fn860(m, aj, l0, c, x)
	a = m.M
	g = x
	h = ak
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto e
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if g == 0 {
		k = h
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		k = h
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	if T != 0 {
		k = h
		goto a
	}
	Fn2144(m, g)
	a = m.M
	k = h
	goto a
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	if l == 1 {
		X = Fn4649(m, b+8, b+4)
		a = m.M
		c = X
		goto b
	}
	Y = Fn4650(m, b+8, b+4, 0, l)
	a = m.M
	c = Y
	goto b
j:
	s = 0
	n = *(*int32)(unsafe.Add(a, _consts[13]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if o == s {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18]))) = aa + -1
	Fn2197(m, o)
	a = m.M
	d = o
m:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[13]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	t = d + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	F = d + -4
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ab&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = A
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = A
	G = B + 3824
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	e = d
n:
	if e == 0 {
		g = 0
		h = s
		goto c
	}
	f = Fn1648(m, l1)
	a = m.M
	if f == 0 {
		g = e
		h = s
		goto c
	}
	ad = m.G0
	i = ad - 16
	m.G0 = i
	H = Fn3052(m, 16945246)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	if H != 0 {
		goto o
	}
	p = -1
d:
	m.G0 = i + 16
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < N {
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	if O != 0 {
		goto f
	}
	Fn2144(m, f)
	a = m.M
f:
	P = 0
	if p < P {
		g = e
		h = P
		goto c
	}
	x = e
	goto k
l:
	z = Fn4220(m, 20190240)
	a = m.M
	if z != 0 {
		d = z
		goto m
	}
	Fn1777(m, 20193444)
	a = m.M
	e = 0
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, _consts[13]))
	Fn3054(m, ae, i+12)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if af&32 != 0 {
		goto p
	}
	if u == 20193232 {
		goto q
	}
	ag = Fn2627(m, u, 20193232)
	a = m.M
	if ag == 0 {
		goto r
	}
q:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, ah, 16792923)
	a = m.M
	j = -1
g:
	w = *(*int32)(unsafe.Add(a, uint32(i)+12))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		p = j
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = L
	if L != 0 {
		p = j
		goto d
	}
	Fn2144(m, w)
	a = m.M
	p = j
	goto d
p:
	v = *(*int32)(unsafe.Add(a, uint32(i)+12))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
s:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
t:
	ai = Fn1792(m, e, v, f)
	a = m.M
	j = ai
	goto g
r:
	Fn4147(m, 16960634, 2799)
	a = m.M
	j = -1
	goto g
}
func Fn7014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, r, s, t, N, g, O, n, u, P, l, Q, R, S, T int32
	var v, U, V, W, X, h, w, d, i, x, y, o, j, p, z, A int32
	var f, B, C, D, E, F, c, k, G, H, q, I, J, e int32
	var K, Y, Z, aa int64
	_, _ = O, T
	L = m.G0
	b = L - 64
	m.G0 = b
	if l0 != 20475824 {
		goto g
	}
	r = 8
	s = b + r
	t = 0
	N = m.G0
	g = N - 16
	m.G0 = g
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	K = 1000000000
	O = Fn12342(m, t, K, g+r)
	a = m.M
	Y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Z = base.I64_div_u_s(Y, K)
	if s == t {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(s))) = Z
h:
	m.G0 = g + 16
	n = 0
	aa = *(*int64)(unsafe.Add(a, uint32(b)+8))
	u = 16
	P = m.G0
	l = P - u
	m.G0 = l
	*(*int32)(unsafe.Add(a, _consts[117])) = n
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aa
	Q = Fn12523(m, l+8, b+u)
	a = m.M
	if Q != 0 {
		v = n
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[117]))
	if R != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
j:
	S = *(*int32)(unsafe.Add(a, _consts[140]))
	T = Fn4141(m, S)
	a = m.M
	v = -1
i:
	m.G0 = l + 16
	if v != 0 {
		e = n
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+36))
	V = *(*int32)(unsafe.Add(a, uint32(b)+32))
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = Fn6953(m, U+1900, V+1, W, 20475824)
	a = m.M
	e = X
a:
	m.G0 = b + 64
	return e
g:
	h = 0
	w = 16921109
	d = Fn3052(m, w)
	a = m.M
	if d == h {
		c = h
		goto b
	}
	i = Fn3052(m, w)
	a = m.M
	if i != 0 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		c = h
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	o = 0
	if y == o {
		F = o
		goto d
	}
	c = o
b:
	if c == 0 {
		e = h
		goto a
	}
	k = Fn849(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	if H != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	if k == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	q = Fn873(m, 20290444, b+16, -2147483646, 0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		e = q
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		e = q
		goto a
	}
	Fn2144(m, k)
	a = m.M
	e = q
	goto a
d:
	Fn2144(m, d)
	a = m.M
	c = F
	goto b
k:
	j = Fn4396(m, d)
	a = m.M
	if j != 0 {
		goto l
	}
	f = 0
c:
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		c = f
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		c = f
		goto b
	}
	F = f
	goto d
l:
	p = Fn2167(m, j, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		f = p
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		f = p
		goto c
	}
	Fn2144(m, j)
	a = m.M
	f = p
	goto c
}
func Fn7071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, F, G, H, I, J, K, L, N, O, P, Q, R, j, k, S int32
	var T, f, U, V, l, W, n, o, b, p, X, Y, q, Z, aa, r int32
	var ab, ac, s, t, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int32
	var u, v, ap, aq, g, ar, as, w, at, x, y, c, z, A, au, av int32
	var B, aw, ax, C, ay, az, d, e, D, E, h int32
	i = -1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+22))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+21))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Q != 0 {
		goto g
	}
	j = 20198636
h:
	k = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = Fn6954(m, P<<(uint(k)%32)|O, N, L, K, J, I, G<<(uint(k)%32)|H<<16|F, j, base.B2i32(S == 0), T)
	a = m.M
	if f != 0 {
		goto i
	}
	b = 0
j:
	if b == 0 {
		h = i
		goto b
	}
	if b == l2 {
		goto c
	}
	p = 12
	X = *(*int32)(unsafe.Add(a, uint32(b+p)))
	Y = *(*int32)(unsafe.Add(a, uint32(l2+p)))
	if X == Y {
		goto k
	}
	d = b
	e = 1
a:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		h = e
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		h = e
		goto b
	}
	Fn2144(m, d)
	a = m.M
	h = e
b:
	return h
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = R
	goto h
i:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f+12))))
	if U != 0 {
		goto l
	}
	l = 20198636
m:
	W = Fn6963(m, l, 16796775, f)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	b = W
	goto j
l:
	V = *(*int32)(unsafe.Add(a, uint32(f+24)))
	l = V
	goto m
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1+22))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1+21))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1+20))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1+19))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1+18))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1+17))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1+15))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+14))))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1+13))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1+12))))
	if an != 0 {
		goto n
	}
	u = 20198636
o:
	v = 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn6954(m, am<<(uint(v)%32)|al, ak, aj, ai, ah, ag, ae<<(uint(v)%32)|af<<16|ad, u, base.B2i32(ap == 0), aq)
	a = m.M
	if g != 0 {
		goto p
	}
	c = 0
q:
	if c == 0 {
		h = i
		goto b
	}
	if c != l3 {
		goto r
	}
	d = c
	e = 0
	goto a
k:
	q = 16
	Z = *(*int32)(unsafe.Add(a, uint32(b+q)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2+q)))
	if Z != aa {
		d = b
		e = 1
		goto a
	}
	r = 20
	ab = *(*int32)(unsafe.Add(a, uint32(b+r)))
	ac = *(*int32)(unsafe.Add(a, uint32(l2+r)))
	if ab == ac {
		goto c
	}
	d = b
	e = 1
	goto a
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	u = ao
	goto o
p:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(g+12))))
	if ar != 0 {
		goto s
	}
	w = 20198636
t:
	at = Fn6963(m, w, 16796775, g)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	c = at
	goto q
s:
	as = *(*int32)(unsafe.Add(a, uint32(g+24)))
	w = as
	goto t
r:
	z = 1
	A = 12
	au = *(*int32)(unsafe.Add(a, uint32(c+A)))
	av = *(*int32)(unsafe.Add(a, uint32(l3+A)))
	if au != av {
		d = c
		e = z
		goto a
	}
	B = 16
	aw = *(*int32)(unsafe.Add(a, uint32(c+B)))
	ax = *(*int32)(unsafe.Add(a, uint32(l3+B)))
	if aw != ax {
		d = c
		e = z
		goto a
	}
	C = 20
	ay = *(*int32)(unsafe.Add(a, uint32(c+C)))
	az = *(*int32)(unsafe.Add(a, uint32(l3+C)))
	d = c
	e = base.B2i32(ay != az)
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, R, q, v, S, e, w, b, x, T, y, U, V, z, W, X int32
	var A, B, Y, Z, C, aa, ab, D, E, c, F, r, G, H, ac, ad int32
	var ae, i, I, J, K, L, g, af, ag, h, j, s, ah, ai, aj, ak int32
	var d, k, f, al, N, am, an, n, t, ao, ap, aq, ar, O, as, at int32
	var l, u, P, Q, o int32
	_, _, _ = X, ab, al
	p = -1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if R == 0 {
		g = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if q == 20198636 {
		g = p
		goto b
	}
	v = 16788791
	S = m.G0
	e = S - 48
	m.G0 = e
	w = 20198636
	if q == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	b = Fn869(m, q, v, 16985065, e+32)
	a = m.M
	if b != 20198636 {
		goto j
	}
	c = b
a:
	m.G0 = e + 48
	if c != 0 {
		goto k
	}
	return 0
b:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	h = af<<8 | ag
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+17))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0+18))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0+19))))
	ak = m.G0
	d = ak - 48
	m.G0 = d
	k = Fn4415(m, 16921109, 16920985)
	a = m.M
	if k != 0 {
		goto l
	}
	o = 0
d:
	m.G0 = d + 48
	return o
k:
	if c != 20198636 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < F {
		g = p
		goto b
	}
	r = -1
	G = F + r
	*(*int32)(unsafe.Add(a, _consts[4])) = G
	if G != 0 {
		g = r
		goto b
	}
	K = r
	L = 20198636
n:
	Fn2144(m, L)
	a = m.M
	g = K
	goto b
j:
	if b == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x == 20474960 {
		goto o
	}
	T = Fn2627(m, x, 20474960)
	a = m.M
	if T == 0 {
		goto p
	}
o:
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if y != -1 {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if U == 0 {
		goto r
	}
	c = b
	goto a
f:
	Fn2144(m, b)
	a = m.M
	c = 0
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	C = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4103(m, aa, 17044639, e+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		c = C
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		c = C
		goto a
	}
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	z = 0
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	X = Fn4103(m, W, 16980265, e)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		goto f
	}
	c = z
	goto a
q:
	if uint32(y+-1) <= 4294967293 {
		goto g
	}
	c = b
	goto a
r:
	V = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if V < 1 {
		goto g
	}
	c = b
	goto a
m:
	H = 1
	ac = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if ac != 0 {
		i = H
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if ad != 0 {
		i = H
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c+20)))
	i = base.B2i32(ae != 0)
h:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		g = i
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		g = i
		goto b
	}
	K = i
	L = c
	goto n
l:
	f = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[141])))
	al = base.B2i32(uint32(j) < 3)
	if uint32(j) < 3 {
		n = f
		goto e
	}
	if h&3 != 0 {
		goto i
	}
	N = h & 65535
	am = base.I32_rem_u_s(N, int32(100))
	if am == 0 {
		goto s
	}
	n = f + 1
e:
	t = h + -1
	ao = base.I32_div_s(t, int32(4))
	ap = base.I32_div_s(t, int32(-100))
	aq = base.I32_div_s(t, int32(400))
	ar = base.I32_rem_s(h*365+ao+ap+aq+s+n+-359, int32(7))
	if uint32(j) < 3 {
		l = f
		goto c
	}
	if h&3 != 0 {
		l = f
		goto c
	}
	O = h & 65535
	as = base.I32_rem_u_s(O, int32(100))
	if as == 0 {
		goto t
	}
	l = f + 1
c:
	*(*int32)(unsafe.Add(a, uint32(d+32))) = g
	*(*int32)(unsafe.Add(a, uint32(d+24))) = ar
	*(*int32)(unsafe.Add(a, uint32(d+20))) = aj
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d+28))) = l + s
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	u = Fn867(m, k, 17038944, d)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		o = u
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	if Q != 0 {
		o = u
		goto d
	}
	Fn2144(m, k)
	a = m.M
	o = u
	goto d
i:
	n = f
	goto e
s:
	an = base.I32_rem_u_s(N, int32(400))
	if an != 0 {
		goto i
	}
	n = f + 1
	goto e
t:
	at = base.I32_rem_u_s(O, int32(400))
	if at != 0 {
		l = f
		goto c
	}
	l = f + 1
	goto c
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, e, o, p, b, f, q, g, r, s, t, u, C, h int32
	var v, i, c, w, x, y, j, z, A, B, d int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 0 {
		goto b
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		d = l
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if e == p {
		c = n
		w = e
		goto c
	}
	b = n
	f = e
	q = p
d:
	if 63 < b {
		h = q
		goto e
	}
	g = f + b<<2 + 4
	r = b + -64
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s == 0 {
		goto g
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		d = t
		goto a
	}
g:
	u = r + 1
	if u != 0 {
		g = g + 4
		r = u
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	h = C
e:
	v = 0
	i = *(*int32)(unsafe.Add(a, uint32(f+260)))
	if i != h {
		b = v
		f = i
		q = h
		goto d
	}
	c = v
	w = i
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if x < c {
		goto h
	}
	y = c
	j = c<<2 + w + 4
i:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == 0 {
		goto j
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		d = A
		goto a
	}
j:
	B = y + 1
	if B <= x {
		y = B
		j = j + 4
		goto i
	}
h:
	d = 0
a:
	return d
}
func Fn7253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, f, e, g, h, l, i, n, o, p, q, r, s, t, d int32
	var j, b int32
	_ = q
	k = m.G0
	c = k - 16
	m.G0 = c
	if l1 != 0 {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		g = 4
		h = *(*int32)(unsafe.Add(a, uint32(l1+g)))
		l = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
		if l&g != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			if uint32(e) < uint32(r) {
				d = *(*int32)(unsafe.Add(a, uint32(l1+e<<2+16)))
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < j {
					b = d
				} else {
					*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
					b = d
				}
			} else {
				s = 0
				t = *(*int32)(unsafe.Add(a, _consts[142]))
				Fn4116(m, t, 16929500)
				a = m.M
				b = s
			}
		} else {
			if l1 != 20198636 {
				n = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
				o = 0
				p = *(*int32)(unsafe.Add(a, _consts[6]))
				q = Fn4103(m, p, 16801625, c)
				a = m.M
				b = o
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(l0)))
				if 1073741823 < i {
					b = l0
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
					b = l0
				}
			}
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < f {
			b = l0
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
			b = l0
		}
	}
	m.G0 = c + 16
	return b
}
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, l, d, e, n, A, f, B, h, C, o, p, i, q, r, D int32
	var j, E, s, F, G, H, I, k, t, J, g, c, u, v, K, w int32
	var x, y, b int32
	_ = I
	z = m.G0
	l = 16
	d = z - l
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = 20482280
	A = m.G0
	f = A - l
	m.G0 = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if B&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == n {
		k = h
		goto c
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 2 {
		goto b
	}
	i = o + 20
	q = p + -1
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if D&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if E == n {
		k = j
		goto c
	}
d:
	s = q + -1
	if s != 0 {
		i = i + 4
		q = s
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16923199, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn873(m, 20298592, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 20150616 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4116(m, K, 17015509)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 20150616 {
		b = 20150616
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(w <= 1073741823) {
		b = 20150616
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	if x != 0 {
		b = 20150616
		goto a
	}
	y = 20150616
	Fn2144(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, l, d, e, n, A, f, B, h, C, o, p, i, q, r, D int32
	var j, E, s, F, G, H, I, k, t, J, g, c, u, v, K, w int32
	var x, y, b int32
	_ = I
	z = m.G0
	l = 16
	d = z - l
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = 20482280
	A = m.G0
	f = A - l
	m.G0 = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if B&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == n {
		k = h
		goto c
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 2 {
		goto b
	}
	i = o + 20
	q = p + -1
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if D&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if E == n {
		k = j
		goto c
	}
d:
	s = q + -1
	if s != 0 {
		i = i + 4
		q = s
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16923199, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn873(m, 20297448, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 20150616 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4116(m, K, 17015541)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 20150616 {
		b = 20150616
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(w <= 1073741823) {
		b = 20150616
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	if x != 0 {
		b = 20150616
		goto a
	}
	y = 20150616
	Fn2144(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7291(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, l, d, e, n, A, f, B, h, C, o, p, i, q, r, D int32
	var j, E, s, F, G, H, I, k, t, J, g, c, u, v, K, w int32
	var x, y, b int32
	_ = I
	z = m.G0
	l = 16
	d = z - l
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = 20482280
	A = m.G0
	f = A - l
	m.G0 = f
	B = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if B&2 == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if h == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == n {
		k = h
		goto c
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(e+172)))
	p = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if p < 2 {
		goto b
	}
	i = o + 20
	q = p + -1
g:
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if D&2 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(r+448)))
	if j == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if E == n {
		k = j
		goto c
	}
d:
	s = q + -1
	if s != 0 {
		i = i + 4
		q = s
		goto g
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = Fn4103(m, H, 16923199, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn873(m, 20302092, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 20150616 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto e
	}
	Fn2144(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4116(m, K, 17015477)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 20150616 {
		b = 20150616
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[143]))
	if !(w <= 1073741823) {
		b = 20150616
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[143])) = x
	if x != 0 {
		b = 20150616
		goto a
	}
	y = 20150616
	Fn2144(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, e, k, l, b, v, w, x, y, z, c, n, A, o int32
	var p, q, d, f, r, s, B, g, t, u, C, D int32
	if l1 < 0 {
		goto e
	}
	h = 8
	i = l0 + h
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = *(*int32)(unsafe.Add(a, uint32(j+h)))
	if uint32(int32(uint32(e)>>1)) <= uint32(l1) {
		goto f
	}
	b = l1 + 1
d:
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v == 1 {
		goto g
	}
	if -1 < b {
		goto h
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, x, 16907759)
	a = m.M
	d = w
a:
	if d == 0 {
		goto b
	}
	f = l0 + 8
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r == 0 {
		goto i
	}
	s = 16
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, d+s, B+s, r)
i:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
	return 0
b:
	return -1
e:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, D, 16929141)
	a = m.M
	goto b
f:
	if !(uint32(e) <= uint32(l1)) {
		return 0
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(e), float64(1.125)), base.F64_convert_i32_u(l1)) != 0 {
		goto j
	}
	k = 3
	if uint32(l1) < 9 {
		goto k
	}
	l = 6
l:
	b = int32(uint32(l1)>>(uint(k)%32)) + l1 + l
	goto d
j:
	b = l1 + 1
	goto d
k:
	l = k
	goto l
c:
	return 0
g:
	C = Fn779(m, i, b)
	a = m.M
	if C < 0 {
		goto b
	}
	goto c
h:
	if b == 0 {
		d = 20268832
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, z, 16928966)
		a = m.M
		d = y
		goto a
	}
	c = Fn2372(m, b+17)
	a = m.M
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = n + 1
n:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(c+b+16))) = uint8(A)
	p = c
o:
	q = p
p:
	d = q
	goto a
m:
	o = Fn4137(m)
	a = m.M
	if o != 0 {
		p = o
		goto o
	}
	q = 0
	goto p
}
func Fn7451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, b, x, y, z, k, A, B, C, D, l, E, g, n, F, G int32
	var H, I, J, K, o, p, L, N, q, j, O, P, Q, e, h, r int32
	var R, S, T, c, U, V, W, X, Y, Z, aa, i, s, t, d, f int32
	var u, v int64
	_ = Z
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != 0 {
		goto c
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, z, 16952359)
	a = m.M
	f = y
b:
	m.G0 = b + 48
	return f
c:
	k = 4
	A = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&k == 0 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, D, 16924622)
		a = m.M
		f = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 44
	l = 16
	E = m.G0
	g = E - l
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b + l
	n = 4
	F = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&n != 0 {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, I, 16924329)
	a = m.M
	o = H
e:
	m.G0 = g + 16
	if o == 0 {
		f = 0
		goto b
	}
	p = l0 + 16
	L = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	N = L&254 | base.I32_wrap_i64(u)&1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(N)
	v = int64(uint64(u) >> 1)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	q = 20198636
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j == q {
		f = q
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	P = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if j == P {
		goto f
	}
	c = Fn2167(m, j, 20298988)
	a = m.M
	if c != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = e + 16
	f = d
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	K = Fn4230(m, l1, l1+16, J, 16792052, g+12, 0)
	a = m.M
	o = K
	goto e
f:
	r = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if r == 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if R != 0 {
		d = 0
		goto a
	}
h:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, h, T, 16920368)
	a = m.M
	d = S
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	U = Fn2184(m, c)
	a = m.M
	if U != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = Fn4108(m, h, Y, 16927714, e)
	a = m.M
	i = X
j:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		d = i
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		d = i
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = i
	goto a
i:
	aa = Fn868(m, h, c, 17039042, b)
	a = m.M
	i = aa
	goto j
}
func Fn7462(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, d, r, s, g, t, u, h, v, b, i, e, w, x, j, k int32
	var y, c, l, z, A, n, o, p, q int32
	f = l0 + 36
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 != 0 {
		goto b
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(r)
	s = 257
	*(*uint16)(unsafe.Add(a, uint32(l0+50))) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = 0
d:
	if d == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	return 0
b:
	g = Fn12685(m, l1)
	a = m.M
	if -1 < g {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, u, 16900328)
	a = m.M
	b = t
f:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	if b != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = d
	return -1
e:
	h = 0
	v = Fn3050(m, l1, g, 1, h, h)
	a = m.M
	b = v
	goto f
g:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+51))) = uint8(e)
	w = base.B2i32(i == e)
	*(*uint8)(unsafe.Add(a, uint32(l0+50))) = uint8(w)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(l0+52))) = uint8(base.B2i32(x != e))
	if i == e {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if j&32 == 0 {
		goto h
	}
	if j&64 != 0 {
		goto i
	}
	k = 28
j:
	c = b + k
k:
	l = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if z != 10 {
		o = c
		goto l
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if A != 0 {
		goto m
	}
	n = 0
n:
	o = n
l:
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	goto d
h:
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	c = y
	goto k
i:
	k = 20
	goto j
m:
	n = c
	goto n
}
func Fn7566(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, b, L, N, O, i, j, k, P, c, l, Q, R, n, o, S int32
	var T, U, f, V, W, X, p, Y, q, Z, r, s, aa, t, g, u int32
	var v, ab, w, x, y, z, A, ac, d, B, ad, ae, C, af, D, E int32
	var F, G, ag, H, ah, e, I, ai, aj, J, h int32
	var ak int64
	K = m.G0
	b = K - 48
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(O+12)))
	j = Fn12692(m, i, 46)
	a = m.M
	if j != 0 {
		goto e
	}
	k = i
f:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	P = m.G0
	c = P - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	l = c + 12
	Fn2994(m, l)
	a = m.M
	Q = Fn3065(m, l, 17033280, b)
	a = m.M
	if -1 < Q {
		goto g
	}
	Fn2998(m, c+12)
	a = m.M
	n = 0
h:
	m.G0 = c + 48
	h = n
c:
	m.G0 = b + 48
	return h
d:
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	S = *(*int32)(unsafe.Add(a, uint32(o+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&1 == 0 {
		goto a
	}
	U = m.G0
	f = U - 16
	m.G0 = f
	V = Fn1653(m, o, f+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, X, 16900847)
	a = m.M
i:
	m.G0 = f + 16
	switch V + 1 {
	case 0:
		goto j
	default:
	case 2:
		goto k
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(ab+12)))
	x = Fn12692(m, w, 46)
	a = m.M
	if x != 0 {
		goto l
	}
	y = w
m:
	z = 12
	ak = *(*int64)(unsafe.Add(a, uint32(l0+z)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	A = b + 16
	ac = m.G0
	d = ac - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = A
	B = d + z
	Fn2994(m, B)
	a = m.M
	ad = Fn3065(m, B, 17037496, A)
	a = m.M
	if -1 < ad {
		goto n
	}
	Fn2998(m, d+12)
	a = m.M
	C = 0
o:
	m.G0 = d + 48
	h = C
	goto c
e:
	k = j + 1
	goto f
g:
	R = Fn3011(m, c+12)
	a = m.M
	n = R
	goto h
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+12)))
	E = Fn12692(m, D, 46)
	a = m.M
	if E != 0 {
		goto p
	}
	F = D
q:
	G = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	H = b + 32
	ah = m.G0
	e = ah - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = H
	I = e + G
	Fn2994(m, I)
	a = m.M
	ai = Fn3065(m, I, 17037326, H)
	a = m.M
	if -1 < ai {
		goto r
	}
	Fn2998(m, e+12)
	a = m.M
	J = 0
s:
	m.G0 = e + 48
	h = J
	goto c
j:
	p = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if q == p {
		r = p
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = Z
t:
	if r == 0 {
		goto a
	}
	s = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	t = aa + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if g == s {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	goto a
l:
	y = x + 1
	goto m
n:
	ae = Fn3011(m, d+12)
	a = m.M
	C = ae
	goto o
p:
	F = E + 1
	goto q
r:
	aj = Fn3011(m, e+12)
	a = m.M
	J = aj
	goto s
}
func Fn7633(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, h, i, j, v, d, k, e, l, n, o, w, p, q, r int32
	var b, f, s, t, u int32
	g = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	j = l0 + 12
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if v < 1 {
		goto d
	}
	d = l0 + 24
	k = 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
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
	o = k + 1
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if o < w {
		d = d + 4
		k = o
		goto e
	}
d:
	p = l0 + 20
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = r
	if q == r {
		goto c
	}
	b = q
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 1 {
		goto g
	}
	if !(1073741823 < f) {
		*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
		return 0
	}
c:
	return 0
g:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	t = b + 20
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	Fn2144(m, b)
	a = m.M
	if u != 0 {
		b = u
		goto f
	}
	goto c
	goto c
}
func Fn7645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, e, c, o, p, q, f, r, g, h, i, s, d, t, u, v int32
	var w, x, j, y, k, l, z, b int32
	_ = x
	n = m.G0
	e = 16
	c = n - e
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&e == 0 {
		d = 0
		t = Fn516(m, l0, l4, d)
		a = m.M
		if t == d {
			j = 1
			*(*int32)(unsafe.Add(a, uint32(l3))) = j
			*(*int32)(unsafe.Add(a, uint32(l2))) = j
			y = *(*int32)(unsafe.Add(a, uint32(l4+8)))
			*(*int32)(unsafe.Add(a, uint32(l1))) = y
			k = *(*int32)(unsafe.Add(a, uint32(l4)))
			if k != 0 {
				b = k
			} else {
				l = 0
				z = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4116(m, z, 16986343)
				a = m.M
				Fn515(m, l4)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(l4))) = l
				b = l
			}
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			v = *(*int32)(unsafe.Add(a, uint32(u+12)))
			*(*int32)(unsafe.Add(a, uint32(c))) = v
			w = *(*int32)(unsafe.Add(a, _consts[6]))
			x = Fn4103(m, w, 17044730, c)
			a = m.M
			b = d
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l1))) = q
		f = l0 + 16
		r = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l3))) = int32(uint32(r)>>2) & 7
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		h = *(*int32)(unsafe.Add(a, uint32(f)))
		if h&32 == g {
			s = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			b = s
		} else {
			if h&64 != 0 {
				i = 20
			} else {
				i = 28
			}
			b = l0 + i
		}
	}
	m.G0 = c + 16
	return b
}
func Fn7671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, i, I, j, c, q, d, r, J, K, L, b, N, O, P, e int32
	var Q, s, t, u, v, R, k, l, w, S, f, x, y, T, z, g int32
	var A, B, n, U, C, V, D, o, W, h, X, E, F, Y, Z, aa int32
	var ab, G, ac, ad, p int32
	_ = ab
	H = m.G0
	i = H - 16
	m.G0 = i
	if l4 == 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	j = I + l3
b:
	c = 0
	q = Fn4244(m, l2, l3, c, l4, 20494268, 2, 3, c, c, i+4)
	a = m.M
	if q == c {
		p = c
		goto c
	}
	d = q
	r = j
i:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == 2 {
		o = 0
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = Fn507(m, L)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	z = -1
l:
	g = z
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if g != -1 {
		o = g
		goto d
	}
j:
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if C == n {
		D = n
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = V
m:
	if D != 0 {
		p = n
		goto c
	}
	o = -1
d:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if X&2 != 0 {
		goto n
	}
	F = 16917258
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4103(m, aa, F, h)
	a = m.M
	G = Z
p:
	m.G0 = h + 16
	ac = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = Fn7672(m, ac, l0, K, J, o, 0)
	a = m.M
	p = ad
c:
	m.G0 = i + 16
	return p
h:
	if l2 == 0 {
		j = l3
		goto b
	}
	if l3&-2 != 2 {
		j = l3
		goto b
	}
	d = l2
	r = l3
	goto i
k:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4116(m, P, 16951298)
		a = m.M
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		Q = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = Q * (1 - e&3)
		goto f
	}
	s = 3
	t = int32(uint32(e) >> (uint(s) % 32))
	u = e & s
	v = t<<2 + b
	R = *(*int32)(unsafe.Add(a, uint32(v+8)))
	k = R
	l = v + 4
	w = t + -1
q:
	if 3 < uint32(k) {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	f = S | k<<30
	x = w + -1
	if 0 < x {
		k = f
		l = l + -4
		w = x
		goto q
	}
	if f < 0 {
		goto r
	}
	g = f * (1 - u)
	goto f
a:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, T, 16803312)
	a = m.M
	goto e
r:
	if uint32(u) < 2 {
		goto a
	}
	y = -2147483648
	if f == y {
		z = y
		goto l
	}
	goto a
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if E != 0 {
		G = E
		goto p
	}
	F = 16923433
	goto o
}
func Fn7729(m *base.Module, l0 int32) {
	a := m.M
	var g, h, s, e, i, t, f, j, k, l, n, u, d, v, o, p int32
	var q, c, b, w, r, x, y, z, A, B, C int32
	_, _, _, _, _, _ = s, t, u, v, w, C
	g = l0 + 40
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if 1 < h {
		goto e
	}
	s = 920
	e = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if e != 0 {
		goto f
	}
	i = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(i)
	if e == 0 {
		goto h
	}
	t = Fn4595(m, 20243960, -1, 0)
	a = m.M
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto i
	}
	j = 4
	k = l0 + j
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	*(*int32)(unsafe.Add(a, uint32(f+j))) = l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(k))) = n
i:
	u = 920
	d = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	v = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	o = d
k:
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(o)
	if d == 1 {
		goto a
	}
	p = 20243960
	q = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	if q&1 == 0 {
		goto b
	}
	c = q
l:
	if c&2 == 0 {
		goto m
	}
	Fn4674(m, p, 1904, p)
	a = m.M
a:
	x = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if x != 3 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if y == 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	A = Fn12714(m, z)
	a = m.M
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = Fn12646(m, 17055761, 39, 1, B)
	a = m.M
c:
	Fn2361(m, l0)
	a = m.M
e:
	return
f:
	i = e
	goto g
j:
	o = 0
	goto k
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto b
m:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[123])))
	w = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	r = b
p:
	*(*uint8)(unsafe.Add(a, _consts[123])) = uint8(r)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto l
	}
	goto n
o:
	r = 0
	goto p
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 4
	goto c
}
func Fn7804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aa, ab, c, ac, x, n, ad, ae, af, ag, ah, h, o, ai, f, aj int32
	var ak, al, p, am, y, q, an, z, ao, b, ap, A, B, aq, ar, as int32
	var C, i, D, at, au, av, g, r, E, aw, ax, ay, az, aA, aB, s int32
	var d int32
	var F, G, t, H, j, u, I, J, aC, K, v, L, N, O, aD, e int64
	var P, k, Q, R, w, S, T, U, V, W, X, Y, Z, l int64
	_, _ = al, au
	aa = 0
	ab = m.G0
	c = ab - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	ac = m.G0
	x = 16
	n = ac - x
	m.G0 = n
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ae = Fn5018(m, ad, 16874742, 16985065, c)
	a = m.M
	m.G0 = n + x
	if ae < 0 {
		d = aa
		goto a
	}
	af = Fn4873(m, c+16, l1, 3, 1000000000)
	a = m.M
	if af != 0 {
		d = 0
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if -1 < F {
		goto i
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, ah, 16908498)
	a = m.M
	d = ag
a:
	m.G0 = c + 48
	return d
i:
	h = 0
	o = c + 24
	ai = m.G0
	f = ai - 16
	m.G0 = f
	aj = Fn12324(m, 20130272, f)
	a = m.M
	if aj == h {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[140]))
	al = Fn4141(m, ak)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	y = -1
l:
	m.G0 = f + 16
	if y < 0 {
		d = h
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(c)+24))
	K = aC + F
	v = 1000000000
	L = base.I64_div_s(K, v)
	N = K - L*v
	O = N >> 63
	*(*int64)(unsafe.Add(a, uint32(c+32))) = O + L
	aD = O&v + N
	*(*uint32)(unsafe.Add(a, uint32(c+40))) = uint32(aD)
m:
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, q)
	a = m.M
	an = 1
	z = c + 32
	ao = m.G0
	b = ao - 112
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*uint16)(unsafe.Add(a, uint32(b)+104)) = uint16(an)
	ap = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 999999999 < uint32(A) {
		i = 28
		goto n
	}
	P = *(*int64)(unsafe.Add(a, uint32(z)))
	if P < 0 {
		l = e
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	k = 0
	Fn12735(m, b, P, k, 1000000000, k, b+20)
	a = m.M
	Q = -1
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	w = k - R&1
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if base.B2i32(w^R != k)|base.B2i32(aq != B) != 0 {
		l = Q
		goto b
	}
	if w < 0 {
		l = Q
		goto b
	}
	S = -1
	T = *(*int64)(unsafe.Add(a, uint32(b)))
	U = T + base.I64_extend_i32_u(A)
	V = 0
	W = base.I64_extend_i32_u(base.B2i32(uint64(U) < uint64(T))) + w
	X = V - W&1
	if X < V {
		goto o
	}
	Y = U
p:
	if X^W != 0 {
		goto q
	}
	Z = Y
r:
	l = Z
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	ar = Fn12371(m, b+64, b+24, 1, b+60)
	a = m.M
	as = int32(*(*uint16)(unsafe.Add(a, uint32(b)+32)))
	if (ar|as)&65535 != 0 {
		goto s
	}
	C = 0
t:
	i = C
n:
	m.G0 = b + 112
	if q != 0 {
		goto u
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = 9223372036854775807
	t = *(*int64)(unsafe.Add(a, uint32(f)))
	H = t + 9223372036
	if uint64(H) < 18446744073 {
		goto v
	}
	j = t>>63 ^ G
w:
	p = *(*int32)(unsafe.Add(a, uint32(f)+8))
	u = base.I64_extend_i32_s(p)
	if p < 1 {
		goto x
	}
	if u^9223372036854775807 < j {
		J = G
		goto c
	}
d:
	*(*int64)(unsafe.Add(a, uint32(o))) = j + u
	if 18446744073 <= uint64(H) {
		goto e
	}
	y = 0
	goto l
v:
	j = t * 1000000000
	goto w
e:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, am, 16803517)
	a = m.M
	goto k
c:
	*(*int64)(unsafe.Add(a, uint32(o))) = J
	goto e
x:
	if p == 0 {
		goto d
	}
	I = int64(-9223372036854775807 - 1)
	if I-u <= j {
		goto d
	}
	J = I
	goto c
y:
	d = 20198636
	goto a
o:
	Y = S
	goto p
q:
	Z = S
	goto r
s:
	C = 58
	goto t
z:
	if i == 27 {
		goto A
	}
	if i == 0 {
		goto y
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = i
	at = *(*int32)(unsafe.Add(a, _consts[140]))
	au = Fn4139(m, at, D, D)
	a = m.M
	d = h
	goto a
u:
	Fn4781(m, q)
	a = m.M
	goto z
A:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	r = g + 12
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E&16 == av {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw & -17
	Fn4219(m, g)
	a = m.M
B:
	if E&8 == 0 {
		goto f
	}
	ax = Fn4282(m, g)
	a = m.M
	if 0 <= ax {
		goto f
	}
	s = -1
g:
	if s == 0 {
		goto m
	}
	d = h
	goto a
f:
	ay = *(*int32)(unsafe.Add(a, uint32(g+8)))
	az = Fn4829(m)
	a = m.M
	if az == 0 {
		goto h
	}
	aA = Fn4809(m)
	a = m.M
	if ay != aA {
		goto h
	}
	aB = Fn6924(m, g)
	a = m.M
	if !(0 <= aB) {
		s = -1
		goto g
	}
h:
	s = 0
	goto g
}
func Fn7912(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, W, t, u, e, X, v, w, f, Y, x, y, g, Z int32
	var z, A, h, aa, B, C, i, ab, D, E, j, ac, F, G, k, ad int32
	var H, I, J, ae, af, ag, K, L, q, ah, o, N, ai, aj, O, ak int32
	var al, P, am, an, ao, ap, l, p, aq, ar, n, as, Q, R, S, r int32
	var at, T, au, U, V, b int32
	_, _ = af, ao
	s = 0
	c = -1
	d = Fn1648(m, s)
	a = m.M
	W = Fn4654(m, l0, 16990529, d)
	a = m.M
	if d == s {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	if W < 0 {
		b = c
		goto a
	}
	e = Fn1648(m, 2)
	a = m.M
	X = Fn4654(m, l0, 16990723, e)
	a = m.M
	if e == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	if X < 0 {
		b = c
		goto a
	}
	f = Fn1648(m, 3)
	a = m.M
	Y = Fn4654(m, l0, 16990236, f)
	a = m.M
	if f == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if Y < 0 {
		b = c
		goto a
	}
	g = Fn1648(m, 4)
	a = m.M
	Z = Fn4654(m, l0, 16968593, g)
	a = m.M
	if g == 0 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto f
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	if Z < 0 {
		b = c
		goto a
	}
	h = Fn1648(m, 5)
	a = m.M
	aa = Fn4654(m, l0, 16978523, h)
	a = m.M
	if h == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto g
	}
	Fn2144(m, h)
	a = m.M
g:
	if aa < 0 {
		b = c
		goto a
	}
	i = Fn1648(m, 1)
	a = m.M
	ab = Fn4654(m, l0, 16993300, i)
	a = m.M
	if i == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto h
	}
	Fn2144(m, i)
	a = m.M
h:
	if ab < 0 {
		b = c
		goto a
	}
	j = Fn1648(m, 6)
	a = m.M
	ac = Fn4654(m, l0, 16986634, j)
	a = m.M
	if j == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto i
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto i
	}
	Fn2144(m, j)
	a = m.M
i:
	if ac < 0 {
		b = c
		goto a
	}
	k = Fn1648(m, 127)
	a = m.M
	ad = Fn4654(m, l0, 16969296, k)
	a = m.M
	if k == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto j
	}
	Fn2144(m, k)
	a = m.M
j:
	if ad < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J == 20198044 {
		goto l
	}
	ae = Fn2627(m, J, 20198044)
	a = m.M
	if ae != 0 {
		goto l
	}
	af = Fn4136(m)
	a = m.M
	K = 0
n:
	L = 0
	q = Fn4149(m, 16864153, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	ah = m.G0
	o = ah - 16
	m.G0 = o
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N == 20198044 {
		goto m
	}
	ai = Fn2627(m, N, 20198044)
	a = m.M
	if ai != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, aj, 16923486)
	a = m.M
	l = -1
b:
	m.G0 = o + 16
	if l < 0 {
		b = c
		goto a
	}
	p = -660
o:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	n = Fn1648(m, ar)
	a = m.M
	as = Fn4654(m, l0, aq, n)
	a = m.M
	if n == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		goto k
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		goto k
	}
	Fn2144(m, n)
	a = m.M
k:
	if as < 0 {
		b = c
		goto a
	}
	S = p + 12
	if S != 0 {
		p = S
		goto o
	}
	r = 0
	at = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*int32)(unsafe.Add(a, uint32(at+88)))
	if T == r {
		U = r
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = au
p:
	if U != 0 {
		goto q
	}
	V = r
r:
	b = V
a:
	return b
l:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	K = ag
	goto n
m:
	if q != 0 {
		goto s
	}
	O = -1
	ak = Fn4117(m)
	a = m.M
	if ak != 0 {
		l = O
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, al, 16986391)
	a = m.M
	l = O
	goto b
s:
	P = Fn2105(m, l0)
	a = m.M
	if P == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[1]))
		an = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = an
		ao = Fn4103(m, am, 16964383, o)
		a = m.M
		l = -1
		goto b
	}
	ap = Fn1870(m, P, 16864160, q)
	a = m.M
	l = ap
	goto b
q:
	V = -1
	goto r
}
func Fn8081(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, p, q, b, r, e, j, s, f, k, g, l, h, t, i, u int32
	var n, o, c int32
	d = -2
	if l0 == 0 {
		c = d
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		c = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if q == 0 {
		c = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		c = d
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if r != l0 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	switch e + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		c = d
		goto a
	default:
	}
	if e == 666 {
		goto b
	}
	if e != 42 {
		c = d
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if -1 < f {
		g = f
		goto c
	}
	k = 0 - f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	g = k
c:
	if g == 2 {
		goto d
	}
	l = 42
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if g != 2 {
		goto f
	}
	h = 0
	t = Fn8075(m, h, h, h)
	a = m.M
	n = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 19564872
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 19564852
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 19564832
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	Fn8101(m, b)
	a = m.M
	c = 0
a:
	return c
d:
	l = 57
	goto e
f:
	i = 0
	u = Fn8072(m, i, i, i)
	a = m.M
	n = u
	goto g
}
func Fn8116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c0, e4, b, et, cu, e5, en, i, e6, j, e7, p, e8, e9, c, eu int32
	var cv, aZ, s, eo, fa, c1, v, cw, c2, fb, cx, w, c3, fc, c4, x int32
	var c5, fd, c6, y, cy, c7, fe, z, cz, c8, ff, A, c9, fg, B, da int32
	var fh, C, db, fi, D, dc, fj, E, dd, fk, F, de, fl, a0, df, fm int32
	var a1, dg, fn, G, dh, fo, f, ev, H, di, fp, ew, a2, fq, dj, I int32
	var fr, dk, J, fs, dl, K, ft, L, fu, N, fv, O, fw, P, fx, Q int32
	var fy, R, fz, S, fA, T, fB, U, fC, V, fD, W, fE, cA, fF, cB int32
	var fG, ex, cC, fH, dm, cD, fI, ey, a3, fJ, dn, a4, fK, a5, fL, a6 int32
	var fM, a7, fN, a8, fO, a9, fP, ba, fQ, bb, fR, bc, fS, bd, fT, be int32
	var fU, bf, fV, bg, fW, do, bh, fX, dp, bi, fY, dq, bj, fZ, dr, bk int32
	var f0, bl, f1, bm, f2, bn, f3, bo, f4, bp, f5, bq, f6, br, f7, bs int32
	var f8, bt, f9, cE, ga, ds, gb, ez, eA, eB, eC, eD, eE, ep, eF, eq int32
	var eG, k, gc, l, gd, q, ge, gf, d, eH, cF, bu, t, er, gg, dt int32
	var X, cG, du, gh, cH, Y, dv, gi, dw, Z, dx, gj, dy, aa, cI, dz int32
	var gk, ab, cJ, dA, gl, ac, dB, gm, ad, dC, gn, ae, dD, gp, af, dE int32
	var gq, ag, dF, gr, ah, dG, gs, bv, dH, gt, bw, dI, gu, ai, dJ, gv int32
	var g, eI, aj, dK, gw, eJ, bx, gx, dL, ak, gy, dM, al, gz, dN, am int32
	var gA, an, gB, ao, gC, ap, gD, aq, gE, ar, gF, as, gG, at, gH, au int32
	var gI, av, gJ, aw, gK, ax, gL, cK, gM, cL, gN, eK, cM, gO, dO, cN int32
	var gP, eL, by, gQ, dP, bz, gR, bA, gS, bB, gT, bC, gU, bD, gV, bE int32
	var gW, bF, gX, bG, gY, bH, gZ, bI, g0, bJ, g1, bK, g2, bL, g3, dQ int32
	var bM, g4, dR, bN, g5, dS, bO, g6, dT, bP, g7, bQ, g8, bR, g9, bS int32
	var ha, bT, hb, bU, hc, bV, hd, bW, he, bX, hf, bY, hg, cO, hh, dU int32
	var hi, eM, eN, eO, eP, eQ, eR, hj, eS, cP, eT, n, hk, o, hl, r int32
	var hm, hn, e, eU, cQ, bZ, u, es, ho, dV, ay, cR, dW, hp, cS, az int32
	var dX, hq, dY, aA, dZ, hr, d0, aB, cT, d1, hs, aC, cU, d2, ht, aD int32
	var d3, hu, aE, d4, hv, aF, d5, hw, aG, d6, hx, aH, d7, hy, aI, d8 int32
	var hz, b0, d9, hA, b1, ea, hB, aJ, eb, hC, h, eV, aK, ec, hD, eW int32
	var b2, hE, ed, aL, hF, ee, aM, hG, ef, aN, hH, aO, hI, aP, hJ, aQ int32
	var hK, aR, hL, aS, hM, aT, hN, aU, hO, aV, hP, aW, hQ, aX, hR, aY int32
	var hS, cV, hT, cW, hU, eX, cX, hV, eg, cY, hW, eY, b3, hX, eh, b4 int32
	var hY, b5, hZ, b6, h0, b7, h1, b8, h2, b9, h3, ca, h4, cb, h5, cc int32
	var h6, cd, h7, ce, h8, cf, h9, cg, ia, ei, ch, ib, ej, ci, ic, ek int32
	var cj, id, el, ck, ie, cl, ig, cm, ih, cn, ii, co, ij, cp, ik, cq int32
	var il, cr, im, cs, in, ct, io, cZ, ip, em, iq, eZ, e0, e1, e2, e3 int32
	var ir, is, it, iu int64
	c0 = 0
	e4 = m.G0
	b = e4 - 144
	m.G0 = b
	ir = *(*int64)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ir
	is = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b))) = is
	et = int32(uint32(l2) >> 6)
	cu = l2 & 63
	e5 = base.B2i32(cu == c0)
	en = et - e5&base.B2i32(et != c0)
	if en == c0 {
	} else {
		i = b + 12
		e6 = *(*int32)(unsafe.Add(a, uint32(i)))
		j = b + 8
		e7 = *(*int32)(unsafe.Add(a, uint32(j)))
		p = b + 4
		e8 = *(*int32)(unsafe.Add(a, uint32(p)))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)))
		c = l1
		eu = en
		cv = e6
		aZ = e7
		s = e8
		eo = e9
		for {
			fa = *(*int32)(unsafe.Add(a, uint32(c)))
			c1 = 7
			v = base.I32_rotl(eo+fa+((aZ^cv)&s^cv)+-680876936, c1) + s
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			cw = 4
			c2 = c + cw
			fb = *(*int32)(unsafe.Add(a, uint32(c2)))
			cx = 12
			w = base.I32_rotl(cv+fb+((s^aZ)&v^aZ)+-389564586, cx) + v
			*(*int32)(unsafe.Add(a, uint32(i))) = w
			c3 = c + 8
			fc = *(*int32)(unsafe.Add(a, uint32(c3)))
			c4 = 17
			x = base.I32_rotl(aZ+fc+((v^s)&w^s)+606105819, c4) + w
			*(*int32)(unsafe.Add(a, uint32(j))) = x
			c5 = c + cx
			fd = *(*int32)(unsafe.Add(a, uint32(c5)))
			c6 = 22
			y = base.I32_rotl(s+fd+((w^v)&x^v)+-1044525330, c6) + x
			*(*int32)(unsafe.Add(a, uint32(p))) = y
			cy = 16
			c7 = c + cy
			fe = *(*int32)(unsafe.Add(a, uint32(c7)))
			z = base.I32_rotl(v+fe+((x^w)&y^w)+-176418897, c1) + y
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			cz = 20
			c8 = c + cz
			ff = *(*int32)(unsafe.Add(a, uint32(c8)))
			A = base.I32_rotl(w+ff+((y^x)&z^x)+1200080426, cx) + z
			*(*int32)(unsafe.Add(a, uint32(i))) = A
			c9 = c + 24
			fg = *(*int32)(unsafe.Add(a, uint32(c9)))
			B = base.I32_rotl(fg+x+((z^y)&A^y)+-1473231341, c4) + A
			*(*int32)(unsafe.Add(a, uint32(j))) = B
			da = c + 28
			fh = *(*int32)(unsafe.Add(a, uint32(da)))
			C = base.I32_rotl(fh+y+((A^z)&B^z)+-45705983, c6) + B
			*(*int32)(unsafe.Add(a, uint32(p))) = C
			db = c + 32
			fi = *(*int32)(unsafe.Add(a, uint32(db)))
			D = base.I32_rotl(fi+z+((B^A)&C^A)+1770035416, c1) + C
			*(*int32)(unsafe.Add(a, uint32(b))) = D
			dc = c + 36
			fj = *(*int32)(unsafe.Add(a, uint32(dc)))
			E = base.I32_rotl(fj+A+((C^B)&D^B)+-1958414417, cx) + D
			*(*int32)(unsafe.Add(a, uint32(i))) = E
			dd = c + 40
			fk = *(*int32)(unsafe.Add(a, uint32(dd)))
			F = base.I32_rotl(fk+B+((D^C)&E^C)+-42063, c4) + E
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			de = c + 44
			fl = *(*int32)(unsafe.Add(a, uint32(de)))
			a0 = base.I32_rotl(fl+C+((E^D)&F^D)+-1990404162, c6) + F
			*(*int32)(unsafe.Add(a, uint32(p))) = a0
			df = c + 48
			fm = *(*int32)(unsafe.Add(a, uint32(df)))
			a1 = base.I32_rotl(fm+D+((F^E)&a0^E)+1804603682, c1) + a0
			*(*int32)(unsafe.Add(a, uint32(b))) = a1
			dg = c + 52
			fn = *(*int32)(unsafe.Add(a, uint32(dg)))
			G = base.I32_rotl(fn+E+((a0^F)&a1^F)+-40341101, cx) + a1
			*(*int32)(unsafe.Add(a, uint32(i))) = G
			dh = c + 56
			fo = *(*int32)(unsafe.Add(a, uint32(dh)))
			f = -1
			ev = G ^ f
			H = base.I32_rotl(fo+F+(G&a1|a0&ev)+-1502002290, c4) + G
			*(*int32)(unsafe.Add(a, uint32(j))) = H
			di = c + 60
			fp = *(*int32)(unsafe.Add(a, uint32(di)))
			ew = H ^ f
			a2 = base.I32_rotl(fp+a0+(H&G|a1&ew)+1236535329, c6) + H
			*(*int32)(unsafe.Add(a, uint32(p))) = a2
			fq = *(*int32)(unsafe.Add(a, uint32(c2)))
			dj = 5
			I = base.I32_rotl(fq+a1+(a2&G|H&ev)+-165796510, dj) + a2
			*(*int32)(unsafe.Add(a, uint32(b))) = I
			fr = *(*int32)(unsafe.Add(a, uint32(c9)))
			dk = 9
			J = base.I32_rotl(fr+G+(I&H|a2&ew)+-1069501632, dk) + I
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			fs = *(*int32)(unsafe.Add(a, uint32(de)))
			dl = 14
			K = base.I32_rotl(fs+H+((J^I)&a2^I)+643717713, dl) + J
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			ft = *(*int32)(unsafe.Add(a, uint32(c)))
			L = base.I32_rotl(ft+a2+((K^J)&I^J)+-373897302, cz) + K
			*(*int32)(unsafe.Add(a, uint32(p))) = L
			fu = *(*int32)(unsafe.Add(a, uint32(c8)))
			N = base.I32_rotl(fu+I+((L^K)&J^K)+-701558691, dj) + L
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			fv = *(*int32)(unsafe.Add(a, uint32(dd)))
			O = base.I32_rotl(fv+J+((N^L)&K^L)+38016083, dk) + N
			*(*int32)(unsafe.Add(a, uint32(i))) = O
			fw = *(*int32)(unsafe.Add(a, uint32(di)))
			P = base.I32_rotl(fw+K+((O^N)&L^N)+-660478335, dl) + O
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			fx = *(*int32)(unsafe.Add(a, uint32(c7)))
			Q = base.I32_rotl(fx+L+((P^O)&N^O)+-405537848, cz) + P
			*(*int32)(unsafe.Add(a, uint32(p))) = Q
			fy = *(*int32)(unsafe.Add(a, uint32(dc)))
			R = base.I32_rotl(fy+N+((Q^P)&O^P)+568446438, dj) + Q
			*(*int32)(unsafe.Add(a, uint32(b))) = R
			fz = *(*int32)(unsafe.Add(a, uint32(dh)))
			S = base.I32_rotl(fz+O+((R^Q)&P^Q)+-1019803690, dk) + R
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			fA = *(*int32)(unsafe.Add(a, uint32(c5)))
			T = base.I32_rotl(fA+P+((S^R)&Q^R)+-187363961, dl) + S
			*(*int32)(unsafe.Add(a, uint32(j))) = T
			fB = *(*int32)(unsafe.Add(a, uint32(db)))
			U = base.I32_rotl(fB+Q+((T^S)&R^S)+1163531501, cz) + T
			*(*int32)(unsafe.Add(a, uint32(p))) = U
			fC = *(*int32)(unsafe.Add(a, uint32(dg)))
			V = base.I32_rotl(fC+R+((U^T)&S^T)+-1444681467, dj) + U
			*(*int32)(unsafe.Add(a, uint32(b))) = V
			fD = *(*int32)(unsafe.Add(a, uint32(c3)))
			W = base.I32_rotl(fD+S+((V^U)&T^U)+-51403784, dk) + V
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			fE = *(*int32)(unsafe.Add(a, uint32(da)))
			cA = base.I32_rotl(fE+T+((W^V)&U^V)+1735328473, dl) + W
			*(*int32)(unsafe.Add(a, uint32(j))) = cA
			fF = *(*int32)(unsafe.Add(a, uint32(df)))
			cB = base.I32_rotl(fF+U+((cA^W)&V^W)+-1926607734, cz) + cA
			*(*int32)(unsafe.Add(a, uint32(p))) = cB
			fG = *(*int32)(unsafe.Add(a, uint32(c8)))
			ex = cB ^ cA
			cC = base.I32_rotl(fG+V+(ex^W)+-378558, cw) + cB
			*(*int32)(unsafe.Add(a, uint32(b))) = cC
			fH = *(*int32)(unsafe.Add(a, uint32(db)))
			dm = 11
			cD = base.I32_rotl(fH+W+(cC^ex)+-2022574463, dm) + cC
			*(*int32)(unsafe.Add(a, uint32(i))) = cD
			fI = *(*int32)(unsafe.Add(a, uint32(de)))
			ey = cD ^ cC
			a3 = base.I32_rotl(fI+cA+(ey^cB)+1839030562, cy) + cD
			*(*int32)(unsafe.Add(a, uint32(j))) = a3
			fJ = *(*int32)(unsafe.Add(a, uint32(dh)))
			dn = 23
			a4 = base.I32_rotl(fJ+cB+(ey^a3)+-35309556, dn) + a3
			*(*int32)(unsafe.Add(a, uint32(p))) = a4
			fK = *(*int32)(unsafe.Add(a, uint32(c2)))
			a5 = base.I32_rotl(fK+cC+(a3^cD^a4)+-1530992060, cw) + a4
			*(*int32)(unsafe.Add(a, uint32(b))) = a5
			fL = *(*int32)(unsafe.Add(a, uint32(c7)))
			a6 = base.I32_rotl(fL+cD+(a4^a3^a5)+1272893353, dm) + a5
			*(*int32)(unsafe.Add(a, uint32(i))) = a6
			fM = *(*int32)(unsafe.Add(a, uint32(da)))
			a7 = base.I32_rotl(fM+a3+(a5^a4^a6)+-155497632, cy) + a6
			*(*int32)(unsafe.Add(a, uint32(j))) = a7
			fN = *(*int32)(unsafe.Add(a, uint32(dd)))
			a8 = base.I32_rotl(fN+a4+(a6^a5^a7)+-1094730640, dn) + a7
			*(*int32)(unsafe.Add(a, uint32(p))) = a8
			fO = *(*int32)(unsafe.Add(a, uint32(dg)))
			a9 = base.I32_rotl(fO+a5+(a7^a6^a8)+681279174, cw) + a8
			*(*int32)(unsafe.Add(a, uint32(b))) = a9
			fP = *(*int32)(unsafe.Add(a, uint32(c)))
			ba = base.I32_rotl(fP+a6+(a8^a7^a9)+-358537222, dm) + a9
			*(*int32)(unsafe.Add(a, uint32(i))) = ba
			fQ = *(*int32)(unsafe.Add(a, uint32(c5)))
			bb = base.I32_rotl(fQ+a7+(a9^a8^ba)+-722521979, cy) + ba
			*(*int32)(unsafe.Add(a, uint32(j))) = bb
			fR = *(*int32)(unsafe.Add(a, uint32(c9)))
			bc = base.I32_rotl(fR+a8+(ba^a9^bb)+76029189, dn) + bb
			*(*int32)(unsafe.Add(a, uint32(p))) = bc
			fS = *(*int32)(unsafe.Add(a, uint32(dc)))
			bd = base.I32_rotl(fS+a9+(bb^ba^bc)+-640364487, cw) + bc
			*(*int32)(unsafe.Add(a, uint32(b))) = bd
			fT = *(*int32)(unsafe.Add(a, uint32(df)))
			be = base.I32_rotl(fT+ba+(bc^bb^bd)+-421815835, dm) + bd
			*(*int32)(unsafe.Add(a, uint32(i))) = be
			fU = *(*int32)(unsafe.Add(a, uint32(di)))
			bf = base.I32_rotl(fU+bb+(bd^bc^be)+530742520, cy) + be
			*(*int32)(unsafe.Add(a, uint32(j))) = bf
			fV = *(*int32)(unsafe.Add(a, uint32(c3)))
			bg = base.I32_rotl(fV+bc+(be^bd^bf)+-995338651, dn) + bf
			*(*int32)(unsafe.Add(a, uint32(p))) = bg
			fW = *(*int32)(unsafe.Add(a, uint32(c)))
			do = 6
			bh = base.I32_rotl(fW+bd+(bg|(be^f)^bf)+-198630844, do) + bg
			*(*int32)(unsafe.Add(a, uint32(b))) = bh
			fX = *(*int32)(unsafe.Add(a, uint32(da)))
			dp = 10
			bi = base.I32_rotl(fX+be+(bh|(bf^f)^bg)+1126891415, dp) + bh
			*(*int32)(unsafe.Add(a, uint32(i))) = bi
			fY = *(*int32)(unsafe.Add(a, uint32(dh)))
			dq = 15
			bj = base.I32_rotl(fY+bf+(bi|(bg^f)^bh)+-1416354905, dq) + bi
			*(*int32)(unsafe.Add(a, uint32(j))) = bj
			fZ = *(*int32)(unsafe.Add(a, uint32(c8)))
			dr = 21
			bk = base.I32_rotl(fZ+bg+(bj|(bh^f)^bi)+-57434055, dr) + bj
			*(*int32)(unsafe.Add(a, uint32(p))) = bk
			f0 = *(*int32)(unsafe.Add(a, uint32(df)))
			bl = base.I32_rotl(f0+bh+(bk|(bi^f)^bj)+1700485571, do) + bk
			*(*int32)(unsafe.Add(a, uint32(b))) = bl
			f1 = *(*int32)(unsafe.Add(a, uint32(c5)))
			bm = base.I32_rotl(f1+bi+(bl|(bj^f)^bk)+-1894986606, dp) + bl
			*(*int32)(unsafe.Add(a, uint32(i))) = bm
			f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
			bn = base.I32_rotl(f2+bj+(bm|(bk^f)^bl)+-1051523, dq) + bm
			*(*int32)(unsafe.Add(a, uint32(j))) = bn
			f3 = *(*int32)(unsafe.Add(a, uint32(c2)))
			bo = base.I32_rotl(f3+bk+(bn|(bl^f)^bm)+-2054922799, dr) + bn
			*(*int32)(unsafe.Add(a, uint32(p))) = bo
			f4 = *(*int32)(unsafe.Add(a, uint32(db)))
			bp = base.I32_rotl(f4+bl+(bo|(bm^f)^bn)+1873313359, do) + bo
			*(*int32)(unsafe.Add(a, uint32(b))) = bp
			f5 = *(*int32)(unsafe.Add(a, uint32(di)))
			bq = base.I32_rotl(f5+bm+(bp|(bn^f)^bo)+-30611744, dp) + bp
			*(*int32)(unsafe.Add(a, uint32(i))) = bq
			f6 = *(*int32)(unsafe.Add(a, uint32(c9)))
			br = base.I32_rotl(f6+bn+(bq|(bo^f)^bp)+-1560198380, dq) + bq
			*(*int32)(unsafe.Add(a, uint32(j))) = br
			f7 = *(*int32)(unsafe.Add(a, uint32(dg)))
			bs = base.I32_rotl(f7+bo+(br|(bp^f)^bq)+1309151649, dr) + br
			*(*int32)(unsafe.Add(a, uint32(p))) = bs
			f8 = *(*int32)(unsafe.Add(a, uint32(c7)))
			bt = base.I32_rotl(f8+bp+(bs|(bq^f)^br)+-145523070, do) + bs
			*(*int32)(unsafe.Add(a, uint32(b))) = bt
			f9 = *(*int32)(unsafe.Add(a, uint32(de)))
			cE = base.I32_rotl(f9+bq+(bt|(br^f)^bs)+-1120210379, dp) + bt
			*(*int32)(unsafe.Add(a, uint32(i))) = cE
			ga = *(*int32)(unsafe.Add(a, uint32(c3)))
			ds = base.I32_rotl(ga+br+(cE|(bs^f)^bt)+718787259, dq) + cE
			*(*int32)(unsafe.Add(a, uint32(j))) = ds
			gb = *(*int32)(unsafe.Add(a, uint32(dc)))
			ez = cE + cv
			*(*int32)(unsafe.Add(a, uint32(i))) = ez
			eA = ds + aZ
			*(*int32)(unsafe.Add(a, uint32(j))) = eA
			eB = bt + eo
			*(*int32)(unsafe.Add(a, uint32(b))) = eB
			eC = ds + s + base.I32_rotl(gb+bs+(ds|(bt^f)^cE)+-343485551, dr)
			*(*int32)(unsafe.Add(a, uint32(p))) = eC
			eD = eu + f
			if eD != 0 {
				c = c + 64
				eu = eD
				cv = ez
				aZ = eA
				s = eC
				eo = eB
				continue
			}
			break
			break
		}
	}
	eE = 6
	ep = en << (uint(eE) % 32)
	eF = l1 + ep
	eq = l2 - ep
	eG = int32(uint32(eq) >> (uint(eE) % 32))
	if eG == 0 {
	} else {
		k = b + 12
		gc = *(*int32)(unsafe.Add(a, uint32(k)))
		l = b + 8
		gd = *(*int32)(unsafe.Add(a, uint32(l)))
		q = b + 4
		ge = *(*int32)(unsafe.Add(a, uint32(q)))
		gf = *(*int32)(unsafe.Add(a, uint32(b)))
		d = eF
		eH = eG
		cF = gc
		bu = gd
		t = ge
		er = gf
		for {
			gg = *(*int32)(unsafe.Add(a, uint32(d)))
			dt = 7
			X = base.I32_rotl(er+gg+((bu^cF)&t^cF)+-680876936, dt) + t
			*(*int32)(unsafe.Add(a, uint32(b))) = X
			cG = 4
			du = d + cG
			gh = *(*int32)(unsafe.Add(a, uint32(du)))
			cH = 12
			Y = base.I32_rotl(cF+gh+((t^bu)&X^bu)+-389564586, cH) + X
			*(*int32)(unsafe.Add(a, uint32(k))) = Y
			dv = d + 8
			gi = *(*int32)(unsafe.Add(a, uint32(dv)))
			dw = 17
			Z = base.I32_rotl(bu+gi+((X^t)&Y^t)+606105819, dw) + Y
			*(*int32)(unsafe.Add(a, uint32(l))) = Z
			dx = d + cH
			gj = *(*int32)(unsafe.Add(a, uint32(dx)))
			dy = 22
			aa = base.I32_rotl(t+gj+((Y^X)&Z^X)+-1044525330, dy) + Z
			*(*int32)(unsafe.Add(a, uint32(q))) = aa
			cI = 16
			dz = d + cI
			gk = *(*int32)(unsafe.Add(a, uint32(dz)))
			ab = base.I32_rotl(X+gk+((Z^Y)&aa^Y)+-176418897, dt) + aa
			*(*int32)(unsafe.Add(a, uint32(b))) = ab
			cJ = 20
			dA = d + cJ
			gl = *(*int32)(unsafe.Add(a, uint32(dA)))
			ac = base.I32_rotl(Y+gl+((aa^Z)&ab^Z)+1200080426, cH) + ab
			*(*int32)(unsafe.Add(a, uint32(k))) = ac
			dB = d + 24
			gm = *(*int32)(unsafe.Add(a, uint32(dB)))
			ad = base.I32_rotl(gm+Z+((ab^aa)&ac^aa)+-1473231341, dw) + ac
			*(*int32)(unsafe.Add(a, uint32(l))) = ad
			dC = d + 28
			gn = *(*int32)(unsafe.Add(a, uint32(dC)))
			ae = base.I32_rotl(gn+aa+((ac^ab)&ad^ab)+-45705983, dy) + ad
			*(*int32)(unsafe.Add(a, uint32(q))) = ae
			dD = d + 32
			gp = *(*int32)(unsafe.Add(a, uint32(dD)))
			af = base.I32_rotl(gp+ab+((ad^ac)&ae^ac)+1770035416, dt) + ae
			*(*int32)(unsafe.Add(a, uint32(b))) = af
			dE = d + 36
			gq = *(*int32)(unsafe.Add(a, uint32(dE)))
			ag = base.I32_rotl(gq+ac+((ae^ad)&af^ad)+-1958414417, cH) + af
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			dF = d + 40
			gr = *(*int32)(unsafe.Add(a, uint32(dF)))
			ah = base.I32_rotl(gr+ad+((af^ae)&ag^ae)+-42063, dw) + ag
			*(*int32)(unsafe.Add(a, uint32(l))) = ah
			dG = d + 44
			gs = *(*int32)(unsafe.Add(a, uint32(dG)))
			bv = base.I32_rotl(gs+ae+((ag^af)&ah^af)+-1990404162, dy) + ah
			*(*int32)(unsafe.Add(a, uint32(q))) = bv
			dH = d + 48
			gt = *(*int32)(unsafe.Add(a, uint32(dH)))
			bw = base.I32_rotl(gt+af+((ah^ag)&bv^ag)+1804603682, dt) + bv
			*(*int32)(unsafe.Add(a, uint32(b))) = bw
			dI = d + 52
			gu = *(*int32)(unsafe.Add(a, uint32(dI)))
			ai = base.I32_rotl(gu+ag+((bv^ah)&bw^ah)+-40341101, cH) + bw
			*(*int32)(unsafe.Add(a, uint32(k))) = ai
			dJ = d + 56
			gv = *(*int32)(unsafe.Add(a, uint32(dJ)))
			g = -1
			eI = ai ^ g
			aj = base.I32_rotl(gv+ah+(ai&bw|bv&eI)+-1502002290, dw) + ai
			*(*int32)(unsafe.Add(a, uint32(l))) = aj
			dK = d + 60
			gw = *(*int32)(unsafe.Add(a, uint32(dK)))
			eJ = aj ^ g
			bx = base.I32_rotl(gw+bv+(aj&ai|bw&eJ)+1236535329, dy) + aj
			*(*int32)(unsafe.Add(a, uint32(q))) = bx
			gx = *(*int32)(unsafe.Add(a, uint32(du)))
			dL = 5
			ak = base.I32_rotl(gx+bw+(bx&ai|aj&eI)+-165796510, dL) + bx
			*(*int32)(unsafe.Add(a, uint32(b))) = ak
			gy = *(*int32)(unsafe.Add(a, uint32(dB)))
			dM = 9
			al = base.I32_rotl(gy+ai+(ak&aj|bx&eJ)+-1069501632, dM) + ak
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			gz = *(*int32)(unsafe.Add(a, uint32(dG)))
			dN = 14
			am = base.I32_rotl(gz+aj+((al^ak)&bx^ak)+643717713, dN) + al
			*(*int32)(unsafe.Add(a, uint32(l))) = am
			gA = *(*int32)(unsafe.Add(a, uint32(d)))
			an = base.I32_rotl(gA+bx+((am^al)&ak^al)+-373897302, cJ) + am
			*(*int32)(unsafe.Add(a, uint32(q))) = an
			gB = *(*int32)(unsafe.Add(a, uint32(dA)))
			ao = base.I32_rotl(gB+ak+((an^am)&al^am)+-701558691, dL) + an
			*(*int32)(unsafe.Add(a, uint32(b))) = ao
			gC = *(*int32)(unsafe.Add(a, uint32(dF)))
			ap = base.I32_rotl(gC+al+((ao^an)&am^an)+38016083, dM) + ao
			*(*int32)(unsafe.Add(a, uint32(k))) = ap
			gD = *(*int32)(unsafe.Add(a, uint32(dK)))
			aq = base.I32_rotl(gD+am+((ap^ao)&an^ao)+-660478335, dN) + ap
			*(*int32)(unsafe.Add(a, uint32(l))) = aq
			gE = *(*int32)(unsafe.Add(a, uint32(dz)))
			ar = base.I32_rotl(gE+an+((aq^ap)&ao^ap)+-405537848, cJ) + aq
			*(*int32)(unsafe.Add(a, uint32(q))) = ar
			gF = *(*int32)(unsafe.Add(a, uint32(dE)))
			as = base.I32_rotl(gF+ao+((ar^aq)&ap^aq)+568446438, dL) + ar
			*(*int32)(unsafe.Add(a, uint32(b))) = as
			gG = *(*int32)(unsafe.Add(a, uint32(dJ)))
			at = base.I32_rotl(gG+ap+((as^ar)&aq^ar)+-1019803690, dM) + as
			*(*int32)(unsafe.Add(a, uint32(k))) = at
			gH = *(*int32)(unsafe.Add(a, uint32(dx)))
			au = base.I32_rotl(gH+aq+((at^as)&ar^as)+-187363961, dN) + at
			*(*int32)(unsafe.Add(a, uint32(l))) = au
			gI = *(*int32)(unsafe.Add(a, uint32(dD)))
			av = base.I32_rotl(gI+ar+((au^at)&as^at)+1163531501, cJ) + au
			*(*int32)(unsafe.Add(a, uint32(q))) = av
			gJ = *(*int32)(unsafe.Add(a, uint32(dI)))
			aw = base.I32_rotl(gJ+as+((av^au)&at^au)+-1444681467, dL) + av
			*(*int32)(unsafe.Add(a, uint32(b))) = aw
			gK = *(*int32)(unsafe.Add(a, uint32(dv)))
			ax = base.I32_rotl(gK+at+((aw^av)&au^av)+-51403784, dM) + aw
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			gL = *(*int32)(unsafe.Add(a, uint32(dC)))
			cK = base.I32_rotl(gL+au+((ax^aw)&av^aw)+1735328473, dN) + ax
			*(*int32)(unsafe.Add(a, uint32(l))) = cK
			gM = *(*int32)(unsafe.Add(a, uint32(dH)))
			cL = base.I32_rotl(gM+av+((cK^ax)&aw^ax)+-1926607734, cJ) + cK
			*(*int32)(unsafe.Add(a, uint32(q))) = cL
			gN = *(*int32)(unsafe.Add(a, uint32(dA)))
			eK = cL ^ cK
			cM = base.I32_rotl(gN+aw+(eK^ax)+-378558, cG) + cL
			*(*int32)(unsafe.Add(a, uint32(b))) = cM
			gO = *(*int32)(unsafe.Add(a, uint32(dD)))
			dO = 11
			cN = base.I32_rotl(gO+ax+(cM^eK)+-2022574463, dO) + cM
			*(*int32)(unsafe.Add(a, uint32(k))) = cN
			gP = *(*int32)(unsafe.Add(a, uint32(dG)))
			eL = cN ^ cM
			by = base.I32_rotl(gP+cK+(eL^cL)+1839030562, cI) + cN
			*(*int32)(unsafe.Add(a, uint32(l))) = by
			gQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
			dP = 23
			bz = base.I32_rotl(gQ+cL+(eL^by)+-35309556, dP) + by
			*(*int32)(unsafe.Add(a, uint32(q))) = bz
			gR = *(*int32)(unsafe.Add(a, uint32(du)))
			bA = base.I32_rotl(gR+cM+(by^cN^bz)+-1530992060, cG) + bz
			*(*int32)(unsafe.Add(a, uint32(b))) = bA
			gS = *(*int32)(unsafe.Add(a, uint32(dz)))
			bB = base.I32_rotl(gS+cN+(bz^by^bA)+1272893353, dO) + bA
			*(*int32)(unsafe.Add(a, uint32(k))) = bB
			gT = *(*int32)(unsafe.Add(a, uint32(dC)))
			bC = base.I32_rotl(gT+by+(bA^bz^bB)+-155497632, cI) + bB
			*(*int32)(unsafe.Add(a, uint32(l))) = bC
			gU = *(*int32)(unsafe.Add(a, uint32(dF)))
			bD = base.I32_rotl(gU+bz+(bB^bA^bC)+-1094730640, dP) + bC
			*(*int32)(unsafe.Add(a, uint32(q))) = bD
			gV = *(*int32)(unsafe.Add(a, uint32(dI)))
			bE = base.I32_rotl(gV+bA+(bC^bB^bD)+681279174, cG) + bD
			*(*int32)(unsafe.Add(a, uint32(b))) = bE
			gW = *(*int32)(unsafe.Add(a, uint32(d)))
			bF = base.I32_rotl(gW+bB+(bD^bC^bE)+-358537222, dO) + bE
			*(*int32)(unsafe.Add(a, uint32(k))) = bF
			gX = *(*int32)(unsafe.Add(a, uint32(dx)))
			bG = base.I32_rotl(gX+bC+(bE^bD^bF)+-722521979, cI) + bF
			*(*int32)(unsafe.Add(a, uint32(l))) = bG
			gY = *(*int32)(unsafe.Add(a, uint32(dB)))
			bH = base.I32_rotl(gY+bD+(bF^bE^bG)+76029189, dP) + bG
			*(*int32)(unsafe.Add(a, uint32(q))) = bH
			gZ = *(*int32)(unsafe.Add(a, uint32(dE)))
			bI = base.I32_rotl(gZ+bE+(bG^bF^bH)+-640364487, cG) + bH
			*(*int32)(unsafe.Add(a, uint32(b))) = bI
			g0 = *(*int32)(unsafe.Add(a, uint32(dH)))
			bJ = base.I32_rotl(g0+bF+(bH^bG^bI)+-421815835, dO) + bI
			*(*int32)(unsafe.Add(a, uint32(k))) = bJ
			g1 = *(*int32)(unsafe.Add(a, uint32(dK)))
			bK = base.I32_rotl(g1+bG+(bI^bH^bJ)+530742520, cI) + bJ
			*(*int32)(unsafe.Add(a, uint32(l))) = bK
			g2 = *(*int32)(unsafe.Add(a, uint32(dv)))
			bL = base.I32_rotl(g2+bH+(bJ^bI^bK)+-995338651, dP) + bK
			*(*int32)(unsafe.Add(a, uint32(q))) = bL
			g3 = *(*int32)(unsafe.Add(a, uint32(d)))
			dQ = 6
			bM = base.I32_rotl(g3+bI+(bL|(bJ^g)^bK)+-198630844, dQ) + bL
			*(*int32)(unsafe.Add(a, uint32(b))) = bM
			g4 = *(*int32)(unsafe.Add(a, uint32(dC)))
			dR = 10
			bN = base.I32_rotl(g4+bJ+(bM|(bK^g)^bL)+1126891415, dR) + bM
			*(*int32)(unsafe.Add(a, uint32(k))) = bN
			g5 = *(*int32)(unsafe.Add(a, uint32(dJ)))
			dS = 15
			bO = base.I32_rotl(g5+bK+(bN|(bL^g)^bM)+-1416354905, dS) + bN
			*(*int32)(unsafe.Add(a, uint32(l))) = bO
			g6 = *(*int32)(unsafe.Add(a, uint32(dA)))
			dT = 21
			bP = base.I32_rotl(g6+bL+(bO|(bM^g)^bN)+-57434055, dT) + bO
			*(*int32)(unsafe.Add(a, uint32(q))) = bP
			g7 = *(*int32)(unsafe.Add(a, uint32(dH)))
			bQ = base.I32_rotl(g7+bM+(bP|(bN^g)^bO)+1700485571, dQ) + bP
			*(*int32)(unsafe.Add(a, uint32(b))) = bQ
			g8 = *(*int32)(unsafe.Add(a, uint32(dx)))
			bR = base.I32_rotl(g8+bN+(bQ|(bO^g)^bP)+-1894986606, dR) + bQ
			*(*int32)(unsafe.Add(a, uint32(k))) = bR
			g9 = *(*int32)(unsafe.Add(a, uint32(dF)))
			bS = base.I32_rotl(g9+bO+(bR|(bP^g)^bQ)+-1051523, dS) + bR
			*(*int32)(unsafe.Add(a, uint32(l))) = bS
			ha = *(*int32)(unsafe.Add(a, uint32(du)))
			bT = base.I32_rotl(ha+bP+(bS|(bQ^g)^bR)+-2054922799, dT) + bS
			*(*int32)(unsafe.Add(a, uint32(q))) = bT
			hb = *(*int32)(unsafe.Add(a, uint32(dD)))
			bU = base.I32_rotl(hb+bQ+(bT|(bR^g)^bS)+1873313359, dQ) + bT
			*(*int32)(unsafe.Add(a, uint32(b))) = bU
			hc = *(*int32)(unsafe.Add(a, uint32(dK)))
			bV = base.I32_rotl(hc+bR+(bU|(bS^g)^bT)+-30611744, dR) + bU
			*(*int32)(unsafe.Add(a, uint32(k))) = bV
			hd = *(*int32)(unsafe.Add(a, uint32(dB)))
			bW = base.I32_rotl(hd+bS+(bV|(bT^g)^bU)+-1560198380, dS) + bV
			*(*int32)(unsafe.Add(a, uint32(l))) = bW
			he = *(*int32)(unsafe.Add(a, uint32(dI)))
			bX = base.I32_rotl(he+bT+(bW|(bU^g)^bV)+1309151649, dT) + bW
			*(*int32)(unsafe.Add(a, uint32(q))) = bX
			hf = *(*int32)(unsafe.Add(a, uint32(dz)))
			bY = base.I32_rotl(hf+bU+(bX|(bV^g)^bW)+-145523070, dQ) + bX
			*(*int32)(unsafe.Add(a, uint32(b))) = bY
			hg = *(*int32)(unsafe.Add(a, uint32(dG)))
			cO = base.I32_rotl(hg+bV+(bY|(bW^g)^bX)+-1120210379, dR) + bY
			*(*int32)(unsafe.Add(a, uint32(k))) = cO
			hh = *(*int32)(unsafe.Add(a, uint32(dv)))
			dU = base.I32_rotl(hh+bW+(cO|(bX^g)^bY)+718787259, dS) + cO
			*(*int32)(unsafe.Add(a, uint32(l))) = dU
			hi = *(*int32)(unsafe.Add(a, uint32(dE)))
			eM = cO + cF
			*(*int32)(unsafe.Add(a, uint32(k))) = eM
			eN = dU + bu
			*(*int32)(unsafe.Add(a, uint32(l))) = eN
			eO = bY + er
			*(*int32)(unsafe.Add(a, uint32(b))) = eO
			eP = dU + t + base.I32_rotl(hi+bX+(dU|(bY^g)^cO)+-343485551, dT)
			*(*int32)(unsafe.Add(a, uint32(q))) = eP
			eQ = eH + g
			if eQ != 0 {
				d = d + 64
				eH = eQ
				cF = eM
				bu = eN
				t = eP
				er = eO
				continue
			}
			break
			break
		}
	}
	base.MemoryFill(m, b+16, int32(0), int32(128))
	if cu == c0 {
	} else {
		base.MemoryCopy(m, b+16, eF+eq&-64, cu)
	}
	eR = b + 16 + cu
	hj = 128
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(hj)
	eS = eR + 1
	cP = (55 - l2) & 63
	if cP == 0 {
	} else {
		if cP == 0 {
		} else {
			base.MemoryFill(m, eS, int32(0), cP)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(eS+cP))) = (base.I64_extend_i32_u(eq) + base.I64_extend_i32_u(ep)) << 3
	eT = int32(uint32(cu+cP+9) >> 6)
	if eT == 0 {
	} else {
		n = b + 12
		hk = *(*int32)(unsafe.Add(a, uint32(n)))
		o = b + 8
		hl = *(*int32)(unsafe.Add(a, uint32(o)))
		r = b + 4
		hm = *(*int32)(unsafe.Add(a, uint32(r)))
		hn = *(*int32)(unsafe.Add(a, uint32(b)))
		e = b + 16
		eU = eT
		cQ = hk
		bZ = hl
		u = hm
		es = hn
		for {
			ho = *(*int32)(unsafe.Add(a, uint32(e)))
			dV = 7
			ay = base.I32_rotl(es+ho+((bZ^cQ)&u^cQ)+-680876936, dV) + u
			*(*int32)(unsafe.Add(a, uint32(b))) = ay
			cR = 4
			dW = e + cR
			hp = *(*int32)(unsafe.Add(a, uint32(dW)))
			cS = 12
			az = base.I32_rotl(cQ+hp+((u^bZ)&ay^bZ)+-389564586, cS) + ay
			*(*int32)(unsafe.Add(a, uint32(n))) = az
			dX = e + 8
			hq = *(*int32)(unsafe.Add(a, uint32(dX)))
			dY = 17
			aA = base.I32_rotl(bZ+hq+((ay^u)&az^u)+606105819, dY) + az
			*(*int32)(unsafe.Add(a, uint32(o))) = aA
			dZ = e + cS
			hr = *(*int32)(unsafe.Add(a, uint32(dZ)))
			d0 = 22
			aB = base.I32_rotl(u+hr+((az^ay)&aA^ay)+-1044525330, d0) + aA
			*(*int32)(unsafe.Add(a, uint32(r))) = aB
			cT = 16
			d1 = e + cT
			hs = *(*int32)(unsafe.Add(a, uint32(d1)))
			aC = base.I32_rotl(ay+hs+((aA^az)&aB^az)+-176418897, dV) + aB
			*(*int32)(unsafe.Add(a, uint32(b))) = aC
			cU = 20
			d2 = e + cU
			ht = *(*int32)(unsafe.Add(a, uint32(d2)))
			aD = base.I32_rotl(az+ht+((aB^aA)&aC^aA)+1200080426, cS) + aC
			*(*int32)(unsafe.Add(a, uint32(n))) = aD
			d3 = e + 24
			hu = *(*int32)(unsafe.Add(a, uint32(d3)))
			aE = base.I32_rotl(hu+aA+((aC^aB)&aD^aB)+-1473231341, dY) + aD
			*(*int32)(unsafe.Add(a, uint32(o))) = aE
			d4 = e + 28
			hv = *(*int32)(unsafe.Add(a, uint32(d4)))
			aF = base.I32_rotl(hv+aB+((aD^aC)&aE^aC)+-45705983, d0) + aE
			*(*int32)(unsafe.Add(a, uint32(r))) = aF
			d5 = e + 32
			hw = *(*int32)(unsafe.Add(a, uint32(d5)))
			aG = base.I32_rotl(hw+aC+((aE^aD)&aF^aD)+1770035416, dV) + aF
			*(*int32)(unsafe.Add(a, uint32(b))) = aG
			d6 = e + 36
			hx = *(*int32)(unsafe.Add(a, uint32(d6)))
			aH = base.I32_rotl(hx+aD+((aF^aE)&aG^aE)+-1958414417, cS) + aG
			*(*int32)(unsafe.Add(a, uint32(n))) = aH
			d7 = e + 40
			hy = *(*int32)(unsafe.Add(a, uint32(d7)))
			aI = base.I32_rotl(hy+aE+((aG^aF)&aH^aF)+-42063, dY) + aH
			*(*int32)(unsafe.Add(a, uint32(o))) = aI
			d8 = e + 44
			hz = *(*int32)(unsafe.Add(a, uint32(d8)))
			b0 = base.I32_rotl(hz+aF+((aH^aG)&aI^aG)+-1990404162, d0) + aI
			*(*int32)(unsafe.Add(a, uint32(r))) = b0
			d9 = e + 48
			hA = *(*int32)(unsafe.Add(a, uint32(d9)))
			b1 = base.I32_rotl(hA+aG+((aI^aH)&b0^aH)+1804603682, dV) + b0
			*(*int32)(unsafe.Add(a, uint32(b))) = b1
			ea = e + 52
			hB = *(*int32)(unsafe.Add(a, uint32(ea)))
			aJ = base.I32_rotl(hB+aH+((b0^aI)&b1^aI)+-40341101, cS) + b1
			*(*int32)(unsafe.Add(a, uint32(n))) = aJ
			eb = e + 56
			hC = *(*int32)(unsafe.Add(a, uint32(eb)))
			h = -1
			eV = aJ ^ h
			aK = base.I32_rotl(hC+aI+(aJ&b1|b0&eV)+-1502002290, dY) + aJ
			*(*int32)(unsafe.Add(a, uint32(o))) = aK
			ec = e + 60
			hD = *(*int32)(unsafe.Add(a, uint32(ec)))
			eW = aK ^ h
			b2 = base.I32_rotl(hD+b0+(aK&aJ|b1&eW)+1236535329, d0) + aK
			*(*int32)(unsafe.Add(a, uint32(r))) = b2
			hE = *(*int32)(unsafe.Add(a, uint32(dW)))
			ed = 5
			aL = base.I32_rotl(hE+b1+(b2&aJ|aK&eV)+-165796510, ed) + b2
			*(*int32)(unsafe.Add(a, uint32(b))) = aL
			hF = *(*int32)(unsafe.Add(a, uint32(d3)))
			ee = 9
			aM = base.I32_rotl(hF+aJ+(aL&aK|b2&eW)+-1069501632, ee) + aL
			*(*int32)(unsafe.Add(a, uint32(n))) = aM
			hG = *(*int32)(unsafe.Add(a, uint32(d8)))
			ef = 14
			aN = base.I32_rotl(hG+aK+((aM^aL)&b2^aL)+643717713, ef) + aM
			*(*int32)(unsafe.Add(a, uint32(o))) = aN
			hH = *(*int32)(unsafe.Add(a, uint32(e)))
			aO = base.I32_rotl(hH+b2+((aN^aM)&aL^aM)+-373897302, cU) + aN
			*(*int32)(unsafe.Add(a, uint32(r))) = aO
			hI = *(*int32)(unsafe.Add(a, uint32(d2)))
			aP = base.I32_rotl(hI+aL+((aO^aN)&aM^aN)+-701558691, ed) + aO
			*(*int32)(unsafe.Add(a, uint32(b))) = aP
			hJ = *(*int32)(unsafe.Add(a, uint32(d7)))
			aQ = base.I32_rotl(hJ+aM+((aP^aO)&aN^aO)+38016083, ee) + aP
			*(*int32)(unsafe.Add(a, uint32(n))) = aQ
			hK = *(*int32)(unsafe.Add(a, uint32(ec)))
			aR = base.I32_rotl(hK+aN+((aQ^aP)&aO^aP)+-660478335, ef) + aQ
			*(*int32)(unsafe.Add(a, uint32(o))) = aR
			hL = *(*int32)(unsafe.Add(a, uint32(d1)))
			aS = base.I32_rotl(hL+aO+((aR^aQ)&aP^aQ)+-405537848, cU) + aR
			*(*int32)(unsafe.Add(a, uint32(r))) = aS
			hM = *(*int32)(unsafe.Add(a, uint32(d6)))
			aT = base.I32_rotl(hM+aP+((aS^aR)&aQ^aR)+568446438, ed) + aS
			*(*int32)(unsafe.Add(a, uint32(b))) = aT
			hN = *(*int32)(unsafe.Add(a, uint32(eb)))
			aU = base.I32_rotl(hN+aQ+((aT^aS)&aR^aS)+-1019803690, ee) + aT
			*(*int32)(unsafe.Add(a, uint32(n))) = aU
			hO = *(*int32)(unsafe.Add(a, uint32(dZ)))
			aV = base.I32_rotl(hO+aR+((aU^aT)&aS^aT)+-187363961, ef) + aU
			*(*int32)(unsafe.Add(a, uint32(o))) = aV
			hP = *(*int32)(unsafe.Add(a, uint32(d5)))
			aW = base.I32_rotl(hP+aS+((aV^aU)&aT^aU)+1163531501, cU) + aV
			*(*int32)(unsafe.Add(a, uint32(r))) = aW
			hQ = *(*int32)(unsafe.Add(a, uint32(ea)))
			aX = base.I32_rotl(hQ+aT+((aW^aV)&aU^aV)+-1444681467, ed) + aW
			*(*int32)(unsafe.Add(a, uint32(b))) = aX
			hR = *(*int32)(unsafe.Add(a, uint32(dX)))
			aY = base.I32_rotl(hR+aU+((aX^aW)&aV^aW)+-51403784, ee) + aX
			*(*int32)(unsafe.Add(a, uint32(n))) = aY
			hS = *(*int32)(unsafe.Add(a, uint32(d4)))
			cV = base.I32_rotl(hS+aV+((aY^aX)&aW^aX)+1735328473, ef) + aY
			*(*int32)(unsafe.Add(a, uint32(o))) = cV
			hT = *(*int32)(unsafe.Add(a, uint32(d9)))
			cW = base.I32_rotl(hT+aW+((cV^aY)&aX^aY)+-1926607734, cU) + cV
			*(*int32)(unsafe.Add(a, uint32(r))) = cW
			hU = *(*int32)(unsafe.Add(a, uint32(d2)))
			eX = cW ^ cV
			cX = base.I32_rotl(hU+aX+(eX^aY)+-378558, cR) + cW
			*(*int32)(unsafe.Add(a, uint32(b))) = cX
			hV = *(*int32)(unsafe.Add(a, uint32(d5)))
			eg = 11
			cY = base.I32_rotl(hV+aY+(cX^eX)+-2022574463, eg) + cX
			*(*int32)(unsafe.Add(a, uint32(n))) = cY
			hW = *(*int32)(unsafe.Add(a, uint32(d8)))
			eY = cY ^ cX
			b3 = base.I32_rotl(hW+cV+(eY^cW)+1839030562, cT) + cY
			*(*int32)(unsafe.Add(a, uint32(o))) = b3
			hX = *(*int32)(unsafe.Add(a, uint32(eb)))
			eh = 23
			b4 = base.I32_rotl(hX+cW+(eY^b3)+-35309556, eh) + b3
			*(*int32)(unsafe.Add(a, uint32(r))) = b4
			hY = *(*int32)(unsafe.Add(a, uint32(dW)))
			b5 = base.I32_rotl(hY+cX+(b3^cY^b4)+-1530992060, cR) + b4
			*(*int32)(unsafe.Add(a, uint32(b))) = b5
			hZ = *(*int32)(unsafe.Add(a, uint32(d1)))
			b6 = base.I32_rotl(hZ+cY+(b4^b3^b5)+1272893353, eg) + b5
			*(*int32)(unsafe.Add(a, uint32(n))) = b6
			h0 = *(*int32)(unsafe.Add(a, uint32(d4)))
			b7 = base.I32_rotl(h0+b3+(b5^b4^b6)+-155497632, cT) + b6
			*(*int32)(unsafe.Add(a, uint32(o))) = b7
			h1 = *(*int32)(unsafe.Add(a, uint32(d7)))
			b8 = base.I32_rotl(h1+b4+(b6^b5^b7)+-1094730640, eh) + b7
			*(*int32)(unsafe.Add(a, uint32(r))) = b8
			h2 = *(*int32)(unsafe.Add(a, uint32(ea)))
			b9 = base.I32_rotl(h2+b5+(b7^b6^b8)+681279174, cR) + b8
			*(*int32)(unsafe.Add(a, uint32(b))) = b9
			h3 = *(*int32)(unsafe.Add(a, uint32(e)))
			ca = base.I32_rotl(h3+b6+(b8^b7^b9)+-358537222, eg) + b9
			*(*int32)(unsafe.Add(a, uint32(n))) = ca
			h4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
			cb = base.I32_rotl(h4+b7+(b9^b8^ca)+-722521979, cT) + ca
			*(*int32)(unsafe.Add(a, uint32(o))) = cb
			h5 = *(*int32)(unsafe.Add(a, uint32(d3)))
			cc = base.I32_rotl(h5+b8+(ca^b9^cb)+76029189, eh) + cb
			*(*int32)(unsafe.Add(a, uint32(r))) = cc
			h6 = *(*int32)(unsafe.Add(a, uint32(d6)))
			cd = base.I32_rotl(h6+b9+(cb^ca^cc)+-640364487, cR) + cc
			*(*int32)(unsafe.Add(a, uint32(b))) = cd
			h7 = *(*int32)(unsafe.Add(a, uint32(d9)))
			ce = base.I32_rotl(h7+ca+(cc^cb^cd)+-421815835, eg) + cd
			*(*int32)(unsafe.Add(a, uint32(n))) = ce
			h8 = *(*int32)(unsafe.Add(a, uint32(ec)))
			cf = base.I32_rotl(h8+cb+(cd^cc^ce)+530742520, cT) + ce
			*(*int32)(unsafe.Add(a, uint32(o))) = cf
			h9 = *(*int32)(unsafe.Add(a, uint32(dX)))
			cg = base.I32_rotl(h9+cc+(ce^cd^cf)+-995338651, eh) + cf
			*(*int32)(unsafe.Add(a, uint32(r))) = cg
			ia = *(*int32)(unsafe.Add(a, uint32(e)))
			ei = 6
			ch = base.I32_rotl(ia+cd+(cg|(ce^h)^cf)+-198630844, ei) + cg
			*(*int32)(unsafe.Add(a, uint32(b))) = ch
			ib = *(*int32)(unsafe.Add(a, uint32(d4)))
			ej = 10
			ci = base.I32_rotl(ib+ce+(ch|(cf^h)^cg)+1126891415, ej) + ch
			*(*int32)(unsafe.Add(a, uint32(n))) = ci
			ic = *(*int32)(unsafe.Add(a, uint32(eb)))
			ek = 15
			cj = base.I32_rotl(ic+cf+(ci|(cg^h)^ch)+-1416354905, ek) + ci
			*(*int32)(unsafe.Add(a, uint32(o))) = cj
			id = *(*int32)(unsafe.Add(a, uint32(d2)))
			el = 21
			ck = base.I32_rotl(id+cg+(cj|(ch^h)^ci)+-57434055, el) + cj
			*(*int32)(unsafe.Add(a, uint32(r))) = ck
			ie = *(*int32)(unsafe.Add(a, uint32(d9)))
			cl = base.I32_rotl(ie+ch+(ck|(ci^h)^cj)+1700485571, ei) + ck
			*(*int32)(unsafe.Add(a, uint32(b))) = cl
			ig = *(*int32)(unsafe.Add(a, uint32(dZ)))
			cm = base.I32_rotl(ig+ci+(cl|(cj^h)^ck)+-1894986606, ej) + cl
			*(*int32)(unsafe.Add(a, uint32(n))) = cm
			ih = *(*int32)(unsafe.Add(a, uint32(d7)))
			cn = base.I32_rotl(ih+cj+(cm|(ck^h)^cl)+-1051523, ek) + cm
			*(*int32)(unsafe.Add(a, uint32(o))) = cn
			ii = *(*int32)(unsafe.Add(a, uint32(dW)))
			co = base.I32_rotl(ii+ck+(cn|(cl^h)^cm)+-2054922799, el) + cn
			*(*int32)(unsafe.Add(a, uint32(r))) = co
			ij = *(*int32)(unsafe.Add(a, uint32(d5)))
			cp = base.I32_rotl(ij+cl+(co|(cm^h)^cn)+1873313359, ei) + co
			*(*int32)(unsafe.Add(a, uint32(b))) = cp
			ik = *(*int32)(unsafe.Add(a, uint32(ec)))
			cq = base.I32_rotl(ik+cm+(cp|(cn^h)^co)+-30611744, ej) + cp
			*(*int32)(unsafe.Add(a, uint32(n))) = cq
			il = *(*int32)(unsafe.Add(a, uint32(d3)))
			cr = base.I32_rotl(il+cn+(cq|(co^h)^cp)+-1560198380, ek) + cq
			*(*int32)(unsafe.Add(a, uint32(o))) = cr
			im = *(*int32)(unsafe.Add(a, uint32(ea)))
			cs = base.I32_rotl(im+co+(cr|(cp^h)^cq)+1309151649, el) + cr
			*(*int32)(unsafe.Add(a, uint32(r))) = cs
			in = *(*int32)(unsafe.Add(a, uint32(d1)))
			ct = base.I32_rotl(in+cp+(cs|(cq^h)^cr)+-145523070, ei) + cs
			*(*int32)(unsafe.Add(a, uint32(b))) = ct
			io = *(*int32)(unsafe.Add(a, uint32(d8)))
			cZ = base.I32_rotl(io+cq+(ct|(cr^h)^cs)+-1120210379, ej) + ct
			*(*int32)(unsafe.Add(a, uint32(n))) = cZ
			ip = *(*int32)(unsafe.Add(a, uint32(dX)))
			em = base.I32_rotl(ip+cr+(cZ|(cs^h)^ct)+718787259, ek) + cZ
			*(*int32)(unsafe.Add(a, uint32(o))) = em
			iq = *(*int32)(unsafe.Add(a, uint32(d6)))
			eZ = cZ + cQ
			*(*int32)(unsafe.Add(a, uint32(n))) = eZ
			e0 = em + bZ
			*(*int32)(unsafe.Add(a, uint32(o))) = e0
			e1 = ct + es
			*(*int32)(unsafe.Add(a, uint32(b))) = e1
			e2 = em + u + base.I32_rotl(iq+cs+(em|(ct^h)^cZ)+-343485551, el)
			*(*int32)(unsafe.Add(a, uint32(r))) = e2
			e3 = eU + h
			if e3 != 0 {
				e = e + 64
				eU = e3
				cQ = eZ
				bZ = e0
				u = e2
				es = e1
				continue
			}
			break
			break
		}
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = iu
	m.G0 = b + 144
	return
}
func Fn8119(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var di, b, dj, cM, cN, cO, at, p, cP, cQ, cR, cS, g, dk, h, dl int32
	var k, dm, dn, c, cT, bu, au, n, cK, do, bP, q, bv, bQ, dp, bw int32
	var r, bR, dq, bS, s, bT, dr, bU, t, bx, bV, ds, u, by, bW, dt int32
	var v, bX, du, w, bY, dv, x, bZ, dw, y, b0, dx, z, b1, dy, A int32
	var b2, dz, av, b3, dA, aw, b4, dB, B, b5, dC, e, cU, C, b6, dD int32
	var cV, ax, dE, b7, D, dF, b8, E, dG, b9, F, dH, G, dI, H, dJ int32
	var I, dK, J, dL, K, dM, L, dN, N, dO, O, dP, P, dQ, Q, dR int32
	var R, dS, bz, dT, bA, dU, cW, bB, dV, ca, bC, dW, cX, ay, dX, cb int32
	var az, dY, aA, dZ, aB, d0, aC, d1, aD, d2, aE, d3, aF, d4, aG, d5 int32
	var aH, d6, aI, d7, aJ, d8, aK, d9, aL, ea, cc, aM, eb, cd, aN, ec int32
	var ce, aO, ed, cf, aP, ee, aQ, ef, aR, eg, aS, eh, aT, ei, aU, ej int32
	var aV, ek, aW, el, aX, em, aY, en, bD, eo, cg, ep, cY, cZ, c0, c1 int32
	var c2, c3, c4, eq, c5, bE, c6, i, er, j, es, l, et, eu, d, c7 int32
	var bF, aZ, o, cL, ev, ch, S, bG, ci, ew, bH, T, cj, ex, ck, U int32
	var cl, ey, cm, V, bI, cn, ez, W, bJ, co, eA, X, cp, eB, Y, cq int32
	var eC, Z, cr, eD, aa, cs, eE, ab, ct, eF, ac, cu, eG, a0, cv, eH int32
	var a1, cw, eI, ad, cx, eJ, f, c8, ae, cy, eK, c9, a2, eL, cz, af int32
	var eM, cA, ag, eN, cB, ah, eO, ai, eP, aj, eQ, ak, eR, al, eS, am int32
	var eT, an, eU, ao, eV, ap, eW, aq, eX, ar, eY, as, eZ, bK, e0, bL int32
	var e1, da, bM, e2, cC, bN, e3, db, a3, e4, cD, a4, e5, a5, e6, a6 int32
	var e7, a7, e8, a8, e9, a9, fa, ba, fb, bb, fc, bc, fd, bd, fe, be int32
	var ff, bf, fg, bg, fh, cE, bh, fi, cF, bi, fj, cG, bj, fk, cH, bk int32
	var fl, bl, fm, bm, fn, bn, fo, bo, fp, bp, fq, bq, fr, br, fs, bs int32
	var ft, bt, fu, bO, fv, cI, fw, dc, dd, de, df, dg int32
	var cJ, fx, fy, dh, fz, fA int64
	di = m.G0
	b = di - 144
	m.G0 = b
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cJ = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(l0)))
	fx = *(*int64)(unsafe.Add(a, uint32(cM)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fx
	fy = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(b))) = fy
	dh = cJ & 63
	cN = base.I32_wrap_i64(dh)
	if dh == 0 {
		cO = 64
	} else {
		cO = cN
	}
	if cJ != 0 {
		at = cO
	} else {
		at = cN
	}
	p = at & 63
	if p != 0 {
		cP = p
	} else {
		cP = 64
	}
	if at != 0 {
		cQ = cP
	} else {
		cQ = p
	}
	cR = dj + at - cQ
	cS = int32(uint32(at) >> 6)
	if cS == 0 {
	} else {
		g = b + 12
		dk = *(*int32)(unsafe.Add(a, uint32(g)))
		h = b + 8
		dl = *(*int32)(unsafe.Add(a, uint32(h)))
		k = b + 4
		dm = *(*int32)(unsafe.Add(a, uint32(k)))
		dn = *(*int32)(unsafe.Add(a, uint32(b)))
		c = cR
		cT = cS
		bu = dk
		au = dl
		n = dm
		cK = dn
		for {
			do = *(*int32)(unsafe.Add(a, uint32(c)))
			bP = 7
			q = base.I32_rotl(cK+do+((au^bu)&n^bu)+-680876936, bP) + n
			*(*int32)(unsafe.Add(a, uint32(b))) = q
			bv = 4
			bQ = c + bv
			dp = *(*int32)(unsafe.Add(a, uint32(bQ)))
			bw = 12
			r = base.I32_rotl(bu+dp+((n^au)&q^au)+-389564586, bw) + q
			*(*int32)(unsafe.Add(a, uint32(g))) = r
			bR = c + 8
			dq = *(*int32)(unsafe.Add(a, uint32(bR)))
			bS = 17
			s = base.I32_rotl(au+dq+((q^n)&r^n)+606105819, bS) + r
			*(*int32)(unsafe.Add(a, uint32(h))) = s
			bT = c + bw
			dr = *(*int32)(unsafe.Add(a, uint32(bT)))
			bU = 22
			t = base.I32_rotl(n+dr+((r^q)&s^q)+-1044525330, bU) + s
			*(*int32)(unsafe.Add(a, uint32(k))) = t
			bx = 16
			bV = c + bx
			ds = *(*int32)(unsafe.Add(a, uint32(bV)))
			u = base.I32_rotl(q+ds+((s^r)&t^r)+-176418897, bP) + t
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			by = 20
			bW = c + by
			dt = *(*int32)(unsafe.Add(a, uint32(bW)))
			v = base.I32_rotl(r+dt+((t^s)&u^s)+1200080426, bw) + u
			*(*int32)(unsafe.Add(a, uint32(g))) = v
			bX = c + 24
			du = *(*int32)(unsafe.Add(a, uint32(bX)))
			w = base.I32_rotl(du+s+((u^t)&v^t)+-1473231341, bS) + v
			*(*int32)(unsafe.Add(a, uint32(h))) = w
			bY = c + 28
			dv = *(*int32)(unsafe.Add(a, uint32(bY)))
			x = base.I32_rotl(dv+t+((v^u)&w^u)+-45705983, bU) + w
			*(*int32)(unsafe.Add(a, uint32(k))) = x
			bZ = c + 32
			dw = *(*int32)(unsafe.Add(a, uint32(bZ)))
			y = base.I32_rotl(dw+u+((w^v)&x^v)+1770035416, bP) + x
			*(*int32)(unsafe.Add(a, uint32(b))) = y
			b0 = c + 36
			dx = *(*int32)(unsafe.Add(a, uint32(b0)))
			z = base.I32_rotl(dx+v+((x^w)&y^w)+-1958414417, bw) + y
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			b1 = c + 40
			dy = *(*int32)(unsafe.Add(a, uint32(b1)))
			A = base.I32_rotl(dy+w+((y^x)&z^x)+-42063, bS) + z
			*(*int32)(unsafe.Add(a, uint32(h))) = A
			b2 = c + 44
			dz = *(*int32)(unsafe.Add(a, uint32(b2)))
			av = base.I32_rotl(dz+x+((z^y)&A^y)+-1990404162, bU) + A
			*(*int32)(unsafe.Add(a, uint32(k))) = av
			b3 = c + 48
			dA = *(*int32)(unsafe.Add(a, uint32(b3)))
			aw = base.I32_rotl(dA+y+((A^z)&av^z)+1804603682, bP) + av
			*(*int32)(unsafe.Add(a, uint32(b))) = aw
			b4 = c + 52
			dB = *(*int32)(unsafe.Add(a, uint32(b4)))
			B = base.I32_rotl(dB+z+((av^A)&aw^A)+-40341101, bw) + aw
			*(*int32)(unsafe.Add(a, uint32(g))) = B
			b5 = c + 56
			dC = *(*int32)(unsafe.Add(a, uint32(b5)))
			e = -1
			cU = B ^ e
			C = base.I32_rotl(dC+A+(B&aw|av&cU)+-1502002290, bS) + B
			*(*int32)(unsafe.Add(a, uint32(h))) = C
			b6 = c + 60
			dD = *(*int32)(unsafe.Add(a, uint32(b6)))
			cV = C ^ e
			ax = base.I32_rotl(dD+av+(C&B|aw&cV)+1236535329, bU) + C
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			dE = *(*int32)(unsafe.Add(a, uint32(bQ)))
			b7 = 5
			D = base.I32_rotl(dE+aw+(ax&B|C&cU)+-165796510, b7) + ax
			*(*int32)(unsafe.Add(a, uint32(b))) = D
			dF = *(*int32)(unsafe.Add(a, uint32(bX)))
			b8 = 9
			E = base.I32_rotl(dF+B+(D&C|ax&cV)+-1069501632, b8) + D
			*(*int32)(unsafe.Add(a, uint32(g))) = E
			dG = *(*int32)(unsafe.Add(a, uint32(b2)))
			b9 = 14
			F = base.I32_rotl(dG+C+((E^D)&ax^D)+643717713, b9) + E
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			dH = *(*int32)(unsafe.Add(a, uint32(c)))
			G = base.I32_rotl(dH+ax+((F^E)&D^E)+-373897302, by) + F
			*(*int32)(unsafe.Add(a, uint32(k))) = G
			dI = *(*int32)(unsafe.Add(a, uint32(bW)))
			H = base.I32_rotl(dI+D+((G^F)&E^F)+-701558691, b7) + G
			*(*int32)(unsafe.Add(a, uint32(b))) = H
			dJ = *(*int32)(unsafe.Add(a, uint32(b1)))
			I = base.I32_rotl(dJ+E+((H^G)&F^G)+38016083, b8) + H
			*(*int32)(unsafe.Add(a, uint32(g))) = I
			dK = *(*int32)(unsafe.Add(a, uint32(b6)))
			J = base.I32_rotl(dK+F+((I^H)&G^H)+-660478335, b9) + I
			*(*int32)(unsafe.Add(a, uint32(h))) = J
			dL = *(*int32)(unsafe.Add(a, uint32(bV)))
			K = base.I32_rotl(dL+G+((J^I)&H^I)+-405537848, by) + J
			*(*int32)(unsafe.Add(a, uint32(k))) = K
			dM = *(*int32)(unsafe.Add(a, uint32(b0)))
			L = base.I32_rotl(dM+H+((K^J)&I^J)+568446438, b7) + K
			*(*int32)(unsafe.Add(a, uint32(b))) = L
			dN = *(*int32)(unsafe.Add(a, uint32(b5)))
			N = base.I32_rotl(dN+I+((L^K)&J^K)+-1019803690, b8) + L
			*(*int32)(unsafe.Add(a, uint32(g))) = N
			dO = *(*int32)(unsafe.Add(a, uint32(bT)))
			O = base.I32_rotl(dO+J+((N^L)&K^L)+-187363961, b9) + N
			*(*int32)(unsafe.Add(a, uint32(h))) = O
			dP = *(*int32)(unsafe.Add(a, uint32(bZ)))
			P = base.I32_rotl(dP+K+((O^N)&L^N)+1163531501, by) + O
			*(*int32)(unsafe.Add(a, uint32(k))) = P
			dQ = *(*int32)(unsafe.Add(a, uint32(b4)))
			Q = base.I32_rotl(dQ+L+((P^O)&N^O)+-1444681467, b7) + P
			*(*int32)(unsafe.Add(a, uint32(b))) = Q
			dR = *(*int32)(unsafe.Add(a, uint32(bR)))
			R = base.I32_rotl(dR+N+((Q^P)&O^P)+-51403784, b8) + Q
			*(*int32)(unsafe.Add(a, uint32(g))) = R
			dS = *(*int32)(unsafe.Add(a, uint32(bY)))
			bz = base.I32_rotl(dS+O+((R^Q)&P^Q)+1735328473, b9) + R
			*(*int32)(unsafe.Add(a, uint32(h))) = bz
			dT = *(*int32)(unsafe.Add(a, uint32(b3)))
			bA = base.I32_rotl(dT+P+((bz^R)&Q^R)+-1926607734, by) + bz
			*(*int32)(unsafe.Add(a, uint32(k))) = bA
			dU = *(*int32)(unsafe.Add(a, uint32(bW)))
			cW = bA ^ bz
			bB = base.I32_rotl(dU+Q+(cW^R)+-378558, bv) + bA
			*(*int32)(unsafe.Add(a, uint32(b))) = bB
			dV = *(*int32)(unsafe.Add(a, uint32(bZ)))
			ca = 11
			bC = base.I32_rotl(dV+R+(bB^cW)+-2022574463, ca) + bB
			*(*int32)(unsafe.Add(a, uint32(g))) = bC
			dW = *(*int32)(unsafe.Add(a, uint32(b2)))
			cX = bC ^ bB
			ay = base.I32_rotl(dW+bz+(cX^bA)+1839030562, bx) + bC
			*(*int32)(unsafe.Add(a, uint32(h))) = ay
			dX = *(*int32)(unsafe.Add(a, uint32(b5)))
			cb = 23
			az = base.I32_rotl(dX+bA+(cX^ay)+-35309556, cb) + ay
			*(*int32)(unsafe.Add(a, uint32(k))) = az
			dY = *(*int32)(unsafe.Add(a, uint32(bQ)))
			aA = base.I32_rotl(dY+bB+(ay^bC^az)+-1530992060, bv) + az
			*(*int32)(unsafe.Add(a, uint32(b))) = aA
			dZ = *(*int32)(unsafe.Add(a, uint32(bV)))
			aB = base.I32_rotl(dZ+bC+(az^ay^aA)+1272893353, ca) + aA
			*(*int32)(unsafe.Add(a, uint32(g))) = aB
			d0 = *(*int32)(unsafe.Add(a, uint32(bY)))
			aC = base.I32_rotl(d0+ay+(aA^az^aB)+-155497632, bx) + aB
			*(*int32)(unsafe.Add(a, uint32(h))) = aC
			d1 = *(*int32)(unsafe.Add(a, uint32(b1)))
			aD = base.I32_rotl(d1+az+(aB^aA^aC)+-1094730640, cb) + aC
			*(*int32)(unsafe.Add(a, uint32(k))) = aD
			d2 = *(*int32)(unsafe.Add(a, uint32(b4)))
			aE = base.I32_rotl(d2+aA+(aC^aB^aD)+681279174, bv) + aD
			*(*int32)(unsafe.Add(a, uint32(b))) = aE
			d3 = *(*int32)(unsafe.Add(a, uint32(c)))
			aF = base.I32_rotl(d3+aB+(aD^aC^aE)+-358537222, ca) + aE
			*(*int32)(unsafe.Add(a, uint32(g))) = aF
			d4 = *(*int32)(unsafe.Add(a, uint32(bT)))
			aG = base.I32_rotl(d4+aC+(aE^aD^aF)+-722521979, bx) + aF
			*(*int32)(unsafe.Add(a, uint32(h))) = aG
			d5 = *(*int32)(unsafe.Add(a, uint32(bX)))
			aH = base.I32_rotl(d5+aD+(aF^aE^aG)+76029189, cb) + aG
			*(*int32)(unsafe.Add(a, uint32(k))) = aH
			d6 = *(*int32)(unsafe.Add(a, uint32(b0)))
			aI = base.I32_rotl(d6+aE+(aG^aF^aH)+-640364487, bv) + aH
			*(*int32)(unsafe.Add(a, uint32(b))) = aI
			d7 = *(*int32)(unsafe.Add(a, uint32(b3)))
			aJ = base.I32_rotl(d7+aF+(aH^aG^aI)+-421815835, ca) + aI
			*(*int32)(unsafe.Add(a, uint32(g))) = aJ
			d8 = *(*int32)(unsafe.Add(a, uint32(b6)))
			aK = base.I32_rotl(d8+aG+(aI^aH^aJ)+530742520, bx) + aJ
			*(*int32)(unsafe.Add(a, uint32(h))) = aK
			d9 = *(*int32)(unsafe.Add(a, uint32(bR)))
			aL = base.I32_rotl(d9+aH+(aJ^aI^aK)+-995338651, cb) + aK
			*(*int32)(unsafe.Add(a, uint32(k))) = aL
			ea = *(*int32)(unsafe.Add(a, uint32(c)))
			cc = 6
			aM = base.I32_rotl(ea+aI+(aL|(aJ^e)^aK)+-198630844, cc) + aL
			*(*int32)(unsafe.Add(a, uint32(b))) = aM
			eb = *(*int32)(unsafe.Add(a, uint32(bY)))
			cd = 10
			aN = base.I32_rotl(eb+aJ+(aM|(aK^e)^aL)+1126891415, cd) + aM
			*(*int32)(unsafe.Add(a, uint32(g))) = aN
			ec = *(*int32)(unsafe.Add(a, uint32(b5)))
			ce = 15
			aO = base.I32_rotl(ec+aK+(aN|(aL^e)^aM)+-1416354905, ce) + aN
			*(*int32)(unsafe.Add(a, uint32(h))) = aO
			ed = *(*int32)(unsafe.Add(a, uint32(bW)))
			cf = 21
			aP = base.I32_rotl(ed+aL+(aO|(aM^e)^aN)+-57434055, cf) + aO
			*(*int32)(unsafe.Add(a, uint32(k))) = aP
			ee = *(*int32)(unsafe.Add(a, uint32(b3)))
			aQ = base.I32_rotl(ee+aM+(aP|(aN^e)^aO)+1700485571, cc) + aP
			*(*int32)(unsafe.Add(a, uint32(b))) = aQ
			ef = *(*int32)(unsafe.Add(a, uint32(bT)))
			aR = base.I32_rotl(ef+aN+(aQ|(aO^e)^aP)+-1894986606, cd) + aQ
			*(*int32)(unsafe.Add(a, uint32(g))) = aR
			eg = *(*int32)(unsafe.Add(a, uint32(b1)))
			aS = base.I32_rotl(eg+aO+(aR|(aP^e)^aQ)+-1051523, ce) + aR
			*(*int32)(unsafe.Add(a, uint32(h))) = aS
			eh = *(*int32)(unsafe.Add(a, uint32(bQ)))
			aT = base.I32_rotl(eh+aP+(aS|(aQ^e)^aR)+-2054922799, cf) + aS
			*(*int32)(unsafe.Add(a, uint32(k))) = aT
			ei = *(*int32)(unsafe.Add(a, uint32(bZ)))
			aU = base.I32_rotl(ei+aQ+(aT|(aR^e)^aS)+1873313359, cc) + aT
			*(*int32)(unsafe.Add(a, uint32(b))) = aU
			ej = *(*int32)(unsafe.Add(a, uint32(b6)))
			aV = base.I32_rotl(ej+aR+(aU|(aS^e)^aT)+-30611744, cd) + aU
			*(*int32)(unsafe.Add(a, uint32(g))) = aV
			ek = *(*int32)(unsafe.Add(a, uint32(bX)))
			aW = base.I32_rotl(ek+aS+(aV|(aT^e)^aU)+-1560198380, ce) + aV
			*(*int32)(unsafe.Add(a, uint32(h))) = aW
			el = *(*int32)(unsafe.Add(a, uint32(b4)))
			aX = base.I32_rotl(el+aT+(aW|(aU^e)^aV)+1309151649, cf) + aW
			*(*int32)(unsafe.Add(a, uint32(k))) = aX
			em = *(*int32)(unsafe.Add(a, uint32(bV)))
			aY = base.I32_rotl(em+aU+(aX|(aV^e)^aW)+-145523070, cc) + aX
			*(*int32)(unsafe.Add(a, uint32(b))) = aY
			en = *(*int32)(unsafe.Add(a, uint32(b2)))
			bD = base.I32_rotl(en+aV+(aY|(aW^e)^aX)+-1120210379, cd) + aY
			*(*int32)(unsafe.Add(a, uint32(g))) = bD
			eo = *(*int32)(unsafe.Add(a, uint32(bR)))
			cg = base.I32_rotl(eo+aW+(bD|(aX^e)^aY)+718787259, ce) + bD
			*(*int32)(unsafe.Add(a, uint32(h))) = cg
			ep = *(*int32)(unsafe.Add(a, uint32(b0)))
			cY = bD + bu
			*(*int32)(unsafe.Add(a, uint32(g))) = cY
			cZ = cg + au
			*(*int32)(unsafe.Add(a, uint32(h))) = cZ
			c0 = aY + cK
			*(*int32)(unsafe.Add(a, uint32(b))) = c0
			c1 = cg + n + base.I32_rotl(ep+aX+(cg|(aY^e)^bD)+-343485551, cf)
			*(*int32)(unsafe.Add(a, uint32(k))) = c1
			c2 = cT + e
			if c2 != 0 {
				c = c + 64
				cT = c2
				bu = cY
				au = cZ
				n = c1
				cK = c0
				continue
			}
			break
			break
		}
	}
	c3 = 0
	base.MemoryFill(m, b+16, c3, int32(128))
	if p == c3 {
	} else {
		base.MemoryCopy(m, b+16, cR+at&64, p)
	}
	c4 = b + 16 + p
	eq = 128
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(eq)
	c5 = c4 + 1
	bE = (55 - base.I32_wrap_i64(cJ)) & 63
	if bE == 0 {
	} else {
		if bE == 0 {
		} else {
			base.MemoryFill(m, c5, int32(0), bE)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(c5+bE))) = cJ << 3
	c6 = int32(uint32(bE+p+9) >> 6)
	if c6 == 0 {
	} else {
		i = b + 12
		er = *(*int32)(unsafe.Add(a, uint32(i)))
		j = b + 8
		es = *(*int32)(unsafe.Add(a, uint32(j)))
		l = b + 4
		et = *(*int32)(unsafe.Add(a, uint32(l)))
		eu = *(*int32)(unsafe.Add(a, uint32(b)))
		d = b + 16
		c7 = c6
		bF = er
		aZ = es
		o = et
		cL = eu
		for {
			ev = *(*int32)(unsafe.Add(a, uint32(d)))
			ch = 7
			S = base.I32_rotl(cL+ev+((aZ^bF)&o^bF)+-680876936, ch) + o
			*(*int32)(unsafe.Add(a, uint32(b))) = S
			bG = 4
			ci = d + bG
			ew = *(*int32)(unsafe.Add(a, uint32(ci)))
			bH = 12
			T = base.I32_rotl(bF+ew+((o^aZ)&S^aZ)+-389564586, bH) + S
			*(*int32)(unsafe.Add(a, uint32(i))) = T
			cj = d + 8
			ex = *(*int32)(unsafe.Add(a, uint32(cj)))
			ck = 17
			U = base.I32_rotl(aZ+ex+((S^o)&T^o)+606105819, ck) + T
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			cl = d + bH
			ey = *(*int32)(unsafe.Add(a, uint32(cl)))
			cm = 22
			V = base.I32_rotl(o+ey+((T^S)&U^S)+-1044525330, cm) + U
			*(*int32)(unsafe.Add(a, uint32(l))) = V
			bI = 16
			cn = d + bI
			ez = *(*int32)(unsafe.Add(a, uint32(cn)))
			W = base.I32_rotl(S+ez+((U^T)&V^T)+-176418897, ch) + V
			*(*int32)(unsafe.Add(a, uint32(b))) = W
			bJ = 20
			co = d + bJ
			eA = *(*int32)(unsafe.Add(a, uint32(co)))
			X = base.I32_rotl(T+eA+((V^U)&W^U)+1200080426, bH) + W
			*(*int32)(unsafe.Add(a, uint32(i))) = X
			cp = d + 24
			eB = *(*int32)(unsafe.Add(a, uint32(cp)))
			Y = base.I32_rotl(eB+U+((W^V)&X^V)+-1473231341, ck) + X
			*(*int32)(unsafe.Add(a, uint32(j))) = Y
			cq = d + 28
			eC = *(*int32)(unsafe.Add(a, uint32(cq)))
			Z = base.I32_rotl(eC+V+((X^W)&Y^W)+-45705983, cm) + Y
			*(*int32)(unsafe.Add(a, uint32(l))) = Z
			cr = d + 32
			eD = *(*int32)(unsafe.Add(a, uint32(cr)))
			aa = base.I32_rotl(eD+W+((Y^X)&Z^X)+1770035416, ch) + Z
			*(*int32)(unsafe.Add(a, uint32(b))) = aa
			cs = d + 36
			eE = *(*int32)(unsafe.Add(a, uint32(cs)))
			ab = base.I32_rotl(eE+X+((Z^Y)&aa^Y)+-1958414417, bH) + aa
			*(*int32)(unsafe.Add(a, uint32(i))) = ab
			ct = d + 40
			eF = *(*int32)(unsafe.Add(a, uint32(ct)))
			ac = base.I32_rotl(eF+Y+((aa^Z)&ab^Z)+-42063, ck) + ab
			*(*int32)(unsafe.Add(a, uint32(j))) = ac
			cu = d + 44
			eG = *(*int32)(unsafe.Add(a, uint32(cu)))
			a0 = base.I32_rotl(eG+Z+((ab^aa)&ac^aa)+-1990404162, cm) + ac
			*(*int32)(unsafe.Add(a, uint32(l))) = a0
			cv = d + 48
			eH = *(*int32)(unsafe.Add(a, uint32(cv)))
			a1 = base.I32_rotl(eH+aa+((ac^ab)&a0^ab)+1804603682, ch) + a0
			*(*int32)(unsafe.Add(a, uint32(b))) = a1
			cw = d + 52
			eI = *(*int32)(unsafe.Add(a, uint32(cw)))
			ad = base.I32_rotl(eI+ab+((a0^ac)&a1^ac)+-40341101, bH) + a1
			*(*int32)(unsafe.Add(a, uint32(i))) = ad
			cx = d + 56
			eJ = *(*int32)(unsafe.Add(a, uint32(cx)))
			f = -1
			c8 = ad ^ f
			ae = base.I32_rotl(eJ+ac+(ad&a1|a0&c8)+-1502002290, ck) + ad
			*(*int32)(unsafe.Add(a, uint32(j))) = ae
			cy = d + 60
			eK = *(*int32)(unsafe.Add(a, uint32(cy)))
			c9 = ae ^ f
			a2 = base.I32_rotl(eK+a0+(ae&ad|a1&c9)+1236535329, cm) + ae
			*(*int32)(unsafe.Add(a, uint32(l))) = a2
			eL = *(*int32)(unsafe.Add(a, uint32(ci)))
			cz = 5
			af = base.I32_rotl(eL+a1+(a2&ad|ae&c8)+-165796510, cz) + a2
			*(*int32)(unsafe.Add(a, uint32(b))) = af
			eM = *(*int32)(unsafe.Add(a, uint32(cp)))
			cA = 9
			ag = base.I32_rotl(eM+ad+(af&ae|a2&c9)+-1069501632, cA) + af
			*(*int32)(unsafe.Add(a, uint32(i))) = ag
			eN = *(*int32)(unsafe.Add(a, uint32(cu)))
			cB = 14
			ah = base.I32_rotl(eN+ae+((ag^af)&a2^af)+643717713, cB) + ag
			*(*int32)(unsafe.Add(a, uint32(j))) = ah
			eO = *(*int32)(unsafe.Add(a, uint32(d)))
			ai = base.I32_rotl(eO+a2+((ah^ag)&af^ag)+-373897302, bJ) + ah
			*(*int32)(unsafe.Add(a, uint32(l))) = ai
			eP = *(*int32)(unsafe.Add(a, uint32(co)))
			aj = base.I32_rotl(eP+af+((ai^ah)&ag^ah)+-701558691, cz) + ai
			*(*int32)(unsafe.Add(a, uint32(b))) = aj
			eQ = *(*int32)(unsafe.Add(a, uint32(ct)))
			ak = base.I32_rotl(eQ+ag+((aj^ai)&ah^ai)+38016083, cA) + aj
			*(*int32)(unsafe.Add(a, uint32(i))) = ak
			eR = *(*int32)(unsafe.Add(a, uint32(cy)))
			al = base.I32_rotl(eR+ah+((ak^aj)&ai^aj)+-660478335, cB) + ak
			*(*int32)(unsafe.Add(a, uint32(j))) = al
			eS = *(*int32)(unsafe.Add(a, uint32(cn)))
			am = base.I32_rotl(eS+ai+((al^ak)&aj^ak)+-405537848, bJ) + al
			*(*int32)(unsafe.Add(a, uint32(l))) = am
			eT = *(*int32)(unsafe.Add(a, uint32(cs)))
			an = base.I32_rotl(eT+aj+((am^al)&ak^al)+568446438, cz) + am
			*(*int32)(unsafe.Add(a, uint32(b))) = an
			eU = *(*int32)(unsafe.Add(a, uint32(cx)))
			ao = base.I32_rotl(eU+ak+((an^am)&al^am)+-1019803690, cA) + an
			*(*int32)(unsafe.Add(a, uint32(i))) = ao
			eV = *(*int32)(unsafe.Add(a, uint32(cl)))
			ap = base.I32_rotl(eV+al+((ao^an)&am^an)+-187363961, cB) + ao
			*(*int32)(unsafe.Add(a, uint32(j))) = ap
			eW = *(*int32)(unsafe.Add(a, uint32(cr)))
			aq = base.I32_rotl(eW+am+((ap^ao)&an^ao)+1163531501, bJ) + ap
			*(*int32)(unsafe.Add(a, uint32(l))) = aq
			eX = *(*int32)(unsafe.Add(a, uint32(cw)))
			ar = base.I32_rotl(eX+an+((aq^ap)&ao^ap)+-1444681467, cz) + aq
			*(*int32)(unsafe.Add(a, uint32(b))) = ar
			eY = *(*int32)(unsafe.Add(a, uint32(cj)))
			as = base.I32_rotl(eY+ao+((ar^aq)&ap^aq)+-51403784, cA) + ar
			*(*int32)(unsafe.Add(a, uint32(i))) = as
			eZ = *(*int32)(unsafe.Add(a, uint32(cq)))
			bK = base.I32_rotl(eZ+ap+((as^ar)&aq^ar)+1735328473, cB) + as
			*(*int32)(unsafe.Add(a, uint32(j))) = bK
			e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
			bL = base.I32_rotl(e0+aq+((bK^as)&ar^as)+-1926607734, bJ) + bK
			*(*int32)(unsafe.Add(a, uint32(l))) = bL
			e1 = *(*int32)(unsafe.Add(a, uint32(co)))
			da = bL ^ bK
			bM = base.I32_rotl(e1+ar+(da^as)+-378558, bG) + bL
			*(*int32)(unsafe.Add(a, uint32(b))) = bM
			e2 = *(*int32)(unsafe.Add(a, uint32(cr)))
			cC = 11
			bN = base.I32_rotl(e2+as+(bM^da)+-2022574463, cC) + bM
			*(*int32)(unsafe.Add(a, uint32(i))) = bN
			e3 = *(*int32)(unsafe.Add(a, uint32(cu)))
			db = bN ^ bM
			a3 = base.I32_rotl(e3+bK+(db^bL)+1839030562, bI) + bN
			*(*int32)(unsafe.Add(a, uint32(j))) = a3
			e4 = *(*int32)(unsafe.Add(a, uint32(cx)))
			cD = 23
			a4 = base.I32_rotl(e4+bL+(db^a3)+-35309556, cD) + a3
			*(*int32)(unsafe.Add(a, uint32(l))) = a4
			e5 = *(*int32)(unsafe.Add(a, uint32(ci)))
			a5 = base.I32_rotl(e5+bM+(a3^bN^a4)+-1530992060, bG) + a4
			*(*int32)(unsafe.Add(a, uint32(b))) = a5
			e6 = *(*int32)(unsafe.Add(a, uint32(cn)))
			a6 = base.I32_rotl(e6+bN+(a4^a3^a5)+1272893353, cC) + a5
			*(*int32)(unsafe.Add(a, uint32(i))) = a6
			e7 = *(*int32)(unsafe.Add(a, uint32(cq)))
			a7 = base.I32_rotl(e7+a3+(a5^a4^a6)+-155497632, bI) + a6
			*(*int32)(unsafe.Add(a, uint32(j))) = a7
			e8 = *(*int32)(unsafe.Add(a, uint32(ct)))
			a8 = base.I32_rotl(e8+a4+(a6^a5^a7)+-1094730640, cD) + a7
			*(*int32)(unsafe.Add(a, uint32(l))) = a8
			e9 = *(*int32)(unsafe.Add(a, uint32(cw)))
			a9 = base.I32_rotl(e9+a5+(a7^a6^a8)+681279174, bG) + a8
			*(*int32)(unsafe.Add(a, uint32(b))) = a9
			fa = *(*int32)(unsafe.Add(a, uint32(d)))
			ba = base.I32_rotl(fa+a6+(a8^a7^a9)+-358537222, cC) + a9
			*(*int32)(unsafe.Add(a, uint32(i))) = ba
			fb = *(*int32)(unsafe.Add(a, uint32(cl)))
			bb = base.I32_rotl(fb+a7+(a9^a8^ba)+-722521979, bI) + ba
			*(*int32)(unsafe.Add(a, uint32(j))) = bb
			fc = *(*int32)(unsafe.Add(a, uint32(cp)))
			bc = base.I32_rotl(fc+a8+(ba^a9^bb)+76029189, cD) + bb
			*(*int32)(unsafe.Add(a, uint32(l))) = bc
			fd = *(*int32)(unsafe.Add(a, uint32(cs)))
			bd = base.I32_rotl(fd+a9+(bb^ba^bc)+-640364487, bG) + bc
			*(*int32)(unsafe.Add(a, uint32(b))) = bd
			fe = *(*int32)(unsafe.Add(a, uint32(cv)))
			be = base.I32_rotl(fe+ba+(bc^bb^bd)+-421815835, cC) + bd
			*(*int32)(unsafe.Add(a, uint32(i))) = be
			ff = *(*int32)(unsafe.Add(a, uint32(cy)))
			bf = base.I32_rotl(ff+bb+(bd^bc^be)+530742520, bI) + be
			*(*int32)(unsafe.Add(a, uint32(j))) = bf
			fg = *(*int32)(unsafe.Add(a, uint32(cj)))
			bg = base.I32_rotl(fg+bc+(be^bd^bf)+-995338651, cD) + bf
			*(*int32)(unsafe.Add(a, uint32(l))) = bg
			fh = *(*int32)(unsafe.Add(a, uint32(d)))
			cE = 6
			bh = base.I32_rotl(fh+bd+(bg|(be^f)^bf)+-198630844, cE) + bg
			*(*int32)(unsafe.Add(a, uint32(b))) = bh
			fi = *(*int32)(unsafe.Add(a, uint32(cq)))
			cF = 10
			bi = base.I32_rotl(fi+be+(bh|(bf^f)^bg)+1126891415, cF) + bh
			*(*int32)(unsafe.Add(a, uint32(i))) = bi
			fj = *(*int32)(unsafe.Add(a, uint32(cx)))
			cG = 15
			bj = base.I32_rotl(fj+bf+(bi|(bg^f)^bh)+-1416354905, cG) + bi
			*(*int32)(unsafe.Add(a, uint32(j))) = bj
			fk = *(*int32)(unsafe.Add(a, uint32(co)))
			cH = 21
			bk = base.I32_rotl(fk+bg+(bj|(bh^f)^bi)+-57434055, cH) + bj
			*(*int32)(unsafe.Add(a, uint32(l))) = bk
			fl = *(*int32)(unsafe.Add(a, uint32(cv)))
			bl = base.I32_rotl(fl+bh+(bk|(bi^f)^bj)+1700485571, cE) + bk
			*(*int32)(unsafe.Add(a, uint32(b))) = bl
			fm = *(*int32)(unsafe.Add(a, uint32(cl)))
			bm = base.I32_rotl(fm+bi+(bl|(bj^f)^bk)+-1894986606, cF) + bl
			*(*int32)(unsafe.Add(a, uint32(i))) = bm
			fn = *(*int32)(unsafe.Add(a, uint32(ct)))
			bn = base.I32_rotl(fn+bj+(bm|(bk^f)^bl)+-1051523, cG) + bm
			*(*int32)(unsafe.Add(a, uint32(j))) = bn
			fo = *(*int32)(unsafe.Add(a, uint32(ci)))
			bo = base.I32_rotl(fo+bk+(bn|(bl^f)^bm)+-2054922799, cH) + bn
			*(*int32)(unsafe.Add(a, uint32(l))) = bo
			fp = *(*int32)(unsafe.Add(a, uint32(cr)))
			bp = base.I32_rotl(fp+bl+(bo|(bm^f)^bn)+1873313359, cE) + bo
			*(*int32)(unsafe.Add(a, uint32(b))) = bp
			fq = *(*int32)(unsafe.Add(a, uint32(cy)))
			bq = base.I32_rotl(fq+bm+(bp|(bn^f)^bo)+-30611744, cF) + bp
			*(*int32)(unsafe.Add(a, uint32(i))) = bq
			fr = *(*int32)(unsafe.Add(a, uint32(cp)))
			br = base.I32_rotl(fr+bn+(bq|(bo^f)^bp)+-1560198380, cG) + bq
			*(*int32)(unsafe.Add(a, uint32(j))) = br
			fs = *(*int32)(unsafe.Add(a, uint32(cw)))
			bs = base.I32_rotl(fs+bo+(br|(bp^f)^bq)+1309151649, cH) + br
			*(*int32)(unsafe.Add(a, uint32(l))) = bs
			ft = *(*int32)(unsafe.Add(a, uint32(cn)))
			bt = base.I32_rotl(ft+bp+(bs|(bq^f)^br)+-145523070, cE) + bs
			*(*int32)(unsafe.Add(a, uint32(b))) = bt
			fu = *(*int32)(unsafe.Add(a, uint32(cu)))
			bO = base.I32_rotl(fu+bq+(bt|(br^f)^bs)+-1120210379, cF) + bt
			*(*int32)(unsafe.Add(a, uint32(i))) = bO
			fv = *(*int32)(unsafe.Add(a, uint32(cj)))
			cI = base.I32_rotl(fv+br+(bO|(bs^f)^bt)+718787259, cG) + bO
			*(*int32)(unsafe.Add(a, uint32(j))) = cI
			fw = *(*int32)(unsafe.Add(a, uint32(cs)))
			dc = bO + bF
			*(*int32)(unsafe.Add(a, uint32(i))) = dc
			dd = cI + aZ
			*(*int32)(unsafe.Add(a, uint32(j))) = dd
			de = bt + cL
			*(*int32)(unsafe.Add(a, uint32(b))) = de
			df = cI + o + base.I32_rotl(fw+bs+(cI|(bt^f)^bO)+-343485551, cH)
			*(*int32)(unsafe.Add(a, uint32(l))) = df
			dg = c7 + f
			if dg != 0 {
				d = d + 64
				c7 = dg
				bF = dc
				aZ = dd
				o = df
				cL = de
				continue
			}
			break
			break
		}
	}
	fz = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = fz
	fA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = fA
	m.G0 = b + 144
	return
}
func Fn8238(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, d, c, t int32
	var e, f, g, h, i, j, k, l, n, o, p int64
	_ = t
	q = m.G0
	b = q - 16
	m.G0 = b
	switch l0 & 255 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8:
		goto j
	case 9:
		goto k
	case 10:
		goto l
	case 11, 13:
		goto a
	case 12:
		goto m
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = m.G0
	d = 16
	c = s - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	t = Fn12717(m, r, 17054609, b)
	a = m.M
	m.G0 = c + d
	Fn12460(m)
	a = m.M
	Fn12621(m)
	a = m.M
	Fn12315(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
b:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1167088121787636991
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = 1167088121787636990
	goto a
m:
	h = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l1+120))) = h
	i = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l1+112))) = i
	j = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l1+104))) = j
	k = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l1+96))) = k
	l = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l1+88))) = l
	n = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l1+80))) = n
	o = -4942790177534073029
	*(*int64)(unsafe.Add(a, uint32(l1+72))) = o
	p = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(l1+64))) = p
	*(*int64)(unsafe.Add(a, uint32(l1+56))) = h
	*(*int64)(unsafe.Add(a, uint32(l1+48))) = i
	*(*int64)(unsafe.Add(a, uint32(l1+40))) = j
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = k
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = l
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = n
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = o
	*(*int64)(unsafe.Add(a, uint32(l1))) = base.I64_extend_i32_u(int32(16842816)) ^ p
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l1+60))) = 1541459225
	e = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(l1+52))) = e
	f = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(l1+44))) = f
	g = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(l1+36))) = g
	*(*int64)(unsafe.Add(a, uint32(l1+28))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(l1+20))) = e
	*(*int64)(unsafe.Add(a, uint32(l1+12))) = f
	*(*int64)(unsafe.Add(a, uint32(l1+4))) = g
	*(*int32)(unsafe.Add(a, uint32(l1))) = 1795745351
	goto a
k:
	base.MemoryFill(m, l1, int32(0), int32(200))
	goto a
j:
	base.MemoryFill(m, l1, int32(0), int32(200))
	goto a
i:
	base.MemoryFill(m, l1, int32(0), int32(200))
	goto a
h:
	base.MemoryFill(m, l1, int32(0), int32(200))
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(l1+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(l1+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(l1+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = -4942790177534073029
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(l1+56))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(l1+48))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(l1+40))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(l1+32))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = 7105036623409894663
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = -6534734903820487822
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(l1+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(l1+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = -644479594506691305
	goto a
c:
	*(*int64)(unsafe.Add(a, uint32(l1))) = -1167088121787636991
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = -1009589776
	*(*int64)(unsafe.Add(a, uint32(l1+8))) = 1167088121787636990
	goto a
	goto a
}
func Fn8258(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, f, j, k, d, l, n, y, o, z, p, g, A, B, C, q int32
	var b, D, E, F, e, r, s, G, t, H, u, h, I, J, K, v int32
	var c, L, N, O int32
	var w, x int64
	_, _ = E, N
	if l0 == 0 {
	} else {
		i = l1 + 20
		f = l0
		for {
			j = *(*int32)(unsafe.Add(a, uint32(f+4)))
			k = *(*int32)(unsafe.Add(a, uint32(f+16)))
			if k == 0 {
			} else {
				d = l1
				for {
					l = *(*int32)(unsafe.Add(a, uint32(d+516)))
					if l != 0 {
						d = l
						continue
					}
					break
					break
				}
				n = d + 592
				y = *(*int32)(unsafe.Add(a, uint32(n)))
				o = k + -8
				z = *(*int32)(unsafe.Add(a, uint32(o)))
				p = z + 8
				g = y - p
				*(*int32)(unsafe.Add(a, uint32(n))) = g
				A = *(*int32)(unsafe.Add(a, uint32(d+600)))
				if uint32(A) < 2 {
				} else {
					B = *(*int32)(unsafe.Add(a, uint32(d+596)))
					C = m.G0
					q = 48
					b = C - q
					m.G0 = b
					w = *(*int64)(unsafe.Add(a, uint32(d+560)))
					*(*int32)(unsafe.Add(a, uint32(b+40))) = 1859
					*(*int32)(unsafe.Add(a, uint32(b+28))) = B
					*(*int32)(unsafe.Add(a, uint32(b+24))) = g
					*(*int32)(unsafe.Add(a, uint32(b+20))) = p
					*(*int32)(unsafe.Add(a, uint32(b+16))) = 45
					*(*float64)(unsafe.Add(a, uint32(b+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(w)))
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
					*(*int32)(unsafe.Add(a, uint32(b))) = d
					D = *(*int32)(unsafe.Add(a, _consts[12]))
					E = Fn12634(m, D, 17058643, b)
					a = m.M
					m.G0 = b + q
				}
				F = *(*int32)(unsafe.Add(a, uint32(i)))
				m.T0[F].(func(*base.Module, int32))(m, o)
				a = m.M
			}
			e = l1
			for {
				r = *(*int32)(unsafe.Add(a, uint32(e+516)))
				if r != 0 {
					e = r
					continue
				}
				break
				break
			}
			s = e + 592
			G = *(*int32)(unsafe.Add(a, uint32(s)))
			t = f + -8
			H = *(*int32)(unsafe.Add(a, uint32(t)))
			u = H + 8
			h = G - u
			*(*int32)(unsafe.Add(a, uint32(s))) = h
			I = *(*int32)(unsafe.Add(a, uint32(e+600)))
			if uint32(I) < 2 {
			} else {
				J = *(*int32)(unsafe.Add(a, uint32(e+596)))
				K = m.G0
				v = 48
				c = K - v
				m.G0 = c
				x = *(*int64)(unsafe.Add(a, uint32(e+560)))
				*(*int32)(unsafe.Add(a, uint32(c+40))) = 1860
				*(*int32)(unsafe.Add(a, uint32(c+28))) = J
				*(*int32)(unsafe.Add(a, uint32(c+24))) = h
				*(*int32)(unsafe.Add(a, uint32(c+20))) = u
				*(*int32)(unsafe.Add(a, uint32(c+16))) = 45
				*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(h), base.F32_convert_i64_u(x)))
				*(*int64)(unsafe.Add(a, uint32(c)+8)) = x
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				L = *(*int32)(unsafe.Add(a, _consts[12]))
				N = Fn12634(m, L, 17058643, c)
				a = m.M
				m.G0 = c + v
			}
			O = *(*int32)(unsafe.Add(a, uint32(i)))
			m.T0[O].(func(*base.Module, int32))(m, t)
			a = m.M
			if j != 0 {
				f = j
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, B, b, e, t, C, g, i, u, j, l, D, E, n, v, o int32
	var p, F, w, G, x, h, f, q, y, H, c, I, J, K, L, z int32
	var N, O, r, P, Q, s, R, d int32
	var A, S int64
	_ = R
	k = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	if l0 == k {
		d = k
		goto a
	}
	e = l0
d:
	t = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if t != 0 {
		e = t
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+520)))
	if (C+-1)&-3 == 0 {
		d = k
		goto a
	}
	A = base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(e+544))) = A
	*(*int64)(unsafe.Add(a, uint32(e+536))) = 0
	if l1 != 0 {
		goto e
	}
	d = 1
a:
	m.G0 = b + 32
	return d
e:
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(e+552))) = uint8(g)
	i = 16988212
	Fn12408(m)
	a = m.M
	u = Fn12678(m, i, 61)
	a = m.M
	if u != i {
		goto f
	}
	f = 0
g:
	if f == 0 {
		d = g
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	y = b + 28
	H = m.G0
	c = H - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn12665(m, c, 0)
	a = m.M
	S = Fn12667(m, c, 10, 1, 4294967295)
	a = m.M
	if y == q {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(c)+40))
	K = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(y))) = f + (I - J) + K
h:
	m.G0 = c + 128
	L = *(*int32)(unsafe.Add(a, _consts[117]))
	if L != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == f {
		goto c
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if N == 0 {
		goto i
	}
c:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = O
	d = g
	goto a
f:
	j = 0
	l = u - i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))))
	if D != 0 {
		h = j
		goto b
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[150]))
	if n == E {
		h = j
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		h = j
		goto b
	}
	o = v
	p = n + 4
j:
	F = Fn12687(m, i, o, l)
	a = m.M
	if F != 0 {
		goto k
	}
	w = o + l
	G = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if G == 61 {
		goto l
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != 0 {
		o = x
		p = p + 4
		goto j
	}
	h = j
b:
	f = h
	goto g
l:
	h = w + 1
	goto b
i:
	if base.I32_wrap_i64(S) == 0 {
		d = g
		goto a
	}
	r = 16
	*(*int64)(unsafe.Add(a, uint32(b+r))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038367
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = m.G0
	s = Q - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	R = Fn12717(m, P, 17058339, b)
	a = m.M
	m.G0 = s + r
	d = g
	goto a
}
func Fn8297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, C, b, e, t, D, g, j, u, k, l, E, F, n, v, o int32
	var p, G, w, H, x, h, f, q, y, I, c, J, K, L, N, z int32
	var O, P, r, Q, R, s, S, d int32
	var A, B, T int64
	_ = S
	i = 0
	C = m.G0
	b = C - 32
	m.G0 = b
	if l0 == i {
		d = i
		goto a
	}
	if l1 == 0 {
		d = i
		goto a
	}
	e = l0
d:
	t = *(*int32)(unsafe.Add(a, uint32(e+516)))
	if t != 0 {
		e = t
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+520)))
	if (D+-1)&-3 == 0 {
		d = i
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e+536))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(e+552))) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(e+544))) = B
	j = 16988212
	Fn12408(m)
	a = m.M
	u = Fn12678(m, j, 61)
	a = m.M
	if u != j {
		goto e
	}
	f = 0
f:
	if f == 0 {
		d = g
		goto a
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	y = b + 28
	I = m.G0
	c = I - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn12665(m, c, 0)
	a = m.M
	T = Fn12667(m, c, 10, 1, 4294967295)
	a = m.M
	if y == q {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+40))
	L = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(y))) = f + (J - K) + L
g:
	m.G0 = c + 128
	N = *(*int32)(unsafe.Add(a, _consts[117]))
	if N != 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if z == f {
		goto c
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if O == 0 {
		goto h
	}
c:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[117])) = P
	d = g
a:
	m.G0 = b + 32
	return d
e:
	k = 0
	l = u - j
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))))
	if E != 0 {
		h = k
		goto b
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[150]))
	if n == F {
		h = k
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
		h = k
		goto b
	}
	o = v
	p = n + 4
i:
	G = Fn12687(m, j, o, l)
	a = m.M
	if G != 0 {
		goto j
	}
	w = o + l
	H = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if H == 61 {
		goto k
	}
j:
	x = *(*int32)(unsafe.Add(a, uint32(p)))
	if x != 0 {
		o = x
		p = p + 4
		goto i
	}
	h = k
b:
	f = h
	goto f
k:
	h = w + 1
	goto b
h:
	if base.I32_wrap_i64(T) == 0 {
		d = g
		goto a
	}
	r = 16
	*(*int64)(unsafe.Add(a, uint32(b+r))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = 17038312
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = m.G0
	s = R - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	S = Fn12717(m, Q, 17058339, b)
	a = m.M
	m.G0 = s + r
	d = g
	goto a
}
func Fn8328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var j, k, l, b, n, o, p, q, r, s, t, u, v, g, D, E int32
	var c, d, w, F, G, H, e int32
	var x, y, z, h, A, I, i, f int64
	var B, J, C float32
	_ = H
	j = 1
	k = l1 + 4
	if base.B2i32(uint32(k) < 5)&int32(base.Ui32(int32(29))>>(uint(k&255)%32)) != 0 {
		e = j
	} else {
		if l5 == 2 {
			e = j
		} else {
			l = -1
			b = l0
			for {
				n = l + 1
				o = *(*int32)(unsafe.Add(a, uint32(b+516)))
				if o != 0 {
					l = n
					b = o
					continue
				}
				break
				break
			}
			p = 0
			q = base.B2i32(l5 == p) & base.B2i32(l0 == b)
			if q != 0 {
				r = 560
			} else {
				r = 568
			}
			x = *(*int64)(unsafe.Add(a, uint32(b+r)))
			s = l3 - l2
			y = base.I64_extend_i32_s(s)
			if uint64(y^-1) < uint64(x) {
				e = p
			} else {
				t = b + 560
				u = b + 568
				if q != 0 {
					v = t
				} else {
					v = u
				}
				*(*int64)(unsafe.Add(a, uint32(v))) = x + y
				z = *(*int64)(unsafe.Add(a, uint32(u)))
				h = *(*int64)(unsafe.Add(a, uint32(t)))
				A = z + h
				if h == 0 {
					B = base.F32_div(base.F32_convert_i64_u(z+22), float32(22))
				} else {
					B = base.F32_div(base.F32_convert_i64_u(A), base.F32_convert_i64_u(h))
				}
				I = *(*int64)(unsafe.Add(a, uint32(b+584)))
				if uint64(A) < uint64(I) {
					g = 1
				} else {
					J = *(*float32)(unsafe.Add(a, uint32(b+580)))
					g = base.F32_le(B, J)
				}
				D = *(*int32)(unsafe.Add(a, uint32(b+576)))
				if uint32(D) < 2 {
					e = g
				} else {
					E = m.G0
					c = E - 48
					m.G0 = c
					d = b
					for {
						w = *(*int32)(unsafe.Add(a, uint32(d+516)))
						if w != 0 {
							d = w
							continue
						}
						break
						break
					}
					F = *(*int32)(unsafe.Add(a, uint32(d+576)))
					if F == 0 {
					} else {
						i = *(*int64)(unsafe.Add(a, uint32(d+568)))
						f = *(*int64)(unsafe.Add(a, uint32(d+560)))
						if f == 0 {
							C = base.F32_div(base.F32_convert_i64_u(i+22), float32(22))
						} else {
							C = base.F32_div(base.F32_convert_i64_u(i+f), base.F32_convert_i64_u(f))
						}
						*(*int32)(unsafe.Add(a, uint32(c+32))) = 17063712
						*(*float64)(unsafe.Add(a, uint32(c+24))) = base.F64_promote_f32(C)
						*(*int64)(unsafe.Add(a, uint32(c+16))) = i
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
						*(*int32)(unsafe.Add(a, uint32(c))) = d
						G = *(*int32)(unsafe.Add(a, _consts[12]))
						H = Fn12634(m, G, 16856936, c)
						a = m.M
					}
					m.G0 = c + 48
					Fn8346(m, b, n, l2, l3, s, l4, l5)
					a = m.M
					e = g
				}
			}
		}
	}
	return e
}
func Fn8456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, j, k, l, h, e, n, o, i, d, f, c int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(1 <= l2-l1) {
		return -1
	}
	g = l0 + 72
	a = l1
c:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = int32(*(*uint8)(unsafe.Add(b, uint32(g+j))))
	switch k + -2 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 3:
		d = 2
		goto b
	case 4:
		goto f
	case 5:
		goto g
	case 7:
		goto h
	case 8:
		goto i
	case 19:
		goto j
	}
	d = 1
b:
	f = a + d
	if 0 < l2-f {
		a = f
		goto c
	}
	c = f
a:
	*(*int32)(unsafe.Add(b, uint32(l3))) = c
	return 6
j:
	if a != l1 {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l1 + 1
	return 39
h:
	if a != l1 {
		c = a
		goto a
	}
	h = 1
	e = l1 + h
	if h <= l2-e {
		goto k
	}
	return -3
i:
	if a != l1 {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l1 + 1
	return 7
d:
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return 0
e:
	if a != l1 {
		c = a
		goto a
	}
	l = Fn8452(m, l0, l1+1, l2, l3)
	b = m.M
	return l
g:
	d = 4
	goto b
f:
	d = 3
	goto b
k:
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	o = int32(*(*uint8)(unsafe.Add(b, uint32(g+n))))
	if o == 10 {
		goto l
	}
	i = e
m:
	*(*int32)(unsafe.Add(b, uint32(l3))) = i
	return 7
l:
	i = l1 + 2
	goto m
}
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.M
	var a, l, g, o, e, f, d, k, h, i, b, j, p, q, n int32
	_ = o
	a = *(*int32)(unsafe.Add(c, uint32(l1)))
	l = *(*int32)(unsafe.Add(c, uint32(l3)))
	g = l4 - l
	o = base.B2i32(g < l2-a)
	if g < l2-a {
		goto c
	}
	e = l2
d:
	if uint32(e) <= uint32(a) {
		b = e
		goto a
	}
	f = 0
	d = e
e:
	k = d + -1
	h = int32(*(*uint8)(unsafe.Add(c, uint32(k))))
	if h&248 != 240 {
		goto f
	}
	if uint32(f+-3) <= 4294967291 {
		goto g
	}
	i = 0
b:
	if uint32(a) < uint32(k) {
		f = i + 1
		d = k
		goto e
	}
	b = a
a:
	j = b - a
	if j == 0 {
		goto h
	}
	base.MemoryCopy(m, l, a, j)
h:
	p = *(*int32)(unsafe.Add(c, uint32(l1)))
	*(*int32)(unsafe.Add(c, uint32(l1))) = p + j
	q = *(*int32)(unsafe.Add(c, uint32(l3)))
	*(*int32)(unsafe.Add(c, uint32(l3))) = q + j
	if g < l2-a {
		goto i
	}
	n = base.B2i32(uint32(b) < uint32(e))
j:
	return n
c:
	e = a + g
	goto d
f:
	if h&240 != 224 {
		goto k
	}
	if uint32(f+-2) <= 4294967292 {
		goto l
	}
	i = 0
	goto b
g:
	b = d + 3
	goto a
k:
	if h&224 != 192 {
		goto m
	}
	if uint32(f+-1) <= 4294967293 {
		goto n
	}
	i = 0
	goto b
l:
	b = d + 2
	goto a
m:
	if -1 < base.I32_extend8_s(h) {
		b = d
		goto a
	}
	i = f
	goto b
n:
	b = d + 1
	goto a
i:
	n = 2
	goto j
}
func Fn8534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, p, e, q, r, f, s, t, g, u, v, h, w, x, i int32
	var y, j, z, k, l, b, c, n int32
	_ = z
	if l1-l0 < 12 {
		n = -1
	} else {
		d = 0
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		if o != 0 {
			b = l0
			c = d
		} else {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
			if p != 67 {
				b = l0
				c = d
			} else {
				e = l0 + 2
				q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				if q == 0 {
					r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
					if r == 68 {
						f = l0 + 4
						s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
						if s == 0 {
							t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
							if t == 65 {
								g = l0 + 6
								u = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
								if u == 0 {
									v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
									if v == 84 {
										h = l0 + 8
										w = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
										if w == 0 {
											x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
											if x == 65 {
												i = l0 + 10
												y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
												if y == 0 {
													j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
													z = base.B2i32(j == 91)
													if j == 91 {
														k = 8
													} else {
														k = 0
													}
													if j == 91 {
														l = l0 + 12
													} else {
														l = i
													}
													b = l
													c = k
												} else {
													b = i
													c = d
												}
											} else {
												b = h
												c = d
											}
										} else {
											b = h
											c = d
										}
									} else {
										b = g
										c = d
									}
								} else {
									b = g
									c = d
								}
							} else {
								b = f
								c = d
							}
						} else {
							b = f
							c = d
						}
					} else {
						b = e
						c = d
					}
				} else {
					b = e
					c = d
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = b
		n = c
	}
	return n
}
func Fn8567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, d, b, j, k, l, n, o, p, q, e, f, r, s, g int32
	var h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.T0[l2].(func(*base.Module, int32, int32))(m, c+8, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 != 0 {
		Fn12726(m, l0)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if -1 < k {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if l&64 != 0 {
		goto e
	}
d:
	n = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, n, 16879123)
	a = m.M
f:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[151]))
	if p < q {
		goto g
	}
	Fn8601(m, d)
	a = m.M
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[151]))
	if r < s {
		goto c
	}
	Fn8601(m, b)
	a = m.M
a:
	m.G0 = c + 16
	return
e:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4107(m, o, b, d)
	a = m.M
	goto f
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
}
func Fn8608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, g, E, F, G, H, d, h, n, I, o, p, q, r, s int32
	var t, J, i, j, u, v, w, K, L, e, N, x, y, O, P, z int32
	var f, A, B, Q, k, R, c, l, C, S, T, U, V int32
	_ = I
	D = m.G0
	b = D - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	if g <= -1 {
		goto d
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = g + 1
	F = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if F == E {
		goto e
	}
	G = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if h == 1 {
		goto f
	}
	n = h
g:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(n)
	if h != 1 {
		goto a
	}
	I = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(o)
	if o == p {
		goto h
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[154]))
	if r == q {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[155]))
	J = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = s
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(s)
	i = q
j:
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if v != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	w = i + 4
	if r<<2 != w {
		i = w
		goto j
	}
	if J == 0 {
		goto a
	}
	Fn12725(m, t)
	a = m.M
a:
	m.G0 = d + 16
e:
	Fn8609(m, b, 19595340, l1, l2, b+44, 0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L != 0 {
		goto k
	}
	e = Fn12723(m, 8)
	a = m.M
	if e == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 54
	*(*int32)(unsafe.Add(a, uint32(e))) = 19594928
	l = 19594984
	C = e
m:
	S = *(*int32)(unsafe.Add(a, uint32(l+4)))
	T = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, C, S, T)
	a = m.M
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = V + -1
	m.G0 = b + 48
	return U
o:
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = m.G0
	k = Q - 16
	m.G0 = k
	if g != -1 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, k+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = G
	goto g
i:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(K)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N != 1 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if y != 0 {
		l = x
		C = y
		goto m
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	z = P + 88
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = x
	if f == O {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	goto n
p:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, I, c, b, J, d, r, K, g, L, N, O, h, s, j, t int32
	var u, k, v, P, w, i, x, Q, e, y, z, A, l, R, S, n int32
	var T, B, U, f, C, D, E, o, V, W, X, p, F, G, Y int32
	var Z, aa, ab, ac, ad, ae, af, ag, H int64
	q = 0
	I = m.G0
	c = I - 48
	m.G0 = c
	b = c + 8
	J = m.G0
	d = J - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	r = Fn1799(m, l2, l3, d+12)
	a = m.M
	if r < q {
		goto d
	}
	if r == 0 {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	k = 0
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.G0 = d + 64
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if P != 1 {
		goto f
	}
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	H = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = c + 48
	return
h:
	v = 4
	Fn8571(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = s + 1
j:
	j = Fn12722(m, 4)
	a = m.M
	if j == 0 {
		goto h
	}
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19598096
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	u = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(j))) = l3
	k = u
	goto a
d:
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	N = *(*int32)(unsafe.Add(a, _consts[157]))
	if N == 2 {
		goto l
	}
	Fn8564(m, d+63)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, _consts[158]))
	if L == O {
		goto i
	}
	Fn8565(m, d+24, g)
	a = m.M
m:
	h = d + 24
	Z = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	k = 1
	goto a
k:
	Fn8566(m, d+24)
	a = m.M
	goto m
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(i) < 9 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if x != i {
		n = x
		goto b
	}
	Q = m.G0
	e = Q - 16
	m.G0 = e
	y = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(y) < 9 {
		A = y
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if z < 0 {
		goto p
	}
	A = z
o:
	Fn8671(m, e+8, l1, int32(1)<<(uint(32-base.I32_clz(A))%32))
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == -1 {
		goto q
	}
	if l != 0 {
		goto r
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = 0
	goto g
n:
	B = l1 + 4
	if i == 8 {
		goto s
	}
	p = l1 + 36
	F = i
	G = B
t:
	*(*int32)(unsafe.Add(a, uint32(G+F<<2))) = w
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n + 1
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(T+n<<2))) = w
	goto c
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = S
	goto b
r:
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8571(m, l, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = e + 16
	goto u
s:
	U = m.G0
	f = U - 16
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(C) < 9 {
		E = C
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if D < 0 {
		goto w
	}
	E = D
v:
	Fn8671(m, f+8, l1, int32(1)<<(uint(32-base.I32_clz(E))%32))
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if o == -1 {
		goto x
	}
	if o != 0 {
		goto y
	}
	Fn8672(m, 19759052, 17, 19759072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = B
	F = W
	G = X
	goto t
y:
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8571(m, o, V)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	Fn8568(m, 19759052, 17, 19759936)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.G0 = f + 16
	goto z
}
func Fn8691(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, g, b, q, r, h, i, c, j, k, e, l, s, n, t, f int32
	var d, u, v, w, o int32
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if r&g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[159]))
	if 1073741823 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[159])) = h + 1
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
c:
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20225472
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19765972
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
e:
	m.G0 = b + 16
	return
d:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	l = Fn3114(m, l1, b+12)
	a = m.M
	if l == e {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	o = e
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	goto e
f:
	n = l0 + 8
	t = m.G0
	f = t - 16
	m.G0 = f
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, _consts[157]))
	if v == 2 {
		goto i
	}
	Fn8564(m, f+15)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, _consts[158]))
	if u == w {
		goto j
	}
	Fn8565(m, n, d)
	a = m.M
k:
	m.G0 = f + 16
	o = 1
	goto g
j:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, n)
	a = m.M
	goto k
}
func Fn8818(m *base.Module) int32 {
	a := m.M
	var G, H, b, i, I, J, p, K, q, L, e, N, O, P, Q, r int32
	var R, S, T, s, U, V, W, f, j, t, X, u, v, w, x, y int32
	var z, Y, k, l, A, B, C, Z, aa, c, ab, ac, D, ad, g, E int32
	var ae, af, ag, F, ah, ai, n, aj, ak, al, d, am, an, o, ao, ap int32
	var h int32
	_ = X
	G = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[151]))
	if G < i {
		goto h
	}
	if i == -1 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[160]))
	J = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if I == J {
		goto j
	}
	if p&255 == 3 {
		goto c
	}
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(K)
	q = b + 14
	L = m.G0
	e = L - 16
	m.G0 = e
	N = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	switch N {
	default:
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto d
	}
	O = 0
	P = 2
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(O)
	if Q != 1 {
		goto m
	}
	r = Fn4712(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if r != 0 {
		goto n
	}
	Fn11345(m, e+12, 19781384, 0, e, 19763756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return h
e:
	an = Fn4819(m)
	a = m.M
	o = *(*int32)(unsafe.Add(a, _consts[151]))
	if o <= -1 {
		goto o
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = o + 1
	ap = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if ap == ao {
		goto p
	}
	Fn8563(m)
	a = m.M
p:
	h = an
	goto a
q:
	al = m.G0
	d = al - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 127
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764260
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19764324
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if p&255 == 3 {
		goto e
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(ac)
	D = b + 15
	ad = m.G0
	g = ad - 16
	m.G0 = g
	E = int32(*(*uint8)(unsafe.Add(a, _consts[161])))
	if uint32(E) < 2 {
		goto r
	}
	switch E + -2 {
	default:
	case 1:
		goto f
	}
	Fn8594(m, 19763090, 113, 19764604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	aa = m.G0
	c = aa - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16780778
	ab = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(ab)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19764244
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = i + 1
	s = 2
	U = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if U == T {
		h = s
		goto a
	}
	V = 0
	W = m.G0
	f = W - 16
	m.G0 = f
	j = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if j == 1 {
		goto s
	}
	t = j
t:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(t)
	if j != 1 {
		goto b
	}
	X = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(u)
	if u == v {
		goto u
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	if x == w {
		goto v
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[155]))
	Y = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = y
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(y)
	k = w
w:
	l = *(*int32)(unsafe.Add(a, uint32(z+k)))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, l)
	a = m.M
g:
	C = k + 4
	if x<<2 != C {
		k = C
		goto w
	}
	if Y == 0 {
		goto b
	}
	Fn12725(m, z)
	a = m.M
b:
	m.G0 = f + 16
	h = s
	goto a
c:
	S = *(*int32)(unsafe.Add(a, _consts[162]))
	if S != 0 {
		goto q
	}
	goto e
k:
	Fn8594(m, 19763048, 85, 19763536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 16
	goto c
n:
	R = 3
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(R)
	goto d
l:
	Fn8594(m, 19763090, 113, 19763536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8624(m, 19763448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = V
	goto t
v:
	Z = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(Z)
	goto b
u:
	Fn10203(m, f+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	ai = Fn4819(m)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[151]))
	if n <= -1 {
		goto y
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = n + 1
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if ak == aj {
		goto z
	}
	Fn8563(m)
	a = m.M
z:
	h = ai
	goto a
f:
	m.G0 = g + 16
	goto x
A:
	ah = 3
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(ah)
	goto f
r:
	ae = 0
	af = 2
	*(*uint8)(unsafe.Add(a, _consts[161])) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(ae)
	if ag != 1 {
		goto B
	}
	F = Fn4712(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = F
	if F != 0 {
		goto A
	}
	Fn11345(m, g+12, 19781384, 19763568, 341, 19763740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
B:
	Fn8624(m, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	Fn8569(m, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8569(m, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn8635(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn8849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, y, d, z, h, L, A, B, N, l, C, O, P, Q, R int32
	var S, T, U, V, W, X, Y, i, D, e, n, o, p, E, Z, aa int32
	var s, ab, t, F, G, ac, q, u, H, ad, v, ae, w, af, x, j int32
	var r, ag, I, k, ah, ai, g, aj, ak, al, am, an, ao int32
	var f, c, ap, J int64
	K = m.G0
	b = K - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 3256155501228994608
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	d = 10
	z = base.I32_div_u_s(y, d)
	h = 48
	L = z + h
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(L)
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	B = base.I32_div_u_s(A, d)
	N = B + h
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(N)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	C = base.I32_div_u_s(l, d)
	O = base.I32_rem_u_s(C, d)
	P = O | h
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(P)
	Q = base.I32_div_u_s(l, int32(100))
	R = base.I32_rem_u_s(Q, d)
	S = R | h
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(S)
	T = base.I32_div_u_s(l, int32(1000))
	U = base.I32_rem_u_s(T, d)
	V = U | h
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(V)
	W = l - C*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(W)
	X = y - z*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(X)
	Y = A - B*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(Y)
	i = b + 12
	D = 3
	e = 0
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		goto h
	}
	if ((b+3)&-4-b-e)&3 != 0 {
		goto i
	}
	if uint32(D) <= uint32(e) {
		j = e
		goto f
	}
	p = e
j:
	E = b + p
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if (Z|aa)&-2139062144 != 0 {
		j = p
		goto f
	}
	s = p + 8
	if uint32(s) < uint32(D) {
		p = s
		goto j
	}
	j = s
f:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	r = j
k:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+r))))
	if ag < 0 {
		k = r
		goto b
	}
	I = r + 1
	if d != I {
		r = I
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
m:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ah != 1 {
		goto n
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	ai = m.G0
	g = ai - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = 20105300
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 20102416
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 24
	J = 32
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(J)%64) | base.I64_extend_i32_u(g+8)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(J)%64) | base.I64_extend_i32_u(g)
	Fn8594(m, 16780435, g+16, 20102432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto l
b:
	if uint32(k) < uint32(d) {
		e = k
		goto g
	}
	goto o
i:
	k = e + 1
	goto b
h:
	f = 1103806595072
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[163]))))
	switch ab + -2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto m
d:
	k = x + 1
	goto b
c:
	w = e + 2
	if uint32(d) <= uint32(w) {
		c = 0
		goto a
	}
	af = int32(*(*int8)(unsafe.Add(a, uint32(b+w))))
	if af <= -65 {
		x = w
		goto d
	}
	c = 2203318222848
	goto a
s:
	u = int32(*(*int8)(unsafe.Add(a, uint32(b+G))))
	switch n + -240 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
	if 2 < uint32((o+15)&255) {
		c = f
		goto a
	}
	if u < -64 {
		goto e
	}
	c = f
	goto a
v:
	q = int32(*(*int8)(unsafe.Add(a, uint32(b+F))))
	switch n + -224 {
	case 0:
		goto w
	default:
	case 13:
		goto x
	}
	if uint32((o+31)&255) < 12 {
		goto y
	}
	if o&-2 != -18 {
		c = f
		goto a
	}
	if q < -64 {
		goto c
	}
	c = f
	goto a
z:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(b+t))))
	if -65 < ac {
		c = f
		goto a
	}
	x = t
	goto d
r:
	G = e + 1
	if uint32(G) < uint32(d) {
		goto s
	}
	c = 0
	goto a
q:
	F = e + 1
	if uint32(F) < uint32(d) {
		goto v
	}
	c = 0
	goto a
p:
	t = e + 1
	if uint32(t) < uint32(d) {
		goto z
	}
	c = 0
	goto a
x:
	if -97 < q {
		c = f
		goto a
	}
	goto c
w:
	if q&-32 == -96 {
		goto c
	}
	c = f
	goto a
y:
	if q < -64 {
		goto c
	}
	c = f
	goto a
e:
	H = e + 2
	if uint32(H) < uint32(d) {
		goto A
	}
	c = 0
	goto a
u:
	if -113 < u {
		c = f
		goto a
	}
	goto e
t:
	if uint32((u+112)&255) < 48 {
		goto e
	}
	c = f
	goto a
A:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	if !(ad <= -65) {
		c = 2203318222848
		goto a
	}
	v = e + 3
	if uint32(d) <= uint32(v) {
		c = 0
		goto a
	}
	ae = int32(*(*int8)(unsafe.Add(a, uint32(b+v))))
	if ae < -64 {
		x = v
		goto d
	}
	c = 3302829850624
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	al = *(*int32)(unsafe.Add(a, uint32(b)+20))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)+12))
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, aj, ak, al)
	a = m.M
	m.G0 = b + 32
	return ao
}
func Fn8876(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, e, l, f, n, g, o, p, h, q, c, w, x, r int32
	var s, t int32
	var y, i, z, u, v, d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			y = *(*int64)(unsafe.Add(a, uint32(b)))
			e = b
			l = k
			f = b + 8
			i = (y ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					q = f
					d = i
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -128
						z = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = z & u
						if v == u {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					d = v ^ -9187201950435737472
				}
				c = *(*int32)(unsafe.Add(a, uint32(h-base.I32_wrap_i64(base.I64_ctz(d))<<1&240+-4)))
				w = 0
				x = *(*int32)(unsafe.Add(a, _consts[151]))
				if w < x {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
					a = m.M
				}
				t = l + -1
				if t != 0 {
					e = h
					l = t
					f = q
					i = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		Fn12726(m, b-j<<4+-16)
		a = m.M
	}
	return
}
func Fn8945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, e, h, b, o, i, f, g, d, c, p, q, j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 1 {
		goto d
	}
	i = l1 + 4
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(d) < uint32(c) {
		goto a
	}
	if uint32(f) < uint32(d) {
		goto a
	}
	if c == f {
		goto c
	}
	if c == 0 {
		goto f
	}
	p = int32(*(*int8)(unsafe.Add(a, uint32(g+c))))
	if p <= -65 {
		goto a
	}
f:
	if d == f {
		goto c
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(g+d))))
	if q <= -65 {
		goto a
	}
c:
	j = d - c
	k = g + c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	Fn11158(m, g, f, c, d, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 0 {
		i = l1 + 12
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == 0 {
		goto b
	}
	if uint32(b) < uint32(e) {
		goto h
	}
	if e == b {
		goto b
	}
i:
	Fn11158(m, h, e, b, e, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = e - b
	k = h + b
	goto g
h:
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+b))))
	if o < -64 {
		goto i
	}
	goto b
	goto b
}
func Fn9037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, f, o, g, d, p, q, r, i, j, s, h, e, t int32
	var u, v, w, x, y, z, A, k, l int32
	var B, C, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = Fn2152(m, l1)
	a = m.M
	if c != 0 {
		goto c
	}
	f = b + 80
	o = m.G0
	g = o - 16
	m.G0 = g
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	if q == 2 {
		goto e
	}
	Fn8564(m, g+15)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == r {
		goto f
	}
	Fn8565(m, f, d)
	a = m.M
g:
	m.G0 = g + 16
	Fn9002(m, l0, f)
	a = m.M
a:
	m.G0 = b + 112
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = Fn3114(m, c, b+40)
	a = m.M
	if i != 0 {
		goto h
	}
	j = b + 8
	s = m.G0
	h = s - 16
	m.G0 = h
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == 2 {
		goto j
	}
	Fn8564(m, h+15)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if t == v {
		goto k
	}
	Fn8565(m, j, e)
	a = m.M
l:
	m.G0 = h + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9002(m, l0, b+40)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8566(m, f)
	a = m.M
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9023(m, b, l2, i, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == -1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
k:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, j)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, l, c int32
	var n, f int64
	g = m.G0
	b = g - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 8
	h = Fn9156(m, b+16, b+40)
	a = m.M
	if h != 0 {
		l = m.G0
		c = l - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+16, 20089916)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
		n = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(b+16)
		Fn8591(m, l0, 16780778, b+40)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if j == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(b)+20))
			Fn12726(m, k)
			a = m.M
		}
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = e
			if e != 0 {
			} else {
				Fn2144(m, l2)
				a = m.M
			}
		}
		m.G0 = b + 64
		return
	}
}
func Fn9061(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, f, o, g, d, p, q, r, i, j, s, h, e, t int32
	var u, v, w, x, y, z, A, k, l int32
	var B, C, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = Fn2152(m, l1)
	a = m.M
	if c != 0 {
		goto c
	}
	f = b + 80
	o = m.G0
	g = o - 16
	m.G0 = g
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	if q == 2 {
		goto e
	}
	Fn8564(m, g+15)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == r {
		goto f
	}
	Fn8565(m, f, d)
	a = m.M
g:
	m.G0 = g + 16
	Fn9002(m, l0, f)
	a = m.M
a:
	m.G0 = b + 112
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = Fn3114(m, c, b+40)
	a = m.M
	if i != 0 {
		goto h
	}
	j = b + 8
	s = m.G0
	h = s - 16
	m.G0 = h
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == 2 {
		goto j
	}
	Fn8564(m, h+15)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if t == v {
		goto k
	}
	Fn8565(m, j, e)
	a = m.M
l:
	m.G0 = h + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9002(m, l0, b+40)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8566(m, f)
	a = m.M
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9052(m, b, l2, i, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == -1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
k:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, j)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9095(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, f, o, g, d, p, q, r, i, j, s, h, e, t int32
	var u, v, w, x, y, z, A, k, l int32
	var B, C, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = Fn2152(m, l1)
	a = m.M
	if c != 0 {
		goto c
	}
	f = b + 80
	o = m.G0
	g = o - 16
	m.G0 = g
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	if q == 2 {
		goto e
	}
	Fn8564(m, g+15)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == r {
		goto f
	}
	Fn8565(m, f, d)
	a = m.M
g:
	m.G0 = g + 16
	Fn9002(m, l0, f)
	a = m.M
a:
	m.G0 = b + 112
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = Fn3114(m, c, b+40)
	a = m.M
	if i != 0 {
		goto h
	}
	j = b + 8
	s = m.G0
	h = s - 16
	m.G0 = h
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == 2 {
		goto j
	}
	Fn8564(m, h+15)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if t == v {
		goto k
	}
	Fn8565(m, j, e)
	a = m.M
l:
	m.G0 = h + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9002(m, l0, b+40)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8566(m, f)
	a = m.M
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9094(m, b, l2, i, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == -1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
k:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, j)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, c, f, o, g, d, p, q, r, i, j, s, h, e, t int32
	var u, v, w, x, y, z, A, k, l int32
	var B, C, D, E int64
	n = m.G0
	b = n - 112
	m.G0 = b
	c = Fn2152(m, l1)
	a = m.M
	if c != 0 {
		goto c
	}
	f = b + 80
	o = m.G0
	g = o - 16
	m.G0 = g
	d = Fn4125(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	q = *(*int32)(unsafe.Add(a, _consts[157]))
	if q == 2 {
		goto e
	}
	Fn8564(m, g+15)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == r {
		goto f
	}
	Fn8565(m, f, d)
	a = m.M
g:
	m.G0 = g + 16
	Fn9002(m, l0, f)
	a = m.M
a:
	m.G0 = b + 112
	return
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	i = Fn3114(m, c, b+40)
	a = m.M
	if i != 0 {
		goto h
	}
	j = b + 8
	s = m.G0
	h = s - 16
	m.G0 = h
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, _consts[157]))
	if u == 2 {
		goto j
	}
	Fn8564(m, h+15)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, _consts[158]))
	if t == v {
		goto k
	}
	Fn8565(m, j, e)
	a = m.M
l:
	m.G0 = h + 16
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	B = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9002(m, l0, b+40)
	a = m.M
b:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	Fn8570(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8566(m, f)
	a = m.M
	goto g
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn9121(m, b, l2, i, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if z == -1 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
k:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, j)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn9126(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, e, f, c, n, o, g, h, d, p, q, i, j, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[151]))
		if k < l {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[151]))
		if n < o {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		} else {
			Fn8601(m, c)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[151]))
		if p < q {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r < 1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12726(m, s)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < 1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, u)
		a = m.M
	}
	return
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Y, h, z, A, Z, b, i, B, C, aa, D, E, j, k, ab, ac int32
	var ad, ae, af, l, F, ag, ah, n, f, ai, c, o, G, H, aj, I int32
	var J, p, q, ak, al, am, an, ao, r, K, ap, s, L, N, d, aq int32
	var ar, t, g, O, P, Q, as, e, u, R, S, at, T, U, v, w int32
	var au, av, aw, ax, ay, az, aA, V, x, y, W, X, aB int32
	if l3 != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint32(Y-h) {
		l = h
		goto b
	}
	z = 2
	A = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	i = z + h
	if uint32(z) <= uint32(i) {
		goto g
	}
	B = 0
	Fn8633(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = s
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = ar
	g = s
	O = L
	P = N
h:
	if uint32(d) <= uint32(t-g) {
		V = t
		x = g
		y = O
		goto d
	}
	Q = 1
	as = m.G0
	e = as - 16
	m.G0 = e
	u = d + g
	if uint32(d) <= uint32(u) {
		goto i
	}
	R = 0
	Fn8633(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah != n {
		r = n
		goto e
	}
	f = 1
	ai = m.G0
	c = ai - 16
	m.G0 = c
	o = f + n
	if uint32(f) <= uint32(o) {
		goto j
	}
	G = 0
	Fn8633(m, G, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 2604
	*(*uint16)(unsafe.Add(a, uint32(F+l))) = uint16(ag)
	s = l + 2
	L = F
	goto c
k:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = af
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = 8
	E = C << 1
	if uint32(i) < uint32(E) {
		goto l
	}
	j = i
m:
	if uint32(j) < uint32(D) {
		goto n
	}
	k = j
o:
	Fn8635(m, b+4, C, aa, k, A, A)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = E
	goto m
n:
	k = D
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto k
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ap = 10
	*(*uint8)(unsafe.Add(a, uint32(K+r))) = uint8(ap)
	s = r + 1
	L = K
	goto c
q:
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = ao
	goto e
j:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	I = 8
	J = H << 1
	if uint32(o) < uint32(J) {
		goto r
	}
	p = o
s:
	if uint32(p) < uint32(I) {
		goto t
	}
	q = p
u:
	Fn8635(m, c+4, H, aj, q, f, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak != 1 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, al, am)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = J
	goto s
t:
	q = I
	goto u
v:
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = q
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = an
	m.G0 = c + 16
	goto q
a:
	aB = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aB)
	return
d:
	if d == 0 {
		goto w
	}
	base.MemoryCopy(m, y+x, aq, d)
w:
	W = x + d
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = W
	X = P + -1
	if X != 0 {
		t = V
		g = W
		O = y
		P = X
		goto h
	}
	goto a
x:
	ay = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	V = az
	x = aA
	y = ay
	goto d
i:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	at = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(u) < uint32(U) {
		goto y
	}
	v = u
z:
	if uint32(v) < uint32(T) {
		goto A
	}
	w = v
B:
	Fn8635(m, e+4, S, at, w, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if au != 1 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8633(m, av, aw)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	v = U
	goto z
A:
	w = T
	goto B
C:
	ax = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = w
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ax
	m.G0 = e + 16
	goto x
}
func Fn9306(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, j, d, g, f, l, n, h, o, p, q, r, s, i int32
	var t, u, v, w, x, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	l = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19619534, 14)
	a = m.M
	if l != 0 {
		c = j
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	h = 1
	o = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, h)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = Fn9162(m, p, q, d, g)
	a = m.M
	if r == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
b:
	x = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = x
	goto a
c:
	s = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = Fn9162(m, t, u, b, 19630584)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	w = Fn9216(m, b, 19630309, 2)
	a = m.M
	if w != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn9314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, e, f, g, c int32
	var t, u, v, w, x, y, z, A, B, d int32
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
	p = Fn8678(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn8678(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn8678(m, q, l15, l16, l17, l18)
	a = m.M
	s = Fn8678(m, r, l19, l20, l21, l22)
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
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19774971, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19630533, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4724 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4724
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4724 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn9381(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var k, f, h, i, g, j, a, b, l, n, c, d int32
	k = m.G0
	f = k - 16
	m.G0 = f
	if l1 < 0 {
		h = l1 ^ -2147483648
	} else {
		h = 87
	}
	switch h + -12 {
	case 0, 1, 2, 24, 25, 26, 27:
		c = 19584114
		d = 25
	default:
		i = f + 8
		g = 37
		if l1 < 0 {
			j = l1 ^ -2147483648
		} else {
			j = 87
		}
		switch j {
		default:
			a = 19584280
			b = g
		case 1:
			a = 19584317
			b = 21
		case 2:
			a = 19584338
			b = 47
		case 3:
			a = 19584385
			b = 92
		case 4:
			a = 19584477
			b = 43
		case 5:
			a = 19584520
			b = 51
		case 6:
			a = 19584571
			b = 14
		case 7:
			a = 19584585
			b = 15
		case 8:
			a = 19584600
			b = 18
		case 9:
			a = 19584618
			b = 30
		case 10:
			a = 19584648
			b = 22
		case 11:
			a = 19584670
			b = 35
		case 12:
			a = 19584705
			b = 62
		case 13:
			a = 19584767
			b = 67
		case 14:
			a = 19584834
			b = 59
		case 15:
			a = 19584893
			b = 43
		case 16:
			a = 19584936
			b = 72
		case 17:
			a = 19585008
			b = 83
		case 18:
			a = 19585091
			b = 20
		case 19:
			a = 19585111
			b = 33
		case 20:
			a = 19585144
			b = 45
		case 21:
			a = 19585189
			b = 30
		case 22:
			a = 19585219
			b = 42
		case 23:
			a = 19585261
			b = 43
		case 24:
			a = 19585304
			b = 31
		case 25:
			a = 19585335
			b = 106
		case 26:
			a = 19585441
			b = 105
		case 27:
			a = 19585546
			b = 24
		case 28:
			a = 19585570
			b = 43
		case 29:
			a = 19585613
			b = 30
		case 30:
			a = 19585643
			b = 76
		case 31:
			a = 19585719
			b = 67
		case 32:
			a = 19585786
			b = 66
		case 33:
			a = 19585852
			b = 39
		case 34:
			a = 19585891
			b = 43
		case 35, 61:
			a = 19585934
			b = 26
		case 36:
			a = 19585960
			b = 34
		case 37:
			a = 19585994
			b = 34
		case 38:
			a = 19586028
			b = 35
		case 39:
			a = 19586063
			b = 31
		case 40:
			a = 19586094
			b = 47
		case 41:
			a = 19586141
			b = 28
		case 42:
			a = 19586169
			b = 29
		case 43:
			a = 19586198
			b = 29
		case 44:
			a = 19586227
			b = 27
		case 45:
			a = 19586254
			b = 28
		case 46:
			a = 19586282
			b = 31
		case 47:
			a = 19586313
			b = 58
		case 48:
			a = 19586371
			b = 31
		case 49:
			a = 19586402
			b = 69
		case 50:
			a = 19586471
			b = 65
		case 51:
			a = 19586536
			b = 68
		case 52:
			a = 19586604
			b = 30
		case 53:
			a = 19586634
			b = 66
		case 54:
			a = 19586700
			b = 29
		case 55:
			a = 19586729
			b = 60
		case 56:
			a = 19586789
			b = 59
		case 57:
			a = 19586848
			b = 49
		case 58:
			a = 19586897
			b = 20
		case 59:
			a = 19586917
			b = 25
		case 60:
			a = 1
			b = 0
		case 62:
			a = 19586942
			b = 38
		case 63:
			a = 19586980
			b = 38
		case 64:
			a = 19587018
			b = 28
		case 65:
			a = 19587046
			b = 62
		case 66:
			a = 19587108
			b = 49
		case 67:
			a = 19587157
			b = 71
		case 68:
			a = 19587228
			b = 26
		case 69:
			a = 19587254
			b = 28
		case 70:
			a = 19587282
			b = 28
		case 71:
			a = 19587310
			b = 47
		case 72:
			a = 19587357
			b = 32
		case 73:
			a = 19587389
			b = 41
		case 74:
			a = 19587430
			b = 36
		case 75:
			a = 19587466
			b = 49
		case 76:
			a = 19587515
			b = 27
		case 77:
			a = 19587542
			b = 29
		case 78:
			a = 19587571
			b = 35
		case 79:
			a = 19587606
			b = 31
		case 80:
			a = 19587637
			b = 58
		case 81:
			a = 19587695
			b = 33
		case 82:
			a = 19587728
			b = 42
		case 83:
			a = 19587770
			b = 33
		case 84:
			a = 19587803
			b = 38
		case 85:
			a = 19587841
			b = g
		case 86:
			a = 19587878
			b = 24
		case 87:
			a = 19587902
			b = 102
		case 88:
			a = 19588004
			b = 57
		case 89:
			a = 19588061
			b = 47
		case 90:
			a = 19588108
			b = 25
		case 91:
			a = 19588133
			b = 27
		case 92:
			a = 19588160
			b = 38
		case 93:
			a = 19588198
			b = 30
		case 94:
			a = 19588228
			b = 41
		case 95:
			a = 19588269
			b = 32
		case 96:
			a = 19588301
			b = 35
		case 97:
			a = 19588336
			b = 36
		case 98:
			a = 19588372
			b = 47
		case 99:
			a = 19588419
			b = 63
		case 100:
			a = 19588482
			b = 39
		case 101:
			a = 19588521
			b = 51
		case 102:
			a = 19588572
			b = g
		case 103:
			a = 19588609
			b = 40
		case 104:
			a = 19588649
			b = 67
		case 105:
			a = 19588716
			b = 31
		case 106:
			a = 19588747
			b = 83
		case 107:
			a = 19588830
			b = 86
		case 108:
			a = 19588916
			b = 101
		case 109:
			a = 19589017
			b = 69
		case 110:
			a = 19589086
			b = 29
		case 111:
			a = 19589115
			b = 162
		case 112:
			a = 19589277
			b = 118
		}
		*(*int32)(unsafe.Add(e, uint32(i)+4)) = b
		*(*int32)(unsafe.Add(e, uint32(i))) = a
		l = *(*int32)(unsafe.Add(e, uint32(f)+12))
		n = *(*int32)(unsafe.Add(e, uint32(f)+8))
		c = n
		d = l
	case 4:
		c = 19584057
		d = 37
	case 6:
		c = 19584094
		d = 20
	case 15, 29, 30, 31, 32, 71:
		c = 19584212
		d = 29
	case 69:
		c = 19584139
		d = 32
	case 70:
		c = 19584171
		d = 41
	case 77:
		c = 19584241
		d = 39
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.G0 = f + 16
	return
}
func Fn9552(m *base.Module, l0 int32) {
	a := m.M
	var l, b, d, f, n, o, p, g, h, q, c, e, i, r, s, t int32
	var j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto d
	}
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		Fn12726(m, d)
		a = m.M
	}
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto f
	}
	m.T0[i].(func(*base.Module, int32))(m, e)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto b
	}
	Fn12726(m, e)
	a = m.M
	return
c:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[151]))
	if !(o < p) {
		Fn8601(m, b)
		a = m.M
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
b:
	return
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	if !(s < t) {
		Fn8601(m, c)
		a = m.M
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
}
func Fn9592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4742 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4742
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4742 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, f, D, E, F, G, d, g, l, H, n, o, p, q, r int32
	var s, I, h, i, t, u, v, J, K, L, w, N, j, k, x, O int32
	var P, Q, y, e, z, A, R, c, S, T, B, U, V int32
	var W int64
	_, _ = H, U
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[151]))
	if f <= -1 {
		goto e
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = f + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if E == D {
		goto f
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if g == 1 {
		goto g
	}
	l = g
h:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(l)
	if g != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto i
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == p {
		goto j
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = r
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(r)
	h = p
k:
	i = *(*int32)(unsafe.Add(a, uint32(s+h)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	v = h + 4
	if q<<2 != v {
		h = v
		goto k
	}
	if I == 0 {
		goto b
	}
	Fn12725(m, s)
	a = m.M
b:
	m.G0 = d + 16
f:
	Fn8609(m, b, 19593972, l1, l2, b+44, 0)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	if W == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[164]))
	Fn8599(m, b, K, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 0
	B = w
l:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = V + -1
	m.G0 = b + 48
	return B
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 1 {
		goto m
	}
	if x != 0 {
		goto n
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Q + 88
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	if e == P {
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
	Fn2144(m, e)
	a = m.M
a:
	B = 0
	goto l
e:
	N = m.G0
	j = N - 16
	m.G0 = j
	if f != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, j+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = F
	goto h
j:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(J)
	goto b
i:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, x, S, T)
	a = m.M
	goto a
m:
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, k, l, n, o, p, e, f, q, g, h, r, s, t int32
	var d, u, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+11)))
	if k&24 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		if uint32(c) < 128 {
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
			d = 1
		} else {
			e = c&63 | -128
			f = int32(uint32(c) >> 6)
			if 2048 <= uint32(c) {
				g = int32(uint32(c) >> 12)
				h = f&63 | -128
				if 65535 < uint32(c) {
					*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(h)
					s = g&63 | -128
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
					t = int32(uint32(c)>>18) | -16
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
					d = 4
				} else {
					*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
					*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
					r = g | 224
					*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
					d = 3
				}
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
				q = f | 192
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				d = 2
			}
		}
		u = Fn8815(m, l1, b+12, d)
		a = m.M
		i = u
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+16))
		p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l, c)
		a = m.M
		i = p
	}
	m.G0 = b + 16
	return i
}
func Fn9669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, l, c, n, d, e, g, b, o, f, h int32
	var p int64
	var q float64
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < 0 {
		goto c
	}
	k = i
d:
	switch k {
	default:
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483648
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	return
h:
	Fn8571(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		h = i
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Fn12723(m, b)
	a = m.M
	if f == 0 {
		goto h
	}
	if b == 0 {
		h = f
		goto a
	}
	base.MemoryCopy(m, f, o, b)
	h = f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483645
	return
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2147483646
	q = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = q
	return
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != 0 {
		goto j
	}
	g = 4
b:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
c:
	k = j ^ -2147483648
	goto d
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = c << 2
	e = Fn12723(m, d)
	a = m.M
	if e == 0 {
		goto i
	}
	if d == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, n, d)
	g = e
	goto b
}
func Fn9671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4753 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4753
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4753 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn9688(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, c, o, p, e, f, d, q int32
	var r, s, t, u, v, w, x int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn8599(m, b+8, h, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+60)) = q
		v = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+52)) = v
		w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = w
		x = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(d)+36)) = x
	} else {
		r = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		if j == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			Fn12726(m, k)
			a = m.M
		}
		l = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if l == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			Fn12726(m, n)
			a = m.M
		}
		c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		if c == 0 {
		} else {
			o = 0
			p = *(*int32)(unsafe.Add(a, _consts[151]))
			if o < p {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < e {
				} else {
					f = e + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = f
					if f != 0 {
					} else {
						Fn2144(m, c)
						a = m.M
					}
				}
			} else {
				Fn8601(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 48
	return
}
func Fn9731(m *base.Module, l0 int32) {
	a := m.M
	var p, q, b, r, g, s, h, t, i, j, u, k, v, w, l, x int32
	var n, y, z, A, T, B, C, D, U, E, F, G, V, H, I, W int32
	var d, X, Y, J, K, c, Z, aa, L, ab, N, O, ac, ad, e, P int32
	var Q int32
	var ae, o, af, R, S, f int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
	if q != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	Fn9752(m, b+8)
	a = m.M
	if b == -1 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + -1
	if r != 1 {
		goto a
	}
	Fn12725(m, b)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if s == 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	t = s
	i = h
	j = h + 8
	o = (ae ^ -1) & -9187201950435737472
h:
	if o != 0 {
		l = i
		x = j
		f = o
		goto i
	}
	u = i
	k = j
j:
	v = k + 8
	w = u + -96
	af = *(*int64)(unsafe.Add(a, uint32(k)))
	R = -9187201950435737472
	S = af & R
	if S == R {
		u = w
		k = v
		goto j
	}
	l = w
	x = v
	f = S ^ -9187201950435737472
i:
	n = l + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(f)))>>3))*12
	y = n + -12
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
	if A != 1 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	Fn8877(m, T)
	a = m.M
k:
	B = n + -8
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
	if D != 1 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	Fn9754(m, U)
	a = m.M
l:
	E = n + -4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = G + -1
	if G != 1 {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	Fn8878(m, V)
	a = m.M
m:
	H = t + -1
	if H != 0 {
		t = H
		i = l
		j = x
		o = (f + -1) & f
		goto h
	}
g:
	I = g * 12 & -8
	if I+g == -25 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12725(m, W-I+-16)
	a = m.M
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[151]))
	if X < Y {
		goto n
	}
	Fn8601(m, d)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if c == 0 {
		goto c
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[151]))
	if Z < aa {
		goto o
	}
	Fn8601(m, c)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[151]))
	if ac < ad {
		e = O
		goto e
	}
	Fn8601(m, O)
	a = m.M
f:
	return
n:
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < J {
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
e:
	P = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < P {
		goto f
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Q
	if Q != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
	return
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(L < 1073741824) {
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		e = ab
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
}
func Fn9813(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 96
	a = h - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19577748
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 19610616
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 20
	d = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c + 34
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 33
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19614140
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19614124
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610804
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19614108
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 35
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	g = 10
	i = Fn9323(m, l1, 19614256, 14, 19614176, g, a+f, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn9815(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 96
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19613900
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 19612888
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 54
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c + 52
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19610884
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19612872
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 53
	e = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19614492
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19614476
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + 55
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	f = 10
	h = Fn9323(m, l1, 19614636, 22, 19614556, f, a+12, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9816(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 96
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19610936
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 41
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19610632
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19614108
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 43
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19614140
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19613416
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19614124
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + 42
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	g = 10
	i = Fn9323(m, l1, 19616428, 18, 19616348, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9825(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, c, d, e, g, h, j int32
	i = m.G0
	f = 96
	a = i - f
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = 19611304
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = 19611288
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	d = 19611272
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	e = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 54
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 53
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 52
	g = 16
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	h = 10
	j = Fn9323(m, l1, 19611412, g, 19611332, h, a+12, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn9970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, i, j, d, f, e, o, k, p, g, q, r, s, h int32
	var t, u, v, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776408, 5)
	a = m.M
	if o != 0 {
		c = j
		goto a
	}
	k = n + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	g = 1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9162(m, k, i, d, f)
	a = m.M
	if r == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = v
	goto a
c:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if s != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	t = Fn9162(m, k, i, b, 19630584)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	u = Fn9216(m, b, 19630309, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn10093(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, E, F, f, v, G, w, H, I, d, J, g, x, h int32
	var i, K, b, y, e, j, L, k, z, l, A, n, o, N, O, p int32
	var B, q, C, r, c, P, D int32
	var Q int64
	_ = J
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	if s < 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u < 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = Fn12723(m, 8)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if G != 1 {
		goto f
	}
	h = v + 20
a:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	K = m.G0
	b = K - 16
	m.G0 = b
	if 67108863 < uint32(i) {
		goto c
	}
	y = 1
	if uint32(y) < uint32(i) {
		goto g
	}
	e = y
h:
	j = e << 6
	if 2147483585 <= uint32(j) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	L = Fn12730(m, b+12, 64, j)
	a = m.M
	if L != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k == 0 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	l = z
	A = k
	n = 12
	o = e
i:
	if l != o {
		p = A
		B = o
		goto j
	}
	Fn11652(m, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	p = N
	B = O
j:
	q = p + n
	C = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = C
	*(*int64)(unsafe.Add(a, uint32(q+-8))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(q+-12))) = uint8(C)
	r = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	if e != r {
		l = r
		A = p
		n = n + 64
		o = B
		goto i
	}
	c = Fn12722(m, 776)
	a = m.M
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = 19775988
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = f
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+764)) = Q
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = P
	m.G0 = b + 16
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
l:
	D = 4
	Fn11121(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	w = *(*int32)(unsafe.Add(a, _consts[165]))
	if w != 0 {
		h = w
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[166]))
	I = m.T0[H].(func(*base.Module) int32)(m)
	a = m.M
	d = Fn12723(m, 4)
	a = m.M
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	J = 0
	g = *(*int32)(unsafe.Add(a, _consts[165]))
	if g != 0 {
		goto m
	}
	x = d
n:
	*(*int32)(unsafe.Add(a, _consts[165])) = x
	if g != 0 {
		goto o
	}
	h = d
	goto a
m:
	x = g
	goto n
o:
	Fn12726(m, d)
	a = m.M
	h = g
	goto a
k:
	Fn8571(m, 8, 776)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8633(m, 64, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = i
	goto h
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, h, i, b, j, d, k, l, c, e, f, n int32
	var o, p int64
	g = l4
	h = l5
	i = m.G0
	b = i - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(h)
	Fn10160(m, b+12, l2, l3, b+32)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j != 2 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	k = *(*int32)(unsafe.Add(a, uint32(d<<2)+uint32(_consts[167])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))))
	c = Fn12723(m, 72)
	a = m.M
	if c == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
c:
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 48
	return
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
}
func Fn10362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, c, h, l, n, o, i, p, d, j, q, e, A, B int32
	var C, f, r, s, t, D, g, u, v, k, w, x int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	y = m.G0
	b = y - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	z = m.G0
	c = z - 64
	m.G0 = c
	if l4 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		i = h
		p = l
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	j = 0
	q = Fn873(m, l1, c+8, -2147483646, j)
	a = m.M
	if q == j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	m.G0 = c + 64
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10417(m, b+72, b+40, l3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	g = b + 80
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < o {
		d = n
		goto d
	}
	i = n
	p = o
	goto c
g:
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if B == 2 {
		goto k
	}
	Fn8564(m, c+63)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	if A == C {
		goto l
	}
	Fn8565(m, c+24, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
m:
	f = c + 24
	E = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	r = 1
	goto h
l:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn8566(m, c+24)
	a = m.M
	goto m
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
}
func Fn10401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, b, e, d, f int32
	var n, g, h, i, j, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
		}
		d = Fn12723(m, 48)
		a = m.M
		if d == 0 {
			Fn8571(m, 8, 48)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = 2
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			n = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l3)
			g = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
			h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
			i = *(*int64)(unsafe.Add(a, uint32(l1)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
			j = *(*int64)(unsafe.Add(a, uint32(l1)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
			k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
			f = 1
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			m.G0 = c + 48
			return
		}
	}
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, p, q, c, f, h, r, i, g, j, s, t, u, v, k, l int32
	var w, d, x, y, z, b, n, o int32
	_ = x
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e != p {
		goto a
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	r = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto b
	}
	g = f
c:
	j = 4
	Fn11412(m, c+f, h, r, g, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = 1
	l = e + k
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l
	w = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(w+e<<2))) = l5
	if l1 != k {
		goto e
	}
	if uint32(l2) < uint32(l) {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	g = i
	goto c
d:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = v
	m.G0 = c + 16
	goto a
f:
	d = Fn12723(m, 5)
	a = m.M
	if d == 0 {
		goto g
	}
	x = 0
	y = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 1
i:
	o = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
h:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8571(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, c, y, h, b, p, q, z, A, e, B, f, g, i, r, d int32
	var s, C, j, k, l, n, t, o, u, v, D, w int32
	var E, F, G, H, I, J int64
	var K float64
	_ = D
	x = m.G0
	c = x - 96
	m.G0 = c
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y == -2147483648 {
		goto e
	}
	h = Fn12723(m, 72)
	a = m.M
	if h == 0 {
		goto f
	}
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
	F = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = G
	H = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = H
	I = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = I
	J = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	base.MemoryCopy(m, h, v, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
p:
	m.G0 = c + 96
	return
f:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741824 <= w {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = w + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20198636
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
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
		goto r
	}
	goto b
m:
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C != r {
		goto u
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
		goto v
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
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = e << 2
	g = Fn12722(m, f)
	a = m.M
	if g == 0 {
		goto t
	}
	if f == 0 {
		i = g
		goto d
	}
	base.MemoryCopy(m, g, B, f)
	i = g
	goto d
u:
	if d == 0 {
		k = 1
		l = 0
		goto c
	}
	j = Fn12722(m, d)
	a = m.M
	if j == 0 {
		goto s
	}
	if d == 0 {
		goto w
	}
	base.MemoryCopy(m, j, s, d)
w:
	k = j
	l = d
	goto c
}
func Fn10573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, c, h, l, n, o, i, p, d, j, q, e, A, B int32
	var C, f, r, s, t, D, g, u, v, k, w, x int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	y = m.G0
	b = y - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	z = m.G0
	c = z - 64
	m.G0 = c
	if l4 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		i = h
		p = l
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	j = 0
	q = Fn873(m, l1, c+8, -2147483646, j)
	a = m.M
	if q == j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	m.G0 = c + 64
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10570(m, b+72, b+40, l3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	g = b + 80
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < o {
		d = n
		goto d
	}
	i = n
	p = o
	goto c
g:
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if B == 2 {
		goto k
	}
	Fn8564(m, c+63)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	if A == C {
		goto l
	}
	Fn8565(m, c+24, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
m:
	f = c + 24
	E = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	r = 1
	goto h
l:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn8566(m, c+24)
	a = m.M
	goto m
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
}
func Fn10640(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, b, f, D, E, F, G, d, g, l, H, n, o, p, q, r int32
	var s, I, h, i, t, u, v, J, K, L, w, N, j, k, x, O int32
	var P, Q, y, e, z, A, R, c, S, T, B, U, V int32
	var W int64
	_, _ = H, U
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[151]))
	if f <= -1 {
		goto e
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = f + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if E == D {
		goto f
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if g == 1 {
		goto g
	}
	l = g
h:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(l)
	if g != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto i
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[154]))
	if q == p {
		goto j
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[155]))
	I = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = r
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(r)
	h = p
k:
	i = *(*int32)(unsafe.Add(a, uint32(s+h)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	v = h + 4
	if q<<2 != v {
		h = v
		goto k
	}
	if I == 0 {
		goto b
	}
	Fn12725(m, s)
	a = m.M
b:
	m.G0 = d + 16
f:
	Fn8609(m, b, 19595108, l1, l2, b+44, 0)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	if W == 1 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[164]))
	Fn8599(m, b, K, l0)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(w)+36)) = 0
	B = w
l:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = V + -1
	m.G0 = b + 48
	return B
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	x = *(*int32)(unsafe.Add(a, uint32(b)+28))
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if O != 1 {
		goto m
	}
	if x != 0 {
		goto n
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	y = Q + 88
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = k
	if e == P {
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
	Fn2144(m, e)
	a = m.M
a:
	B = 0
	goto l
e:
	N = m.G0
	j = N - 16
	m.G0 = j
	if f != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, j+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	l = F
	goto h
j:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(J)
	goto b
i:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, x, S, T)
	a = m.M
	goto a
m:
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var y, b, z, c, h, l, n, o, i, p, d, j, q, e, A, B int32
	var C, f, r, s, t, D, g, u, v, k, w, x int32
	var E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	y = m.G0
	b = y - 112
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	z = m.G0
	c = z - 64
	m.G0 = c
	if l5 == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(l5)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		i = h
		p = l
		goto c
	}
	d = h
d:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	j = 0
	q = Fn873(m, l1, c+8, -2147483646, j)
	a = m.M
	if q == j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	r = j
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	m.G0 = c + 64
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn10727(m, b+72, b+40, l3, l4)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	g = b + 80
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = R
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, l2)
	a = m.M
b:
	m.G0 = b + 112
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	d = i
	goto d
f:
	n = 20198636
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < o {
		d = n
		goto d
	}
	i = n
	p = o
	goto c
g:
	e = Fn4125(m)
	a = m.M
	if e == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	B = *(*int32)(unsafe.Add(a, _consts[157]))
	if B == 2 {
		goto k
	}
	Fn8564(m, c+63)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	if A == C {
		goto l
	}
	Fn8565(m, c+24, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
m:
	f = c + 24
	E = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	r = 1
	goto h
l:
	Fn8570(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn8566(m, c+24)
	a = m.M
	goto m
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		goto a
	}
	Fn2144(m, k)
	a = m.M
	goto a
}
func Fn10729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, c, g, b, d, e, h, i int32
	var j, k, l, n, o, p int64
	f = m.G0
	c = f - 48
	m.G0 = c
	Fn9642(m, c+8, l3, l1, l2)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == -1 {
		goto b
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = c + 48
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
	h = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	p = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
}
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, c, l, j, A, B, C, n, o, D, k, E, F, p, f, G int32
	var H, I, J, d, q, r, K, L, N, O, g, s, P, t, b, Q int32
	var u, e, h, v, i, w, x int32
	var R, S, T, U, V, W, X, Y, y int64
	z = m.G0
	c = z - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if A&32 != 0 {
		goto e
	}
	if j == 20193232 {
		goto f
	}
	B = Fn2627(m, j, 20193232)
	a = m.M
	if B == 0 {
		goto g
	}
f:
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, C, 16792923)
	a = m.M
	k = -1
a:
	if -1 < k {
		y = 0
		goto h
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	p = F + 88
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = E
	if f == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	H = *(*int32)(unsafe.Add(a, _consts[157]))
	if H == 2 {
		goto j
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = I
	r = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	K = *(*int32)(unsafe.Add(a, _consts[157]))
	if K != 2 {
		goto k
	}
	Fn4273(m, r)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = q
	N = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if N == L {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
j:
	O = *(*int32)(unsafe.Add(a, _consts[158]))
	if G == O {
		goto l
	}
	g = c + 8
	s = 0
	P = m.G0
	t = 48
	b = P - t
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(s)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(s)
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(Q)
	Fn11411(m, b+36, b+47)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = U
	m.G0 = b + t
m:
	i = c + 8
	V = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	y = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = x
	if x != 0 {
		goto c
	}
	Fn2144(m, l2)
	a = m.M
c:
	m.G0 = c + 48
	return
l:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
n:
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < o {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + 1
o:
	D = Fn1792(m, l1, l2, l3)
	a = m.M
	k = D
	goto a
g:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto a
i:
	u = 8
	e = c + u
	h = Fn12722(m, u)
	a = m.M
	if h != 0 {
		goto p
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11406(m, d+4)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(v)
	goto m
}
func Fn10832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4914 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4914
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4914 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn10854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, o, c, b, e, f, d, g int32
	var p, h, i, j, k, l int64
	n = 0
	o = m.G0
	c = o - 48
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l2)+37)) = uint8(n)
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		d = 0
		h = *(*int64)(unsafe.Add(a, _consts[176]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, _consts[177]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, _consts[178]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, _consts[179]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[180]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(d)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(d)
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = c + 48
		return
	}
}
func Fn10881(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, n, b, d, e, o int32
	var p, f, g, h, i, j int64
	_ = o
	k = m.G0
	c = k - 48
	m.G0 = c
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((l+-1)&255) {
	} else {
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(n)
	}
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		e = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		p = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
		o = 0
		f = *(*int64)(unsafe.Add(a, _consts[181]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, _consts[182]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, _consts[183]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		i = *(*int64)(unsafe.Add(a, _consts[184]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		j = *(*int64)(unsafe.Add(a, _consts[185]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn10953(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, g, j, k, l, n, o, i, p, h, q, r, s, d, e int32
	var f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(b) < uint32(g) {
		goto e
	}
	if b == g {
		goto c
	}
f:
	Fn11158(m, c, g, 0, b, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	return
d:
	e = 1
	f = 80
	goto b
a:
	e = 0
	f = d
	goto b
c:
	switch b + -2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		d = b
		goto a
	}
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if j < -64 {
		goto f
	}
	goto c
h:
	i = 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	h = c + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (p^29559|(q^115))&65535 != 0 {
		goto k
	}
	e = i
	f = 443
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if n^1886680168|(o^115) != 0 {
		d = b
		goto a
	}
	e = 1
	f = 443
	goto b
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l == 29559 {
		goto d
	}
	d = b
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 1886680168 {
		d = b
		goto a
	}
	goto d
k:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (r^29798|(s^112))&65535 != 0 {
		d = h
		goto a
	}
	e = i
	f = 21
	goto b
}
func Fn10967(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, s, l, t, u, b, e, f, v, n, d, o, g, p, w, x int32
	var c, y, q, h, i, j, k, z, A int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = t
	e = u
c:
	if b == 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_extend8_s(f) <= -1 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(f)>>3)&28)))
	if int32(uint32(v)>>(uint(f)%32))&1 != 0 {
		goto a
	}
	n = 1
	d = n
e:
	if b != d {
		goto f
	}
	h = b
	i = 0
	j = n
	k = e
b:
	z = *(*int32)(unsafe.Add(a, uint32(r)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, s, k, h)
	a = m.M
	if A == 0 {
		b = i
		e = j
		goto c
	}
d:
	return base.B2i32(b != 0)
a:
	q = 3
	h = q
	i = b + -1
	j = e + 1
	k = f*q + 19762264
	goto b
g:
	if uint32(b) <= uint32(d+-1) {
		goto h
	}
	h = d
	i = b - d
	j = o
	k = e
	goto b
f:
	o = e + d
	g = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if g <= -1 {
		goto i
	}
	p = 1
	w = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(g)>>3)&536870908)))
	if int32(uint32(w)>>(uint(g)%32))&p == 0 {
		d = d + p
		goto e
	}
i:
	goto g
h:
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19778828
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19763032
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4612 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4612
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4612 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn11163(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, A, d, p, B, e, q, C, f, r, D, s, t, u int32
	var g, h, E, i, F, v, w, G, x, j, y, b, H, z, k, l int32
	n = 0
	if uint32(l0) < 65024 {
		goto b
	}
	c = 6
c:
	o = c + 3
	A = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[186])))
	if uint32(l0) < uint32(A&2097151) {
		goto d
	}
	d = o
e:
	p = d + 1
	B = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[186])))
	if uint32(l0) < uint32(B&2097151) {
		goto f
	}
	e = p
g:
	q = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[186])))
	if uint32(l0) < uint32(C&2097151) {
		goto h
	}
	f = q
i:
	r = 2
	D = *(*int32)(unsafe.Add(a, uint32(f<<(uint(r)%32))+uint32(_consts[186])))
	s = 11
	t = D << (uint(s) % 32)
	u = l0 << (uint(s) % 32)
	g = base.B2i32(t == u) + base.B2i32(uint32(t) < uint32(u)) + f
	h = g << (uint(r) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[186])))
	i = int32(uint32(E) >> 21)
	if 10 < uint32(g) {
		w = 35
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[187])))
	v = int32(uint32(F) >> 21)
	if g == 0 {
		x = n
		j = v
		goto k
	}
	w = v
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[188])))
	x = G & 2097151
	j = w
k:
	if j+(i^-1) == 0 {
		l = i
		goto a
	}
	y = 0
	b = i
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[189]))))
	z = y + H
	if uint32(l0-x) < uint32(z) {
		l = b
		goto a
	}
	k = b + 1
	if j+-1 != k {
		y = z
		b = k
		goto l
	}
	l = k
a:
	return l & 1
b:
	c = n
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
}
func Fn11164(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, c, o, A, d, p, B, e, q, C, f, r, D, s, t, u int32
	var g, h, E, i, F, v, w, G, x, j, y, b, H, z, k, l int32
	n = 0
	if uint32(l0) < 69821 {
		goto b
	}
	c = 5
c:
	o = c + 3
	A = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[190])))
	if uint32(l0) < uint32(A&2097151) {
		goto d
	}
	d = o
e:
	p = d + 1
	B = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[190])))
	if uint32(l0) < uint32(B&2097151) {
		goto f
	}
	e = p
g:
	q = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[190])))
	if uint32(l0) < uint32(C&2097151) {
		goto h
	}
	f = q
i:
	r = 2
	D = *(*int32)(unsafe.Add(a, uint32(f<<(uint(r)%32))+uint32(_consts[190])))
	s = 11
	t = D << (uint(s) % 32)
	u = l0 << (uint(s) % 32)
	g = base.B2i32(t == u) + base.B2i32(uint32(t) < uint32(u)) + f
	h = g << (uint(r) % 32)
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[190])))
	i = int32(uint32(E) >> 21)
	if 9 < uint32(g) {
		w = 43
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[191])))
	v = int32(uint32(F) >> 21)
	if g == 0 {
		x = n
		j = v
		goto k
	}
	w = v
j:
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[192])))
	x = G & 2097151
	j = w
k:
	if j+(i^-1) == 0 {
		l = i
		goto a
	}
	y = 0
	b = i
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[193]))))
	z = y + H
	if uint32(l0-x) < uint32(z) {
		l = b
		goto a
	}
	k = b + 1
	if j+-1 != k {
		y = z
		b = k
		goto l
	}
	l = k
a:
	return l & 1
b:
	c = n
	goto c
d:
	d = c
	goto e
f:
	e = d
	goto g
h:
	f = e
	goto i
}
func Fn11170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, c, d, y, h, p, q, r, e, f, s, t, z, u, A, v int32
	var w, i, a, j, g, B, k, x, l, n int32
	o = (l2 + 3) & -4
	if o == l2 {
		goto d
	}
	c = o - l2
	d = 0
e:
	y = int32(*(*uint8)(unsafe.Add(b, uint32(l2+d))))
	if y == l1&255 {
		l = d
		n = 1
		goto a
	}
	h = d + 1
	if c != h {
		d = h
		goto e
	}
	p = l3 + -8
	if uint32(p) < uint32(c) {
		a = c
		j = h
		goto b
	}
	q = c
	r = p
f:
	e = l1 & 255 * 16843009
	f = q
g:
	s = 16843008
	t = l2 + f
	z = *(*int32)(unsafe.Add(b, uint32(t)))
	u = z ^ e
	A = *(*int32)(unsafe.Add(b, uint32(t+4)))
	v = A ^ e
	w = -2139062144
	if (s-u|u)&(s-v|v)&w != w {
		a = f
		j = e
		goto b
	}
	i = f + 8
	if uint32(i) <= uint32(r) {
		f = i
		goto g
	}
	a = i
	j = e
b:
	if l3 == a {
		x = j
		goto c
	}
	g = 0
h:
	B = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a+g))))
	if B == l1&255 {
		goto i
	}
	k = g + 1
	if l3-a == k {
		x = k
		goto c
	}
	g = k
	goto h
a:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(b, uint32(l0))) = n
	return
d:
	q = 0
	r = l3 + -8
	goto f
c:
	l = x
	n = 0
	goto a
i:
	l = g + a
	n = 1
	goto a
}
func Fn11337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn11339(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn11344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, j, d, u, k, e, b, v, l, n, h, o, w, f, p int32
	var x, c, q, g, r, y, i int32
	_ = s
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	u = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if u != 4945 {
		goto f
	}
	k = d
g:
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = 4945
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = h
		goto a
	}
	if h == 0 {
		o = n
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = x
j:
	q = 0
	if c == -1 {
		i = q
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == c {
		goto k
	}
	r = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	if g != c {
		c = g
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y + -1
	i = q
c:
	*(*int32)(unsafe.Add(a, _consts[151])) = t
	return i
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
b:
	w = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = w
	goto a
m:
	if b == 0 {
		goto d
	}
	o = b
	goto b
n:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto m
	}
	l = base.B2i32(b == 0)
	n = b
	goto i
h:
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == 4945 {
		k = e
		goto g
	}
	goto n
k:
	r = c + 1
	goto l
}
func Fn11439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn11412(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn11473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, g, G, H, I, J, d, h, o, K, p, q, r, s, t int32
	var u, L, i, j, v, w, x, N, y, O, P, k, z, Q, R, A int32
	var e, B, C, S, T, U, c, f, V, W, l, D, X, Y, E, Z int32
	var aa, ab, n int32
	_, _ = K, Z
	F = m.G0
	b = F - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	if g <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = g + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if h == 1 {
		goto f
	}
	o = h
g:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(o)
	if h != 1 {
		goto b
	}
	K = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(p)
	if p == q {
		goto h
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == r {
		goto i
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = t
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(t)
	i = r
j:
	j = *(*int32)(unsafe.Add(a, uint32(u+i)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	x = i + 4
	if s<<2 != x {
		i = x
		goto j
	}
	if L == 0 {
		goto b
	}
	Fn12725(m, u)
	a = m.M
b:
	m.G0 = d + 16
e:
	m.T0[l1].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch O {
	case 0:
		E = y
		goto k
	default:
	case 2:
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if P != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 0 {
		goto n
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	A = R + 88
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	if e == Q {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	E = 0
k:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = aa + -1
	m.G0 = b + 48
	return E
d:
	ab = m.G0
	n = ab - 16
	m.G0 = n
	if g != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(N)
	goto b
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = b + 8
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11430(m, f, y, V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if W != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D != 0 {
		goto q
	}
	Fn4105(m, l)
	a = m.M
r:
	goto a
m:
	U = m.G0
	c = U - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	S = *(*int32)(unsafe.Add(a, uint32(k+4)))
	T = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, z, S, T)
	a = m.M
	goto a
p:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	X = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, D, X, Y)
	a = m.M
	goto r
o:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, b, g, G, H, I, J, d, h, o, K, p, q, r, s, t int32
	var u, L, i, j, v, w, x, N, O, y, P, Q, k, z, R, S int32
	var A, e, B, C, T, U, V, c, f, W, X, l, D, Y, Z, E int32
	var aa, ab, ac, n int32
	_, _ = K, aa
	F = m.G0
	b = F - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[151]))
	if g <= -1 {
		goto d
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[151])) = g + 1
	H = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if H == G {
		goto e
	}
	I = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	h = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if h == 1 {
		goto f
	}
	o = h
g:
	*(*uint8)(unsafe.Add(a, _consts[152])) = uint8(o)
	if h != 1 {
		goto b
	}
	K = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(p)
	if p == q {
		goto h
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[154]))
	if s == r {
		goto i
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[155]))
	L = *(*int32)(unsafe.Add(a, _consts[156]))
	*(*int64)(unsafe.Add(a, _consts[156])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[154])) = t
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(t)
	i = r
j:
	j = *(*int32)(unsafe.Add(a, uint32(u+i)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	x = i + 4
	if s<<2 != x {
		i = x
		goto j
	}
	if L == 0 {
		goto b
	}
	Fn12725(m, u)
	a = m.M
b:
	m.G0 = d + 16
e:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.T0[O].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch P {
	case 0:
		E = y
		goto k
	default:
	case 2:
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if Q != 1 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	z = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if z != 0 {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	A = S + 88
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	if e == R {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	E = 0
k:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[151]))
	*(*int32)(unsafe.Add(a, _consts[151])) = ab + -1
	m.G0 = b + 48
	return E
d:
	ac = m.G0
	n = ac - 16
	m.G0 = n
	if g != -1 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, n+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = I
	goto g
i:
	N = 0
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(N)
	goto b
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = b + 8
	W = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn11430(m, f, y, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if X != 1 {
		goto p
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+24))
	D = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if D != 0 {
		goto q
	}
	Fn4105(m, l)
	a = m.M
r:
	goto a
m:
	V = m.G0
	c = V - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19764452
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8594(m, 16780778, c+8, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	T = *(*int32)(unsafe.Add(a, uint32(k+4)))
	U = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8567(m, z, T, U)
	a = m.M
	goto a
p:
	Fn8568(m, 19764452, 60, 19764512)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	Fn8567(m, D, Y, Z)
	a = m.M
	goto r
o:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11478(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, e, h, l, n, f, g, o, p, i, q, r, s, d, t int32
	var u, v, c int32
	var w, x, j int64
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(b+12)
	l = Fn8682(m, b+20, 19766200, 16779742, b+32)
	a = m.M
	if l != 0 {
		v = m.G0
		c = v - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19765504
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		j = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(j)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(j)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+16, 20089916)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+20))
		f = *(*int32)(unsafe.Add(a, uint32(b)+24))
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if -1 < g {
			if f == 0 {
				if g != 0 {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[1]))
					Fn4116(m, s, 16907861)
					a = m.M
					d = r
				} else {
					d = 20275416
				}
			} else {
				i = 0
				q = Fn3050(m, f, g, 1, i, i)
				a = m.M
				d = q
			}
		} else {
			o = 0
			p = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4116(m, p, 16907809)
			a = m.M
			d = o
		}
		if d == 0 {
			Fn8544(m, 19763332)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if n == 0 {
			} else {
				Fn12726(m, f)
				a = m.M
			}
			t = *(*int32)(unsafe.Add(a, uint32(b)))
			if t == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+4))
				Fn12726(m, u)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			*(*int32)(unsafe.Add(a, uint32(l0))) = e
			m.G0 = b + 48
			return
		}
	}
}
func Fn11494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn11492(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn11549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, g, f, i, p, j, k, q, l, h, r, c, s, d, t int32
	var u, e, v, w int32
	var n int64
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	g = l2 & 134217727
	f = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(f) <= uint32(g) {
		goto a
	}
	i = -1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	j = int32(int64(i<<(uint(p)%32)) ^ int64(i))
	if g&j != 0 {
		goto a
	}
	k = l4 & 134217727
	if uint32(f) <= uint32(k) {
		goto b
	}
	if k&j != 0 {
		goto b
	}
	if l3&1 == 0 {
		goto c
	}
	l = int32(uint32(l3) >> 16)
d:
	h = l + g
	if uint32(h) < uint32(f) {
		goto e
	}
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	n = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = n | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19771100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(w+h<<2))) = l4
	m.G0 = b + 16
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(b+4)
	u = m.G0
	e = u - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 16780105
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19771084
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4958))<<32 | base.I64_extend_i32_u(b)
	s = m.G0
	d = s - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16780125
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19771068
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l3)>>8)&255)+352)))
	l = q
	goto d
}
func Fn11556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777466, 10)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn8815(m, l1, 20090315, 2)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn8815(m, b+16, 20090315, 2)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, O, E, P, F, p, Q, R, bJ, bK, bL, q, r, s, ay, az int32
	var c, d, aA, aB, S, aC, aD, T, aE, e, aF, aG, U, aH, aI, aJ int32
	var aK, V, aL, aM, aN, G, H, t, W, X, bM, bN, bO, u, v, w int32
	var aO, aP, f, g, aQ, aR, Y, aS, aT, Z, aU, h, aV, aW, aa, aX int32
	var aY, aZ, a0, ab, a1, a2, a3, I, J, x, ac, ad, bP, bQ, bR, y int32
	var z, A, a4, a5, i, j, a6, a7, ae, a8, a9, af, ba, k, bb, bc int32
	var ag, bd, be, bf, bg, ah, bh, bi, bj, B, C, D, bk, bl, l, n int32
	var ai, aj, ak, al, bm, bn, bo, bp, bq, K, am, br, bs, an, bt, o int32
	var ao, ap, aq, ar, bu, bv, bw, bx, by, L, as, bz, bA, at, au, av int32
	var aw, bB, bC, bD, bE, bF, N, ax, bG, bH, bI int32
	if uint32(l3) < 8 {
		B = l0
		C = l1
		D = l2
		goto d
	}
	b = int32(uint32(l3) >> 3)
	O = b << 6
	E = l0 + O
	P = b * 112
	F = l0 + P
	if uint32(b) < 8 {
		q = l0
		r = E
		s = F
		goto e
	}
	p = int32(uint32(b) >> 3)
	Q = p << 6
	R = p * 112
	bJ = Fn11564(m, l0, l0+Q, l0+R, p)
	a = m.M
	bK = Fn11564(m, E, E+Q, E+R, p)
	a = m.M
	bL = Fn11564(m, F, F+Q, F+R, p)
	a = m.M
	q = bJ
	r = bK
	s = bL
e:
	ay = *(*int32)(unsafe.Add(a, uint32(q)+4))
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+8))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(c) < uint32(d) {
		goto f
	}
	aA = d
g:
	aB = Fn12675(m, ay, az, aA)
	a = m.M
	if aB != 0 {
		goto h
	}
	S = c - d
i:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	if S != 0 {
		goto j
	}
	T = base.B2i32(uint32(aC) < uint32(aD))
k:
	aE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	e = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(c) < uint32(e) {
		goto l
	}
	aF = e
m:
	aG = Fn12675(m, ay, aE, aF)
	a = m.M
	if aG != 0 {
		goto n
	}
	U = c - e
o:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	if U != 0 {
		goto p
	}
	aI = base.B2i32(uint32(aC) < uint32(aH))
q:
	if T != aI {
		aN = q
		goto r
	}
	if uint32(d) < uint32(e) {
		goto s
	}
	aJ = e
t:
	aK = Fn12675(m, az, aE, aJ)
	a = m.M
	if aK != 0 {
		goto u
	}
	V = d - e
v:
	if V != 0 {
		goto w
	}
	aL = base.B2i32(uint32(aD) < uint32(aH))
x:
	if T^aL != 0 {
		goto y
	}
	aM = r
z:
	aN = aM
r:
	G = l1 + O
	H = l1 + P
	if uint32(b) < 8 {
		u = l1
		v = G
		w = H
		goto A
	}
	t = int32(uint32(b) >> 3)
	W = t << 6
	X = t * 112
	bM = Fn11564(m, l1, l1+W, l1+X, t)
	a = m.M
	bN = Fn11564(m, G, G+W, G+X, t)
	a = m.M
	bO = Fn11564(m, H, H+W, H+X, t)
	a = m.M
	u = bM
	v = bN
	w = bO
A:
	aO = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int32)(unsafe.Add(a, uint32(u)+8))
	g = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(f) < uint32(g) {
		goto B
	}
	aQ = g
C:
	aR = Fn12675(m, aO, aP, aQ)
	a = m.M
	if aR != 0 {
		goto D
	}
	Y = f - g
E:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	if Y != 0 {
		goto F
	}
	Z = base.B2i32(uint32(aS) < uint32(aT))
G:
	aU = *(*int32)(unsafe.Add(a, uint32(w)+4))
	h = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if uint32(f) < uint32(h) {
		goto H
	}
	aV = h
I:
	aW = Fn12675(m, aO, aU, aV)
	a = m.M
	if aW != 0 {
		goto J
	}
	aa = f - h
K:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	if aa != 0 {
		goto L
	}
	aY = base.B2i32(uint32(aS) < uint32(aX))
M:
	if Z != aY {
		a3 = u
		goto N
	}
	if uint32(g) < uint32(h) {
		goto O
	}
	aZ = h
P:
	a0 = Fn12675(m, aP, aU, aZ)
	a = m.M
	if a0 != 0 {
		goto Q
	}
	ab = g - h
R:
	if ab != 0 {
		goto S
	}
	a1 = base.B2i32(uint32(aT) < uint32(aX))
T:
	if Z^a1 != 0 {
		goto U
	}
	a2 = v
V:
	a3 = a2
N:
	I = l2 + O
	J = l2 + P
	if uint32(b) < 8 {
		y = l2
		z = I
		A = J
		goto W
	}
	x = int32(uint32(b) >> 3)
	ac = x << 6
	ad = x * 112
	bP = Fn11564(m, l2, l2+ac, l2+ad, x)
	a = m.M
	bQ = Fn11564(m, I, I+ac, I+ad, x)
	a = m.M
	bR = Fn11564(m, J, J+ac, J+ad, x)
	a = m.M
	y = bP
	z = bQ
	A = bR
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	i = *(*int32)(unsafe.Add(a, uint32(y)+8))
	j = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if uint32(i) < uint32(j) {
		goto X
	}
	a6 = j
Y:
	a7 = Fn12675(m, a4, a5, a6)
	a = m.M
	if a7 != 0 {
		goto Z
	}
	ae = i - j
aa:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+12)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	if ae != 0 {
		goto ab
	}
	af = base.B2i32(uint32(a8) < uint32(a9))
ac:
	ba = *(*int32)(unsafe.Add(a, uint32(A)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uint32(i) < uint32(k) {
		goto ad
	}
	bb = k
ae:
	bc = Fn12675(m, a4, ba, bb)
	a = m.M
	if bc != 0 {
		goto af
	}
	ag = i - k
ag:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if ag != 0 {
		goto ah
	}
	be = base.B2i32(uint32(a8) < uint32(bd))
ai:
	if af != be {
		bj = y
		goto aj
	}
	if uint32(j) < uint32(k) {
		goto ak
	}
	bf = k
al:
	bg = Fn12675(m, a5, ba, bf)
	a = m.M
	if bg != 0 {
		goto am
	}
	ah = j - k
an:
	if ah != 0 {
		goto ao
	}
	bh = base.B2i32(uint32(a9) < uint32(bd))
ap:
	if af^bh != 0 {
		goto aq
	}
	bi = z
ar:
	bj = bi
aj:
	B = aN
	C = a3
	D = bj
d:
	bk = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if uint32(l) < uint32(n) {
		goto as
	}
	ai = n
at:
	aj = 0
	if ai == aj {
		K = aj
		goto a
	}
	ak = bk
	al = bl
	bm = ai
au:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if bn != bo {
		goto av
	}
	bp = 1
	bq = bm + -1
	if bq != 0 {
		ak = ak + bp
		al = al + bp
		bm = bq
		goto au
	}
	K = aj
a:
	if K != 0 {
		goto aw
	}
	am = l - n
ax:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(C)+12)))
	if am != 0 {
		goto ay
	}
	an = base.B2i32(uint32(br) < uint32(bs))
az:
	bt = *(*int32)(unsafe.Add(a, uint32(D)+4))
	o = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if uint32(l) < uint32(o) {
		goto aA
	}
	ao = o
aB:
	ap = 0
	if ao == ap {
		L = ap
		goto b
	}
	aq = bk
	ar = bt
	bu = ao
aC:
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if bv != bw {
		goto aD
	}
	bx = 1
	by = bu + -1
	if by != 0 {
		aq = aq + bx
		ar = ar + bx
		bu = by
		goto aC
	}
	L = ap
b:
	if L != 0 {
		goto aE
	}
	as = l - o
aF:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if as != 0 {
		goto aG
	}
	bA = base.B2i32(uint32(br) < uint32(bz))
aH:
	if an != bA {
		bI = B
		goto aI
	}
	if uint32(n) < uint32(o) {
		goto aJ
	}
	at = o
aK:
	au = 0
	if at == au {
		N = au
		goto c
	}
	av = bl
	aw = bt
	bB = at
aL:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if bC != bD {
		goto aM
	}
	bE = 1
	bF = bB + -1
	if bF != 0 {
		av = av + bE
		aw = aw + bE
		bB = bF
		goto aL
	}
	N = au
c:
	if N != 0 {
		goto aN
	}
	ax = n - o
aO:
	if ax != 0 {
		goto aP
	}
	bG = base.B2i32(uint32(bs) < uint32(bz))
aQ:
	if an^bG != 0 {
		goto aR
	}
	bH = C
aS:
	bI = bH
aI:
	return bI
f:
	aA = c
	goto g
h:
	S = aB
	goto i
j:
	T = base.B2i32(S < 0)
	goto k
l:
	aF = c
	goto m
n:
	U = aG
	goto o
p:
	aI = base.B2i32(U < 0)
	goto q
s:
	aJ = d
	goto t
u:
	V = aK
	goto v
w:
	aL = base.B2i32(V < 0)
	goto x
y:
	aM = s
	goto z
B:
	aQ = f
	goto C
D:
	Y = aR
	goto E
F:
	Z = base.B2i32(Y < 0)
	goto G
H:
	aV = f
	goto I
J:
	aa = aW
	goto K
L:
	aY = base.B2i32(aa < 0)
	goto M
O:
	aZ = g
	goto P
Q:
	ab = a0
	goto R
S:
	a1 = base.B2i32(ab < 0)
	goto T
U:
	a2 = w
	goto V
X:
	a6 = i
	goto Y
Z:
	ae = a7
	goto aa
ab:
	af = base.B2i32(ae < 0)
	goto ac
ad:
	bb = i
	goto ae
af:
	ag = bc
	goto ag
ah:
	be = base.B2i32(ag < 0)
	goto ai
ak:
	bf = j
	goto al
am:
	ah = bg
	goto an
ao:
	bh = base.B2i32(ah < 0)
	goto ap
aq:
	bi = A
	goto ar
as:
	ai = l
	goto at
av:
	K = bn - bo
	goto a
aw:
	am = K
	goto ax
ay:
	an = base.B2i32(am < 0)
	goto az
aA:
	ao = l
	goto aB
aD:
	L = bv - bw
	goto b
aE:
	as = L
	goto aF
aG:
	bA = base.B2i32(as < 0)
	goto aH
aJ:
	at = n
	goto aK
aM:
	N = bC - bD
	goto c
aN:
	ax = N
	goto aO
aP:
	bG = base.B2i32(ax < 0)
	goto aQ
aR:
	bH = D
	goto aS
}
func Fn11629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, h, i, e, A, f, r, B, c, j, s, k, t, C, u int32
	var l, n, D, E, F, G, H, I, o, v, w, x, g, J, p, K int32
	var L, y, N, b int32
	var z int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	h = int32(uint32(d) >> (uint(q) % 32))
	if 2097152 < uint32(h) {
		goto a
	}
	i = q & 31
	e = int32(1) << (uint(i) % 32)
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(A-d) < uint32(e) {
		goto b
	}
	o = d
	v = i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = int32(8) << (uint(i) % 32)
	if x == 0 {
		goto d
	}
	base.MemoryFill(m, w+o<<3, int32(0), x)
d:
	g = int32(int64(o) + int64(e))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	J = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	p = int32(int64(h<<(uint(v)%32)) + int64(J))
	if uint32(g) <= uint32(p) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(w+p<<3))) = -4398046511104
	K = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if K != 1 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if !(uint32(L<<2+g<<3) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(l0))) = 45
		return
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	return
e:
	N = m.G0
	b = N - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	z = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19768596)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0))) = 42
	return
b:
	f = l1 + 12
	r = 8
	B = m.G0
	c = B - 16
	m.G0 = c
	j = int32(int64(e) + int64(d))
	if uint32(e) <= uint32(j) {
		goto g
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = I
	v = H & 31
	goto c
g:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	C = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto i
	}
	l = j
j:
	if uint32(l) < uint32(k) {
		goto k
	}
	n = l
l:
	Fn11529(m, c+k, t, C, n, r, r)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 1 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = u
	goto j
k:
	n = k
	goto l
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = G
	m.G0 = c + 16
	goto h
}
func Fn11682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, A, V, q, W, B, r, C, X, c, D, E, e, n, s, F int32
	var t, u, Y, f, G, Z, aa, ab, v, H, ac, I, o, g, J, K int32
	var ad, ae, af, L, N, ag, ah, b, h, ai, O, w, aj, P, ak, i int32
	var j, p, k, Q, R, al, am, l, x, y, S, an, T, z int32
	var U int64
	if uint32(l1) <= uint32(l2) {
		goto i
	}
	d = l0 + l2*28
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == 5 {
		goto k
	}
	switch A + -2 {
	case 0:
		D = d
		goto d
	default:
	case 2:
		goto l
	}
e:
	return 0
b:
	return z
d:
	E = 4
	e = D + E
	n = l3
	s = l4 << (uint(E) % 32)
m:
	if s == 0 {
		goto n
	}
	F = 16
	t = *(*int32)(unsafe.Add(a, uint32(n+4)))
	u = *(*int32)(unsafe.Add(a, uint32(n+8)))
	Y = m.G0
	f = Y - F
	m.G0 = f
	G = 1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if Z != G {
		goto o
	}
	if u == 0 {
		l = G
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = t
p:
	H = v + 1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	I = ac & 255
	o = aa << 1
	g = ab
f:
	if o == 0 {
		goto q
	}
	J = o + -2
	K = g + 2
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32(I) < uint32(ad) {
		o = J
		g = K
		goto f
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	if uint32(ae&255) < uint32(I) {
		o = J
		g = K
		goto f
	}
g:
	l = 0
a:
	m.G0 = f + 16
	if l != 0 {
		n = n + F
		s = s + -16
		goto m
	}
	goto e
i:
	X = m.G0
	c = X - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	U = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19773976)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = 0
	W = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if W == q {
		z = q
		goto b
	}
	B = d + 12
r:
	r = *(*int32)(unsafe.Add(a, uint32(B)))
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	if C == 5 {
		goto s
	}
	if C != 2 {
		z = q
		goto b
	}
	D = r
	goto d
k:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	d = V
	goto j
s:
	B = r + 4
	goto r
n:
	x = l0
	y = l2
	S = l1 * 28
t:
	if y == 0 {
		goto u
	}
	an = Fn11825(m, x, e)
	a = m.M
	if an == 0 {
		goto e
	}
u:
	T = S + -28
	if T != 0 {
		x = x + 28
		y = y + -1
		S = T
		goto t
	}
	z = 1
	goto b
o:
	Fn8838(m, f+4, t, u)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if af != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if L != 0 {
		goto v
	}
	l = 1
	goto a
q:
	if H == t+u {
		l = 1
		goto a
	}
	v = H
	goto p
v:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = N
w:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if h <= -1 {
		goto x
	}
	i = b + 1
	j = h & 255
c:
	p = ah << 3
	k = ag
h:
	if p == 0 {
		goto y
	}
	Q = p + -8
	R = k + 8
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(j) < uint32(al) {
		p = Q
		k = R
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if uint32(am) < uint32(j) {
		p = Q
		k = R
		goto h
	}
	goto g
x:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	O = ai & 63
	w = h & 31
	if !(4294967263 < uint32(h)) {
		i = b + 2
		j = w<<6 | O
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	P = O<<6 | aj&63
	if !(4294967280 <= uint32(h)) {
		i = b + 3
		j = P | w<<12
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	i = b + 4
	j = P<<6 | ak&63 | w<<18&1835008
	goto c
y:
	if i == N+L {
		l = 1
		goto a
	}
	b = i
	goto w
}
func Fn11690(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, h, i, d, j, e, l, n, f, o, p, q, g, r, s int32
	var t, c int32
	var u int64
	k = m.G0
	b = k - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776623, 10)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = Fn11733(m, h, l1)
	a = m.M
	if p == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = t
	goto a
c:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	r = Fn11733(m, h, b+16)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9216(m, b, 19630309, 2)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19776633, 16)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn8815(m, l1, 20090315, 2)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn8815(m, b+16, 20090315, 2)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11762(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, h, i, d, j, e, l, n, f, o, p, q, g, r, s int32
	var t, c int32
	var u int64
	k = m.G0
	b = k - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777076, 3)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	f = 1
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	p = Fn11763(m, h, l1)
	a = m.M
	if p == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = t
	goto a
c:
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	r = Fn11763(m, h, b+16)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn9216(m, b, 19630309, 2)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11764(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778588, 9)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn8815(m, l1, 20090315, 2)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn8815(m, b+16, 20090315, 2)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19778158, 7)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn11771(m, l0, l1)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn11771(m, l0, b+16)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, g, o, p, q, r, s, t, c, d, u, h, v, w int32
	var i, j, k, x, l int32
	var e int64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(int64(uint64(e) >> 10))
	if f != 0 {
		goto c
	}
	g = base.I32_wrap_i64(e) & 1023
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = o
	j = p
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4982))<<32 | base.I64_extend_i32_u(b+4)
	x = Fn8682(m, i, j, 16780778, b+8)
	a = m.M
	if x == 0 {
		goto a
	}
b:
	l = 1
f:
	m.G0 = b + 16
	return l
a:
	l = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4981))<<32 | base.I64_extend_i32_u(b+4)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = Fn8682(m, c, d, 16780778, b+8)
	a = m.M
	if u != 0 {
		goto b
	}
	h = base.I32_wrap_i64(e) & 1023
	if h == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, c, 20105580, 1)
	a = m.M
	if w != 0 {
		goto b
	}
	i = c
	j = d
	k = h
	goto e
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19777106, 3)
	a = m.M
	if t != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn11833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775278, 10)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn11834(m, l0, l1)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn11834(m, l0, b+16)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775763, 7)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn11836(m, l0, l1)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn11836(m, l0, b+16)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn11967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, p, q, b, d, k, e, l, f, n, g, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+j<<3+-4)))
	b = q
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn12723(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn11974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, f, g, h, t, u, v, w, i, j, x, c, y, z, A int32
	var B, k, l, C, d, D, n, o, p, q, r, e int32
	s = m.G0
	b = s - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(g) < uint32(f) {
		e = 0
		goto a
	}
	h = l1 + 4
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11831(m, b+4, h, u, v, f, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) <= uint32(j) {
		n = j
		o = i
		goto b
	}
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19767312
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
b:
	p = 1
	if l5 == 0 {
		e = p
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = o + q
	if l5 == q {
		e = p
		goto a
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n + r
	e = r
	goto a
c:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11830(m, b+4, h, z, A, f, g)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B != 0 {
		goto e
	}
	e = 0
	goto a
d:
	e = 0
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) <= uint32(l) {
		n = l
		o = k
		goto b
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
}
func Fn11990(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, p, q, b, d, k, e, l, f, n, g, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+j<<3+-4)))
	b = q
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn12723(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn12000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, p, q, b, d, k, e, l, f, n, g, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+400))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+j<<3+-4)))
	b = q
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn12723(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn12006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var x, c, h, f, y, i, z, j, A, b, B, k, C, D, l, E int32
	var F, n, o, G, d, H, I, J, K, p, q, L, e, N, r, s int32
	var t, u, v, g int32
	var w int64
	x = m.G0
	c = x - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(h) {
		g = 0
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if y == 0 {
		goto d
	}
	i = c + 4
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	A = m.G0
	b = A - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if uint32(j) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(h) {
		goto b
	}
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn11010(m, b+28, l1+48, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 2 {
		goto e
	}
	if k != 1 {
		l = 0
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	D = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = C
	l = 1
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	m.G0 = b + 48
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(n) <= uint32(o) {
		r = o
		s = n
		goto c
	}
	G = m.G0
	d = G - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19767312
	H = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11145(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
c:
	t = 1
	if l5 == 0 {
		g = t
		goto a
	}
	u = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = s + u
	if l5 == u {
		g = t
		goto a
	}
	v = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = r + v
	g = v
	goto a
d:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11847(m, c+4, l1, I, J, h, f)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K != 0 {
		goto h
	}
	g = 0
	goto a
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E
	Fn8600(m, 19776722, 34, b+44, 19767144, 19776756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	w = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(w)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(w)%64) | base.I64_extend_i32_u(b+28)
	Fn8594(m, 16778523, b+8, 19766472)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(p) <= uint32(q) {
		r = q
		s = p
		goto c
	}
	L = m.G0
	e = L - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, p, q, b, d, k, e, l, f, n, g, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+j<<3+-4)))
	b = q
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn12723(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, d, e, h, q, r, s, t, f, u, v, i, w, x, y, j int32
	var k, z, b, A, l, n, g, o, c int32
	p = m.G0
	d = p - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(e) {
		c = 0
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	if q == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(r) <= uint32(e) {
		c = 0
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(t+e))))
	if s == f {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if u&255 == f {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if v&255 != f {
		c = 0
		goto a
	}
b:
	l = e + 1
	n = e
d:
	if l5 != 0 {
		goto e
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = d + 16
	return
c:
	i = 4
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11867(m, d+i, l1+i, w, x, e, h)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y == 0 {
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(j) <= uint32(k) {
		l = k
		n = j
		goto d
	}
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19767312
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = n + g
	if l5 == g {
		c = g
		goto a
	}
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = l + o
	c = o
	goto a
}
func Fn12030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ae, e, b, c, af, ag, ah, ai, v, aj, w, x, r, y, z, A int32
	var i, p, q, f, s, B, j, C, D, E, F, G, H, I, J, K int32
	var t, L, N, k, O, P, Q, R, S, u, l, n, T, U, V, o int32
	var W, X, g, Y, Z, h, aa, ak, ab, ac, ad, al, d, am int32
	ae = m.G0
	e = ae - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ag) <= uint32(b) {
		goto e
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ai+b))))
	if ah == v {
		goto j
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aj&255 != v {
		goto e
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + w
d:
	m.G0 = e + 16
	return
k:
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
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
i:
	x = 4
	r = e + x
	y = l1 + x
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(A) < uint32(c) {
		goto f
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(y)+1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	f = z + b
	s = c - b
	if 3 < uint32(s) {
		goto l
	}
	B = s
	j = f
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if q == C {
		g = j
		goto a
	}
	if p == C {
		g = j
		goto a
	}
	D = B + -1
	if D != 0 {
		B = D
		j = j + 1
		goto m
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	aa = 0
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak == aa {
		ad = aa
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(ac) < uint32(ab) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ab
	ad = 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ad
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto d
a:
	Y = g - f + b
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = Y
	Z = 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = Y + Z
	h = Z
	goto b
g:
	V = s
	o = f
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if q == W {
		g = o
		goto a
	}
	if p == W {
		g = o
		goto a
	}
	X = V + -1
	if X != 0 {
		V = X
		o = o + 1
		goto o
	}
	h = i
	goto b
c:
	if uint32(t) <= uint32(l) {
		h = i
		goto b
	}
	n = l
p:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if q == T {
		g = n
		goto a
	}
	if p == T {
		g = n
		goto a
	}
	U = n + 1
	if U != t {
		n = U
		goto p
	}
	h = i
	goto b
f:
	Fn8618(m, b, c, A, 19775728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	F = q * 16843009
	G = E ^ F
	H = -2139062144
	if (16843008-G|G)&H != H {
		goto g
	}
	I = p * 16843009
	J = E ^ I
	K = -2139062144
	if (16843008-J|J)&K != K {
		goto g
	}
	t = z + c
	L = 4 - f&3
	N = f + L
	if c+-4 < L+b {
		l = N
		goto c
	}
	k = N
q:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	P = O ^ F
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		l = k
		goto c
	}
	R = O ^ I
	S = -2139062144
	if (16843008-R|R)&S != S {
		l = k
		goto c
	}
	u = k + 4
	if uint32(u) <= uint32(t+-4) {
		k = u
		goto q
	}
	l = u
	goto c
}
func Fn12039(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, p, q, b, d, k, e, l, f, n, g, o int32
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	if i < h {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if j == 0 {
		b = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(p+j<<3+-4)))
	b = q
c:
	if 1073741823 < uint32(b) {
		goto a
	}
	d = b << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
	l = 0
e:
	if uint32(b) < 2 {
		goto f
	}
	f = d + -4
	if f == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), f)
g:
	n = f + e
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
i:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+724)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+616)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = g
	o = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+200)) = o
	return
j:
	Fn8571(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8594(m, 19759052, 35, 19624024)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = Fn12723(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	l = b
	goto e
f:
	if b == 0 {
		goto i
	}
	n = e
	goto h
}
func Fn12070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn12063(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn12096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, q, f, r, s, t, g, h, i int32
	var c, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 15
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 20090297, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(q)
	f = 5017
	r = Fn8678(m, b+4, 19781608, 5, b+14, f)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	t = Fn8678(m, r, 19781613, 3, b+e, f)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, 19774971, 1)
				a = m.M
				d = C
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19630533, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, f, g, h, b, e, c, d int32
	var k, l, n, o, p int64
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	if i != -1 {
		goto c
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	switch j {
	default:
	case 1:
		goto d
	case 2:
		goto e
	}
	if l2 != 0 {
		goto f
	}
	c = 1
	d = 3
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = n
	return
g:
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = p
	return
b:
	if l2 == 0 {
		c = b
		d = e
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
	d = e
	goto a
e:
	if l2 != 0 {
		goto h
	}
	c = 1
	d = 5
	goto a
d:
	if l2 != 0 {
		goto i
	}
	c = 1
	d = 4
	goto a
f:
	f = Fn12723(m, l2)
	a = m.M
	if f != 0 {
		b = f
		e = 3
		goto b
	}
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	g = Fn12723(m, l2)
	a = m.M
	if g != 0 {
		b = g
		e = 4
		goto b
	}
	Fn8571(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = Fn12723(m, l2)
	a = m.M
	if h == 0 {
		goto g
	}
	b = h
	e = 5
	goto b
}
func Fn12133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, h, d, i, e, k, l, f, n, o, p, g, q, r, s int32
	var c int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 20088928, 16)
	a = m.M
	if k != 0 {
		c = h
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	f = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630311, f)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
	o = Fn8815(m, l1, 20090315, 2)
	a = m.M
	if o == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19775928, 1)
	a = m.M
	c = s
	goto a
c:
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19630312, 2)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 19630584
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	q = Fn8815(m, b+16, 20090315, 2)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = Fn9216(m, b, 19630309, 2)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn12168(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var am, g, o, F, an, c, ao, x, p, ap, S, G, aq, T, ar, y int32
	var z, b, as, h, q, H, at, A, r, au, U, I, av, V, aw, i int32
	var W, B, X, Y, ax, ay, j, s, J, az, d, aA, C, t, aB, Z int32
	var K, aC, aa, aD, u, ab, aE, aF, k, v, L, aG, e, aH, D, w int32
	var aI, ac, N, aJ, ad, aK, E, l, ae, n, af, O, aL, ag, ah, ai int32
	var P, aj, Q, f, R, aM, aN, aO, ak, aP, al int32
	var aQ int64
	am = m.G0
	g = am - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(an)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(o) {
		goto m
	}
	if c == o {
		goto b
	}
n:
	Fn8634(m, F, o, c, o, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(z)+80))
	as = m.G0
	h = as - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(q) {
		goto p
	}
	if b == q {
		goto c
	}
q:
	Fn8634(m, H, q, b, q, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if y != 92 {
		goto o
	}
	Fn11570(m, l0, l1)
	a = m.M
	return
b:
	if c == o {
		goto s
	}
	x = F + c
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if p <= -1 {
		goto t
	}
	y = p & 255
d:
	m.G0 = g + 16
	goto r
m:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(F+c))))
	if ao < -64 {
		goto n
	}
	goto b
u:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	y = T<<6 | ar&63 | G<<18&1835008
	goto d
s:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(g+4)
	Fn8594(m, 16778016, g+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	S = ap & 63
	G = p & 31
	if !(4294967263 < uint32(p)) {
		y = G<<6 | S
		goto d
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	T = S<<6 | aq&63
	if 4294967280 <= uint32(p) {
		goto u
	}
	y = T | G<<12
	goto d
e:
	X = B + b
	if uint32(X) < uint32(B) {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+88))
	if Y == -1 {
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(z)+84))
	ay = m.G0
	j = ay - 16
	m.G0 = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(az)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	if d == 0 {
		goto f
	}
	if uint32(d) < uint32(s) {
		goto x
	}
	if d == s {
		goto f
	}
y:
	Fn8634(m, J, s, d, s, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 2048 <= uint32(i) {
		goto A
	}
	B = 2
	goto e
B:
	if 128 <= uint32(i) {
		goto z
	}
	B = 1
	goto e
c:
	if b == q {
		goto C
	}
	A = H + b
	r = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if r <= -1 {
		goto D
	}
	i = r & 255
g:
	m.G0 = h + 16
	goto B
p:
	at = int32(*(*int8)(unsafe.Add(a, uint32(H+b))))
	if at < -64 {
		goto q
	}
	goto c
E:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	i = V<<6 | aw&63 | I<<18&1835008
	goto g
C:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(h+4)
	Fn8594(m, 16778016, h+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	U = au & 63
	I = r & 31
	if !(4294967263 < uint32(r)) {
		i = I<<6 | U
		goto g
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	V = U<<6 | av&63
	if 4294967280 <= uint32(r) {
		goto E
	}
	i = V | I<<12
	goto g
A:
	if uint32(i) < 65536 {
		goto F
	}
	W = 4
G:
	B = W
	goto e
F:
	W = 3
	goto G
w:
	Fn8672(m, 19631636, 43, 19780144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8672(m, 19631636, 43, 19780160)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ab = z + 80
	aE = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aE
	aQ = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = aQ
	aF = m.G0
	k = aF - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aG)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(v) {
		goto I
	}
	if e == v {
		goto h
	}
J:
	Fn8634(m, L, v, e, v, 19779940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == s {
		goto K
	}
	C = J + d
	t = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if t <= -1 {
		goto L
	}
	u = t & 255
i:
	m.G0 = j + 16
	goto H
x:
	aA = int32(*(*int8)(unsafe.Add(a, uint32(J+d))))
	if aA < -64 {
		goto y
	}
	goto f
M:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	u = aa<<6 | aD&63 | K<<18&1835008
	goto i
K:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(j+4)
	Fn8594(m, 16778016, j+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	Z = aB & 63
	K = t & 31
	if !(4294967263 < uint32(t)) {
		u = K<<6 | Z
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	aa = Z<<6 | aC&63
	if 4294967280 <= uint32(t) {
		goto M
	}
	u = aa | K<<12
	goto i
N:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ae == n {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)+88))
	O = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aL = Fn11568(m, l1)
	a = m.M
	if aL != 10 {
		goto O
	}
	if O == -1 {
		goto P
	}
	ag = 1
	ah = ag
	ai = O + ag
Q:
	P = Fn11568(m, l1)
	a = m.M
	if 128 <= uint32(P) {
		goto R
	}
	Q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = ai
	f = Q + ae
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto j
	}
	if uint32(f) < uint32(n) {
		goto S
	}
	if f == n {
		goto j
	}
T:
	Fn8634(m, R, n, f, n, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == v {
		goto U
	}
	D = L + e
	w = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if w <= -1 {
		goto V
	}
	E = w & 255
k:
	m.G0 = k + 16
	goto N
I:
	aH = int32(*(*int8)(unsafe.Add(a, uint32(L+e))))
	if aH < -64 {
		goto J
	}
	goto h
W:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	E = ad<<6 | aK&63 | N<<18&1835008
	goto k
U:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(k+4)
	Fn8594(m, 16778016, k+8, 19779956)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	ac = aI & 63
	N = w & 31
	if !(4294967263 < uint32(w)) {
		E = N<<6 | ac
		goto k
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ad = ac<<6 | aJ&63
	if 4294967280 <= uint32(w) {
		goto W
	}
	E = ad | N<<12
	goto k
X:
	aO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(aO)
	ak = 1
	aP = base.B2i32(u == 10)
	if u == 10 {
		goto Y
	}
	al = Y + ak
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ax + aP
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	return
a:
	goto X
P:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if af != -1 {
		ah = af + 1
		ai = O
		goto Q
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if !(2048 <= uint32(P)) {
		Q = 2
		goto l
	}
	if uint32(P) < 65536 {
		goto aa
	}
	aj = 4
ab:
	Q = aj
	goto l
aa:
	aj = 3
	goto ab
j:
	if f == n {
		goto a
	}
	aN = int32(*(*int8)(unsafe.Add(a, uint32(R+f))))
	if -1 < aN {
		goto a
	}
	goto a
S:
	aM = int32(*(*int8)(unsafe.Add(a, uint32(R+f))))
	if aM < -64 {
		goto T
	}
	goto j
Y:
	al = ak
	goto Z
}
func Fn12211(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, c, f, g, h, l, n, o, p, q, r, i, j, s, t int32
	var u, e, k int32
	a = l1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = l0 + d + 4
	if 127 < uint32(a) {
		goto b
	}
	if d != 6 {
		goto c
	}
b:
	f = 6 - d
	if 2047 < uint32(a) {
		goto d
	}
	if 1 < uint32(f) {
		goto e
	}
d:
	if 65535 < uint32(a) {
		goto f
	}
	if 2 < uint32(f) {
		goto g
	}
f:
	if uint32(f) <= 3 {
		k = 1
		goto h
	}
	g = 63
	h = 128
	l = a&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+3)) = uint8(l)
	n = int32(uint32(a)>>18) | 240
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(n)
	o = int32(uint32(a)>>6)&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(o)
	p = int32(uint32(a)>>12)&g | h
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(p)
	e = 4
a:
	*(*int32)(unsafe.Add(b, uint32(l0))) = e + d
	k = 0
h:
	return k
g:
	i = 63
	j = 128
	s = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(c)+2)) = uint8(s)
	t = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(t)
	u = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(u)
	e = 3
	goto a
e:
	q = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(c)+1)) = uint8(q)
	r = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(r)
	e = 2
	goto a
c:
	*(*uint8)(unsafe.Add(b, uint32(c))) = uint8(a)
	e = 1
	goto a
}
func Fn12303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, u, l, v, d, g, n, o, w, p, q, h, i int32
	var x, y, z, A, B, c, j, r, C, s, t, D, E, F int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(u-f) {
		goto c
	}
	l = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	n = 0
	Fn8633(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = B + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	r = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	C = r | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 8
	q = o << 1
	if uint32(g) < uint32(q) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(p) {
		goto l
	}
	i = h
m:
	Fn12274(m, d+4, o, w, i, l, l)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8633(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = q
	goto k
l:
	i = p
	goto m
n:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	s = int32(uint32(b) >> 12)
	t = r&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(t)
		D = s | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(D)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(t)
	E = s&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(E)
	F = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(F)
	goto a
}
func Fn12311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	case 6, 7, 8:
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
f:
	*(*int32)(unsafe.Add(a, _consts[117])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn12347(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto g
	}
	b = 0
	goto a
d:
	e = Fn12346(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[117])) = e
	goto b
c:
	b = 0
	goto a
h:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto i
	}
	if h == 0 {
		goto j
	}
	b = d | 335544320
	goto a
i:
	if h == 0 {
		goto k
	}
	b = d | 268435456
	goto a
j:
	b = d | 67108864
	goto a
k:
	b = d | 134217728
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[117])) = f
	goto b
}
