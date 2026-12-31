//go:build !arm64 && !amd64

package p52

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/h/p51"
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
	c = Fn5197(m, v, n)
	a = m.M
	if c != 0 {
		goto d
	}
	w = Fn4493(m)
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
	A = Fn4493(m)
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
		B = Fn4493(m)
		a = m.M
		b = 0
		goto a
	}
	i = h + 12
	d = Fn5197(m, z, i)
	a = m.M
	if d != 0 {
		goto m
	}
	C = Fn4493(m)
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
	C = Fn4493(m)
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
		D = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn5197(m, B, j)
	a = m.M
	if d != 0 {
		goto k
	}
	E = Fn4493(m)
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
func Fn108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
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
	D = Fn4493(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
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
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn5197(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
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
	D = Fn4493(m)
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
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn5197(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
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
func Fn112(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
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
	D = Fn4493(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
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
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn5197(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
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
	D = Fn4493(m)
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
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn5197(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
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
func Fn115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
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
	D = Fn4493(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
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
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn5197(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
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
	D = Fn4493(m)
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
		E = Fn4493(m)
		a = m.M
		c = 0
		goto a
	}
	j = i + 12
	d = Fn5197(m, C, j)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4493(m)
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
func Fn272(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, E, l, n, o, p, F, G, q, e, r int32
	var s, t, H, I, J, f, K, u, L, v, w, x, g, N, y, O int32
	var z, P, A, Q, B, R, C, c, D, S int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto f
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Fn277(m, l0)
	a = m.M
	if r == 0 {
		goto c
	}
	s = 12
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t != H {
		f = t
		goto g
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != s {
		v = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	v = u
i:
	w = v
j:
	if w == 0 {
		goto c
	}
	x = Fn278(m, l0)
	a = m.M
	if x == 0 {
		goto c
	}
	g = Fn121(m, l0, r, x)
	a = m.M
	if g == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N == 0 {
		c = g
		goto b
	}
k:
	y = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if z == y {
		A = y
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = P
l:
	if A == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	D = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = S + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, F, 16891482)
	a = m.M
	goto e
f:
	d = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(d) {
		p = 0
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		n = 1
		o = j
		goto n
	}
	Fn4007(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(d) <= uint32(l+k))
	o = l
n:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(d))
m:
	m.G0 = d
	if p == 0 {
		goto e
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		goto a
	}
	B = Fn277(m, l0)
	a = m.M
	if B != 0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	C = Fn278(m, l0)
	a = m.M
	if C != 0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto j
}
func Fn333(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, P, o, p, q, r, Q, R, s, t, e int32
	var u, S, T, U, f, V, v, W, w, x, y, z, X, Y, Z, g int32
	var aa, A, ab, B, C, ac, D, ad, E, ae, F, af, h, G, ag, ah int32
	var ai, i, aj, H, ak, I, J, al, am, K, an, L, ao, N, c, O int32
	var ap int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = Fn343(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != S {
		f = u
		goto h
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+f<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 17 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
j:
	x = w
k:
	if x == 0 {
		goto c
	}
	y = 12
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != X {
		g = z
		goto l
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab != y {
		B = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	B = A
n:
	C = B
o:
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
	D = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if E == D {
		F = D
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ae
p:
	if F == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Q, 16891482)
	a = m.M
	goto f
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if P != 0 {
		p = 1
		q = l
		goto r
	}
	Fn4007(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto f
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		goto a
	}
	h = Fn343(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != ag {
		i = G
		goto s
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 17 {
		I = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	I = H
u:
	J = I
v:
	if J == 0 {
		goto d
	}
	al = Fn68(m, 1, 5, l0, 11)
	a = m.M
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = h
		goto b
	}
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
w:
	if N == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto v
}
func Fn381(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, d, l, n, P, o, p, q, r, Q, R, s, t, e int32
	var u, S, T, U, f, V, v, W, w, x, y, z, X, Y, Z, g int32
	var aa, A, ab, B, C, ac, D, ad, E, ae, F, af, h, G, ag, ah int32
	var ai, i, aj, H, ak, I, J, al, am, K, an, L, ao, N, c, O int32
	var ap int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b != 0 {
		goto g
	}
	Fn5245(m, 16794901, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = Fn385(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if u != S {
		f = u
		goto h
	}
	T = Fn64(m, l0)
	a = m.M
	if T < 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = U
h:
	V = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(V+f<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	if W != 17 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
j:
	x = w
k:
	if x == 0 {
		goto c
	}
	y = 12
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	if z != X {
		g = z
		goto l
	}
	Y = Fn64(m, l0)
	a = m.M
	if Y < 0 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Z
l:
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(aa+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab != y {
		B = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	B = A
n:
	C = B
o:
	if C == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		c = e
		goto b
	}
	D = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if E == D {
		F = D
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = ae
p:
	if F == 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	O = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + -1
	return c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4467(m, Q, 16891482)
	a = m.M
	goto f
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if P != 0 {
		p = 1
		q = l
		goto r
	}
	Fn4007(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto f
	}
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		goto a
	}
	h = Fn385(m, l0)
	a = m.M
	if h == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if G != ag {
		i = G
		goto s
	}
	ah = Fn64(m, l0)
	a = m.M
	if ah < 0 {
		goto t
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = ai
s:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = *(*int32)(unsafe.Add(a, uint32(aj+i<<2)))
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if ak != 17 {
		I = 0
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	I = H
u:
	J = I
v:
	if J == 0 {
		goto d
	}
	al = Fn68(m, 1, 5, l0, 8)
	a = m.M
	if al == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if am == 0 {
		c = h
		goto b
	}
	K = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*int32)(unsafe.Add(a, uint32(an+88)))
	if L == K {
		N = K
		goto w
	}
	ao = *(*int32)(unsafe.Add(a, uint32(L+4)))
	N = ao
w:
	if N == 0 {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	x = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = 0
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	J = 0
	goto v
}
func Fn527(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, Z, f, c, j, y, z, q, k, r, A, B, g, C, D, E int32
	var F, G, b, s, H, aa, ab, I, ac, d, t, ad, J, u, ae, e int32
	var af, ag, ah, n, ai, K, L, N, O, aj, v, w, P, ak, o, Q int32
	var R, al, S, x, h, i, T, U, V, W, X, Y, l int32
	p = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	c = Fn3310(m, 16794920)
	a = m.M
	if c == p {
		b = p
		goto a
	}
	j = Fn3310(m, 16883302)
	a = m.M
	if j != 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		b = p
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	q = 0
	if z == q {
		G = q
		goto f
	}
	b = q
a:
	if b != 0 {
		goto m
	}
	l = -1
b:
	m.G0 = f + 16
	return l
m:
	s = -1
	H = Fn9540(m, l0)
	a = m.M
	if s < H {
		goto n
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ab, 16876201)
	a = m.M
	d = aa
o:
	if d != 0 {
		goto p
	}
	h = s
	i = 0
g:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto h
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto h
	}
	Fn2323(m, b)
	a = m.M
h:
	if d == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = W
	if W != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	if i == 0 {
		l = h
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		l = h
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		l = h
		goto b
	}
	Fn2323(m, i)
	a = m.M
	l = h
	goto b
f:
	Fn2323(m, c)
	a = m.M
	b = G
	goto a
l:
	k = Fn4799(m, c)
	a = m.M
	if k != 0 {
		goto q
	}
	g = 0
e:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto i
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		goto i
	}
	Fn2323(m, j)
	a = m.M
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		b = g
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		b = g
		goto a
	}
	G = g
	goto f
q:
	r = Fn2349(m, k, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		g = r
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = B
	if B != 0 {
		g = r
		goto e
	}
	Fn2323(m, k)
	a = m.M
	g = r
	goto e
p:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	ad = m.G0
	J = 16
	u = ad - J
	m.G0 = u
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = f
	e = Fn922(m, ae, t, b, f)
	a = m.M
	m.G0 = u + J
	if e == 0 {
		h = s
		i = t
		goto g
	}
	if e != 0 {
		goto r
	}
	Fn4503(m, 16937622, 714)
	a = m.M
j:
	S = -1
s:
	x = S
k:
	h = x
	i = e
	goto g
n:
	I = 0
	ac = Fn3308(m, l0, H, 1, I, I)
	a = m.M
	d = ac
	goto o
r:
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&1 == 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ah, 16928100)
		a = m.M
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if !(15 < uint32(n)) {
		ai = *(*int32)(unsafe.Add(a, uint32(e+12)))
		x = ai * (1 - n&3)
		goto k
	}
	K = 3
	L = int32(uint32(n) >> (uint(K) % 32))
	N = n & K
	O = L<<2 + e
	aj = *(*int32)(unsafe.Add(a, uint32(O+8)))
	v = aj
	w = O + 4
	P = L + -1
t:
	if 3 < uint32(v) {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	o = ak | v<<30
	Q = P + -1
	if 0 < Q {
		v = o
		w = w + -4
		P = Q
		goto t
	}
	if o < 0 {
		goto u
	}
	x = o * (1 - N)
	goto k
c:
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, al, 16800745)
	a = m.M
	goto j
u:
	if uint32(N) < 2 {
		goto c
	}
	R = -2147483648
	if o == R {
		S = R
		goto s
	}
	goto c
	goto c
}
func Fn587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, g, o, p, q, G, r, H, f, s, t, u, i, I, j, c int32
	var d, h, v, k, w, l, x, y, z, A, B, C, b, J, n, D int32
	var E, K, L, N, O, e int32
	_ = O
	F = m.G0
	g = F - 16
	m.G0 = g
	if l0 != 0 {
		goto g
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q == o {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if G != 0 {
		e = o
		goto a
	}
h:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == r {
		goto c
	}
	Fn4458(m, p, H, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	e = r
a:
	m.G0 = g + 16
	return e
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if i == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I == 0 {
		goto d
	}
	j = 0
	c = Fn1812(m, l1)
	a = m.M
	if c == j {
		b = j
		goto b
	}
	d = Fn1812(m, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto i
	}
	if 1073741823 < h {
		b = j
		goto b
	}
	v = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	k = 0
	if v == k {
		B = c
		C = k
		goto e
	}
	b = k
b:
	if b != 0 {
		goto j
	}
	e = 0
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn4454(m, N, 16905069, g)
	a = m.M
	e = L
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(i+4)))
	n = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		e = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		e = n
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = n
	goto a
e:
	Fn2323(m, B)
	a = m.M
	b = C
	goto b
i:
	if 1073741823 < h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
l:
	l = Fn2745(m, c, d, 19619644)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto f
	}
	Fn2323(m, c)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		b = l
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		b = l
		goto b
	}
	B = d
	C = l
	goto e
}
func Fn608(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, e, Y, u, v, Z, aa, ab, f, w, x, y, p, q, ac, ad int32
	var z, ae, A, af, B, ag, C, i, D, E, r, ah, b, s, ai, aj int32
	var ak, F, G, c, al, H, I, am, J, an, K, L, ao, N, O, P int32
	var ap, g, Q, R, S, j, k, h, l, aq, T, t, U, n, o, V int32
	var W, d int32
	_ = ao
	X = m.G0
	e = X - 16
	m.G0 = e
	if l0 == 0 {
		goto k
	}
	if l1 != 0 {
		goto l
	}
k:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if v == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if Z != 0 {
		goto a
	}
m:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == aa {
		goto a
	}
	Fn4458(m, u, ab, f)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto a
	}
	Fn2323(m, f)
	a = m.M
a:
	l = 0
	aq = m.G0
	T = 16
	t = aq - T
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = l
	Fn4472(m, 17020125, l, l)
	a = m.M
	m.G0 = t + T
	d = l
b:
	m.G0 = e + 16
	return d
g:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		d = n
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = W
	if W != 0 {
		d = n
		goto b
	}
	Fn2323(m, o)
	a = m.M
	d = n
	goto b
n:
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if U == 0 {
		d = h
		goto b
	}
	n = h
	o = U
	goto g
l:
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y == 19611248 {
		goto h
	}
	if y == 19614240 {
		goto h
	}
	p = Fn506(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
	if p != 0 {
		n = 1
		o = p
		goto g
	}
	q = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(ad+88)))
	if z == q {
		A = q
		goto o
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = ae
o:
	af = Fn4470(m, A, ac)
	a = m.M
	if af == 0 {
		goto a
	}
	B = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ag + 88
	i = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if i == B {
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
	Fn2323(m, i)
	a = m.M
c:
	d = q
	goto b
h:
	r = e + 12
	ah = m.G0
	b = ah - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 19614240 {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if ai&536870912 != 0 {
		goto d
	}
	aj = Fn2866(m, s, 19614240)
	a = m.M
	if aj != 0 {
		goto d
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	h = -1
i:
	m.G0 = b + 16
	if -1 < h {
		goto n
	}
	goto a
d:
	ak = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ak != 19646544 {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if F != -1 {
		P = F
		goto j
	}
p:
	G = Fn2347(m, l1)
	a = m.M
	if G != -1 {
		P = G
		goto j
	}
	c = Fn4477(m)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if al == H {
		goto q
	}
	Fn4456(m, c)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	h = -1
	goto i
j:
	ap = Fn1934(m, l0, l1, P, b+12)
	a = m.M
	if ap != -3 {
		goto r
	}
	j = 0
	k = -1
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	h = k
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if I != 19614240 {
		goto s
	}
	K = 17017318
	L = H
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ao = Fn4454(m, L, K, b)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
	goto e
s:
	am = Fn2866(m, I, 19614240)
	a = m.M
	if am != 0 {
		goto u
	}
	J = 17017359
v:
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	K = J
	L = an
	goto t
u:
	J = 17017318
	goto v
r:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		Q = 0
		j = Q
		k = Q
		goto f
	}
	R = 1
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < S {
		j = g
		k = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = S + 1
	j = g
	k = R
	goto f
}
func Fn624(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, f, g, h, o, p, q, r, c, s, i, j, e, t, u int32
	var k, l, d int32
	_, _ = r, u
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if h != 0 {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = Fn4454(m, q, 16904006, b)
	a = m.M
	d = p
a:
	m.G0 = b + 32
	return d
d:
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j == 0 {
		goto b
	}
	if j != 51 {
		d = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4454(m, t, 16951846, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = e
		goto a
	}
	Fn2323(m, c)
	a = m.M
	d = e
	goto a
}
func Fn627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	if l1 == 19619644 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	w = Fn920(m, 19720812, b+8, -2147483646, 0)
	a = m.M
	e = w
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = e
	if e != 0 {
		h = 1
		goto c
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4474(m, z)
	a = m.M
	if A == l {
		goto f
	}
	f = Fn4477(m)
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
	Fn2323(m, f)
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
	if g != 51 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	x = Fn920(m, 19720812, b+8, -2147483646, 0)
	a = m.M
	e = x
	goto d
l:
	y = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = y
	goto d
f:
	B = Fn4469(m)
	a = m.M
	if B != 0 {
		s = -1
		goto h
	}
	q = 19619644
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < r {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = r + 1
	d = q
	goto a
i:
	t = -1
	goto j
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	if l2 == 19619644 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	w = Fn920(m, 19720812, b+8, -2147483646, 0)
	a = m.M
	e = w
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		h = 1
		goto c
	}
	l = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	A = Fn4474(m, z)
	a = m.M
	if A == l {
		goto f
	}
	f = Fn4477(m)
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
	Fn2323(m, f)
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
	if g != 51 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19619644
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	x = Fn920(m, 19720812, b+8, -2147483646, 0)
	a = m.M
	e = x
	goto d
l:
	y = m.T0[g].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	e = y
	goto d
f:
	B = Fn4469(m)
	a = m.M
	if B != 0 {
		s = -1
		goto h
	}
	q = 19619644
	r = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < r {
		d = q
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = r + 1
	d = q
	goto a
i:
	t = -1
	goto j
}
func Fn650(m *base.Module, l0 int32, l1 int32) int32 {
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
		w = *(*int32)(unsafe.Add(a, _consts[8]))
		x = Fn4454(m, w, 16874607, i)
		a = m.M
		return i
	}
	d = Fn774(m, 256, 0)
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
	P = Fn776(m, d, O)
	a = m.M
	return P
a:
	g = j
	goto c
b:
	j = f + 16
	goto a
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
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
	y = 19571624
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
	Fn519(m, b)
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
	Fn519(m, c)
	a = m.M
	u = ac
H:
	m.G0 = c + 48
	if u != -1 {
		goto I
	}
	v = 0
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(ay+88)))
	if ad == v {
		ae = v
		goto J
	}
	az = *(*int32)(unsafe.Add(a, uint32(ad+4)))
	ae = az
J:
	aA = Fn4470(m, ae, ax)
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
	aE = *(*int32)(unsafe.Add(a, _consts[3]))
	aF = Fn4454(m, aE, 16833041, g)
	a = m.M
	f = aD
	goto a
x:
	f = s
	goto a
j:
	an = Fn524(m, o, b, 0)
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
	ap = Fn9530(m, l0+r, E, i)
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
	P = 19571608
	goto u
v:
	s = P
	goto w
I:
	if u != 0 {
		goto O
	}
	af = 19571624
P:
	f = af
	goto a
y:
	au = Fn524(m, l3, c, 0)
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
	aw = Fn9530(m, l0+t, T, k)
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
	af = 19571608
	goto P
}
func Fn682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, k, b, l, f, n, g, o, p, q, r, s, e, h, t, u int32
	var v, i, w, x, j, d int32
	_ = s
	c = 0
	k = m.G0
	b = k - 64
	m.G0 = b
	l = Fn524(m, l1, b+20, c)
	a = m.M
	if l == c {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if e <= 2147483630-h {
			v = Fn674(m, l0, h+e)
			a = m.M
			if -1 < v {
				i = *(*int32)(unsafe.Add(a, uint32(b)+28))
				if i == 0 {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(l0+20)))
					x = *(*int32)(unsafe.Add(a, uint32(b)+20))
					base.MemoryCopy(m, w+e, x, i)
				}
				Fn519(m, b+20)
				a = m.M
				j = *(*int32)(unsafe.Add(a, uint32(l0)))
				if 1073741823 < j {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
				}
				d = l0
			} else {
				Fn519(m, b+20)
				a = m.M
				d = c
			}
		} else {
			Fn519(m, b+20)
			a = m.M
			t = *(*int32)(unsafe.Add(a, _consts[1]))
			u = Fn1228(m, t)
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
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = Fn4454(m, r, 16831523, b)
		a = m.M
		d = c
	}
	m.G0 = b + 64
	return d
}
func Fn689(m *base.Module, l0 int32, l1 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn1228(m, A)
	a = m.M
	return B
g:
	j = l1
	goto h
d:
	b = d * j
	if !(-1 < b) {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, D, 16883941)
		a = m.M
		return C
	}
	c = Fn2328(m, 19573120)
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
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, F, 16883995)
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
	Fn2323(m, c)
	a = m.M
	return 0
i:
	if b == 0 {
		f = 19690960
		goto b
	}
	if !(uint32(b) < 2147483631) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, H, 16905618)
		a = m.M
		f = G
		goto b
	}
	e = Fn2589(m, b+17)
	a = m.M
	if e == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19575216
	p = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = p + 1
l:
	Fn2386(m, e)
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
	q = Fn4493(m)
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
func Fn745(m *base.Module, l0 int32, l1 int32) int32 {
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
	return 19619644
}
func Fn770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, j, k, b, e, l, n, f, c, d int32
	if !(-1 < l1) {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, h, 16883995)
		a = m.M
		return g
	}
	if l0 == 0 {
		goto b
	}
	if l1 == 1 {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		return i*24 + 19690980
	}
b:
	if l1 == 0 {
		return 19690960
	}
	if !(uint32(l1) < 2147483631) {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, k, 16905618)
		a = m.M
		return j
	}
	b = Fn2589(m, l1+17)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19575216
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + 1
d:
	Fn2386(m, b)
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
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn1228(m, n)
	a = m.M
	if f != 0 {
		c = f
		goto e
	}
	d = 0
	goto a
}
func Fn791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, c, i, j, P, p, g, q, Q, t, u, k, v, w, e int32
	var x, y, l, z, A, B, C, D, R, r, h, s, S, E, F, n int32
	var G, H, f, I, J, o, K, L, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = Fn790(m, l0, l1, l2, b+28, b+24)
	a = m.M
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != -1 {
		goto h
	}
	d = c
a:
	m.G0 = b + 32
	return d
f:
	d = 0
	goto a
h:
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if i < 256 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = m.G0
	p = P - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	g = Fn3324(m, 17032218, b)
	a = m.M
	if g != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = p + 16
	if l <= -1 {
		goto k
	}
	d = c
	goto a
g:
	Fn2323(m, c)
	a = m.M
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	C = 16
	D = b + C
	R = m.G0
	r = R - C
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	h = Fn3324(m, 17032307, D)
	a = m.M
	if h != 0 {
		goto l
	}
	o = -1
c:
	m.G0 = r + 16
	if o <= -1 {
		goto m
	}
	d = c
	goto a
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto g
	}
	d = z
	goto a
j:
	q = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != 0 {
		goto n
	}
	t = Q
o:
	u = 0
	k = Fn3700(m, g, t, 1, u, u)
	a = m.M
	if k != 0 {
		goto p
	}
	e = -1
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		l = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		l = e
		goto b
	}
	Fn2323(m, g)
	a = m.M
	l = e
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = q
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		e = q
		goto d
	}
	Fn2323(m, k)
	a = m.M
	e = q
	goto d
n:
	t = j
	goto o
m:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = K
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = K
		goto a
	}
	goto g
l:
	s = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != 0 {
		goto q
	}
	E = S
r:
	F = 0
	n = Fn3700(m, h, E, 1, F, F)
	a = m.M
	if n != 0 {
		goto s
	}
	f = -1
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		o = f
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		o = f
		goto c
	}
	Fn2323(m, h)
	a = m.M
	o = f
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = s
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = s
		goto e
	}
	Fn2323(m, n)
	a = m.M
	f = s
	goto e
q:
	E = j
	goto r
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	s = Fn4625(m, l1, l2, c, l3, 19575896, c, 2, c, c, j+8)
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
	U = Fn5797(m, l0+16, T, h, i, 0)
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
	b = Fn509(m, I)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
	a = m.M
g:
	if g != -1 {
		h = d
		i = g
		goto b
	}
l:
	q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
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
		L = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, L, 16928100)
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
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Q, 16800745)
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
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2348(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == n {
		goto b
	}
	Fn4458(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	g = Fn3324(m, 16904163, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, e, G, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn910(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2348(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == n {
		goto b
	}
	Fn4458(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	g = Fn3324(m, 16904163, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, e, G, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn910(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2349(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == n {
		goto b
	}
	Fn4458(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	g = Fn3324(m, 16904163, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, e, G, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn910(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, A, c, e, l, B, n, C, f, o, p, q, D, b, E, F int32
	var r, G, H, j, I, J, k, s, h, t, u, g, v, w, K, i int32
	var x, y, d int32
	z = 0
	A = m.G0
	c = A - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == z {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if B == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	q = Fn3311(m, l1)
	a = m.M
	if q != 0 {
		goto h
	}
	b = 0
i:
	if b != 0 {
		goto j
	}
	d = 0
	goto a
e:
	n = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == n {
		goto b
	}
	Fn4458(m, e, C, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	d = n
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto k
	}
	r = 0
l:
	if r != 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	j = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = m.G0
	k = J - 16
	m.G0 = k
	s = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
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
	Fn2323(m, h)
	a = m.M
c:
	g = Fn3324(m, 16904163, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, e, I, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = k + 16
	i = j
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		d = i
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
h:
	D = Fn2349(m, l0, q)
	a = m.M
	b = D
	goto i
m:
	K = Fn910(m, e, b, l2, l3)
	a = m.M
	i = K
	goto n
k:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+64)))
	r = base.B2i32(F != 0)
	goto l
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2348(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	f = Fn3310(m, 16896653)
	a = m.M
	if f == n {
		goto b
	}
	Fn4458(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	g = Fn3324(m, 16904163, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4458(m, e, G, g)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2323(m, g)
	a = m.M
d:
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn910(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn957(m *base.Module, l0 int32) {
	a := m.M
	var g, h, d, B, i, j, k, l, C, D, n, E, F, G, e, o int32
	var p, b, q, r, c, s, H, I, t, u, f, v, J, w, K, x int32
	var L, N, y, O, P, z, A int32
	g = 0
	h = -4
	d = l0 + h
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	i = B & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	n = D + 3824
	E = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = E + -1
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = F & 1
	G = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if G == g {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		if p != 0 {
		} else {
			Fn2323(m, e)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = r
			if r != 0 {
			} else {
				Fn2323(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	if 19 < uint32(s) {
		I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		t = *(*int32)(unsafe.Add(a, uint32(I+84)))
		u = l0 + -8
		f = *(*int32)(unsafe.Add(a, uint32(u)))
		if f == 0 {
		} else {
			v = -4
			J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
			w = J & v
			*(*int32)(unsafe.Add(a, uint32(w))) = f
			K = 0
			*(*int32)(unsafe.Add(a, uint32(u))) = K
			x = f + 4
			L = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = L&3 | w
			N = *(*int32)(unsafe.Add(a, _consts[12]))
			y = N + 3824
			O = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
		}
		P = *(*int32)(unsafe.Add(a, _consts[12]))
		z = P + 3752
		A = *(*int32)(unsafe.Add(a, uint32(z)))
		if A < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(z))) = A + -1
		}
		Fn2592(m, l0+(t<<17>>31-base.B2i32(t&24 != 0))<<3)
		a = m.M
		return
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = l0
	return
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, g, d, s, t, h, b, u, v, w, e, i, f, j, c, k int32
	var l, n, o, p, q, x, y int32
	_, _, _ = s, w, y
	if l1 < 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 19578504 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if l1 < d {
		goto d
	}
a:
	s = 0
	t = m.G0
	h = 16
	b = t - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937820
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1609
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = Fn4459(m, u, v, 16855515, b)
	a = m.M
	m.G0 = b + h
	return -1
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+124)))
	if e != 0 {
		goto e
	}
	f = 0
f:
	j = d << 2
	c = Fn2581(m, e, j+4)
	a = m.M
	if c == 0 {
		goto g
	}
	if d <= f {
		goto b
	}
	k = f << 2
	l = j - k
	if l == 0 {
		goto b
	}
	base.MemoryFill(m, c+k+4, int32(0), l)
b:
	*(*int32)(unsafe.Add(a, uint32(c+l1<<2+4))) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+124))) = c
	return 0
g:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn1228(m, x)
	a = m.M
	return -1
h:
	n = l1 << 2
	o = e + n + 4
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g+n)+uint32(_consts[16])))
	if q == 0 {
		goto c
	}
	m.T0[q].(func(*base.Module, int32))(m, p)
	a = m.M
c:
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if l1 < i {
		goto h
	}
	f = i
	goto f
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, O, f, g, n, P, c, t, h, Q, R, u, o, v, w, x int32
	var y, S, z, T, p, U, V, A, W, B, X, Y, Z, aa, q, ab int32
	var C, i, ac, ad, D, r, E, d, j, s, ae, af, F, G, H, I int32
	var ag, b, ah, l, ai, aj, ak, al, am, J, an, K, ao, ap, L, aq int32
	var ar, N, as, at, e int32
	_, _, _, _, _, _ = R, aa, ad, af, am, aq
	k = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l2 & 2147483647
	P = m.G0
	c = P - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	t = -1
	h = Fn2339(m, l0)
	a = m.M
	if h == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn4454(m, Q, 16788749, c)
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
	Fn2323(m, h)
	a = m.M
	d = o
a:
	m.G0 = c + 48
	if d != 0 {
		e = k
		goto b
	}
	if n == 1 {
		goto f
	}
	j = Fn2339(m, l0)
	a = m.M
	if j == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	s = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = Fn4454(m, ae, 17010301, f)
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
	Fn2323(m, j)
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
	S = Fn2866(m, x, y)
	a = m.M
	if S != 0 {
		goto c
	}
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aa = Fn4454(m, T, 16798936, c+32)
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
	i = Fn2339(m, l0)
	a = m.M
	if i == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = Fn4454(m, ac, 16804475, c+16)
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
	Fn2323(m, i)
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
	I = 16796784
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
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	am = Fn4459(m, g, al, 16832682, b+16)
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
	at = m.T0[N].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	e = at
	goto b
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	ap = base.I32_div_s(ao-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	L = b + 32
	aq = Fn9512(m, L, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l2 & 2147483647
	P = m.G0
	c = P - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	t = -1
	h = Fn2339(m, l0)
	a = m.M
	if h == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	R = Fn4454(m, Q, 16788749, c)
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
	Fn2323(m, h)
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
	j = Fn2339(m, l0)
	a = m.M
	if j == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	s = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = Fn4454(m, ae, 17010213, f)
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
	Fn2323(m, j)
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
	S = Fn2866(m, x, y)
	a = m.M
	if S != 0 {
		goto c
	}
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16977880
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aa = Fn4454(m, T, 16798936, c+32)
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
	i = Fn2339(m, l0)
	a = m.M
	if i == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	ad = Fn4454(m, ac, 16804475, c+16)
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
	Fn2323(m, i)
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
	I = 16796784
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
	al = *(*int32)(unsafe.Add(a, _consts[17]))
	am = Fn4459(m, g, al, 16832682, b+16)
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
	aq = Fn9512(m, L, 80, 16832638, b)
	a = m.M
	Fn5245(m, 16868904, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1110(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, z, c, A, i, B, e, j, C, D, E, F, G, k, l, f int32
	var n, o, H, I, p, q, b, r, J, s, t, u, v, w, g, x int32
	var K, y, L, h int32
	_ = G
	d = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	if l0 == d {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(A+56)))
	if i == 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = base.B2i32(B != 0)
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if C&6 == 0 {
		goto e
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	G = Fn4454(m, F, 16833339, c)
	a = m.M
	h = E
b:
	m.G0 = c + 16
	return h
e:
	k = 19581728
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[18]))
	n = *(*int32)(unsafe.Add(a, _consts[19]))
	if f&4 == l {
		q = n
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[20]))
	H = *(*int32)(unsafe.Add(a, uint32(o+16)))
	I = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = H + I
	q = n + p<<2 + (p+3)&-4 + 4
f:
	b = Fn4589(m, q, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != l))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = r + 1
g:
	Fn2386(m, b)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if J&4 == 0 {
		goto c
	}
	Fn2054(m, b, k)
	a = m.M
c:
	if b == 0 {
		h = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
h:
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	x = b + -4
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | K&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	y = t + 3824
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	h = b
	goto b
}
func Fn1203(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16880858
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16880858
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1204(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16880858
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16880858
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1205(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1206(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16817289
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1207(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 16799253
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16799253
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1220(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16853379
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16853379
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1221(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839458
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16853379
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16853379
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1222(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, f, e, g, h, l, n, o, i, p, t, q, j, k, u int32
	var v, w, c, x, y, z, A, B, C, D, E, r, d int32
	_, _, _ = w, z, E
	s = m.G0
	b = s - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 16839239
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l0
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = Fn4454(m, v, 16954339, b+32)
	a = m.M
	d = u
a:
	m.G0 = b + 48
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if c != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16853379
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16793923, b)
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
	j = base.B2i32(e == 19638760)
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
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16853379
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16878777
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		E = Fn4454(m, D, 16834694, b+16)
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
func Fn1228(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, u, v, w, b, c, g, x, y, z, h, i, j, k, e, l int32
	var A, n, B, o, p, f, q, d, r, s, C, D int32
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if v == t {
		C = *(*int32)(unsafe.Add(a, _consts[23]))
		D = Fn9480(m, C)
		a = m.M
		Fn5228(m, D, 1, 16779107, 16793574, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		w = 0
		b = *(*int32)(unsafe.Add(a, _consts[12]))
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
		if c == w {
			o = b + 114812
			p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
			if 1073741823 < p {
				f = o
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25]))) = p + 1
				f = o
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c+12))) = 19731580
			g = c + 8
			x = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24]))) = x
			y = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
			*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26]))) = z + -1
			Fn2386(m, c)
			a = m.M
			h = *(*int32)(unsafe.Add(a, _consts[12]))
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
					Fn2323(m, d)
					a = m.M
				}
			}
		}
		return 0
	}
}
func Fn1238(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, j, t, u, d, f, v, w, x, k, y, l, g, h, n, o int32
	var e, p, q, r, z, i, A, B, C, D, E, F, s, b int32
	_ = y
	c = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if j == 19619052 {
		goto b
	}
	t = Fn2866(m, j, 19619052)
	a = m.M
	if t != 0 {
		goto b
	}
	Fn4503(m, 16937706, 833)
	a = m.M
	d = 0
c:
	if d == 0 {
		b = c
		goto a
	}
	f = -552
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	x = Fn2031(m, d, v, w)
	a = m.M
	if x != 0 {
		b = c
		goto a
	}
	k = f + 8
	if k != 0 {
		f = k
		goto d
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, _consts[29]))
	h = *(*int32)(unsafe.Add(a, _consts[30]))
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = n + 1
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
f:
	e = Fn2800(m, g, h)
	a = m.M
	if e == 0 {
		b = c
		goto a
	}
	p = Fn4508(m, 16849129, e, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31]))) = p
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		i = p
		goto g
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto h
	}
	Fn2323(m, e)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	i = z
g:
	if i == 0 {
		b = c
		goto a
	}
	A = Fn2031(m, d, 16849186, i)
	a = m.M
	if A != 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	C = Fn2031(m, d, 16838740, B)
	a = m.M
	if C != 0 {
		b = c
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[32]))
	F = Fn2031(m, d, 16839761, E)
	a = m.M
	if F != 0 {
		goto i
	}
	s = D
j:
	b = s
a:
	return b
b:
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = u
	goto c
i:
	s = -1
	goto j
}
func Fn1260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, b, g, u, v, w, x, y, c, h, d, i, j int32
	var k, l, e, n, o, z, f, p int32
	_ = y
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	t = m.G0
	b = t - 16
	m.G0 = b
	g = 1
	if l2 == 0 {
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if u == 19611248 {
		goto e
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	if c == 0 {
		return -1
	}
d:
	h = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	l = l0 + 36
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	Fn2323(m, e)
	a = m.M
c:
	if 1 <= q {
		goto g
	}
	f = 19619644
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = f
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if v == 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = Fn4454(m, x, 16804505, b)
	a = m.M
	c = w
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = z
	goto h
}
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, L, N, O, P, j, g, n, o, p, q, k, r, Q, s, R int32
	var t, u, S, h, i, T, U, v, d, w, x, y, z, A, l, B int32
	var V, C, W, D, b, f, E, X, F, G, H, Y, I, J, K, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if L != 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N == 0 {
		goto d
	}
c:
	if c == 0 {
		goto e
	}
	if c == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&32 != 0 {
		goto g
	}
f:
	Fn4503(m, 16937485, 4552)
	a = m.M
	u = 0
h:
	b = u
i:
	f = 0
	if b == f {
		e = f
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if E == 0 {
		goto b
	}
	X = Fn2031(m, b, 16898845, E)
	a = m.M
	if -1 < X {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		e = f
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return e
d:
	if c != 0 {
		goto j
	}
	return 19619644
e:
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	if i == S {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))) = U + -1
	Fn2386(m, i)
	a = m.M
	d = i
l:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	l = d + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = l
	B = d + -4
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | V&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = w
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = w
	C = x + 3824
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	D = d
m:
	b = D
	goto i
g:
	j = 0
	g = Fn2003(m, c, j)
	a = m.M
	if g == j {
		t = j
		goto n
	}
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	k = g + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = k
	r = g + -4
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | Q&3
	s = n + 3824
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = k
	t = g
n:
	u = t
	goto h
k:
	v = Fn4588(m, 19611248)
	a = m.M
	if v != 0 {
		d = v
		goto l
	}
	Fn1928(m, 19614452)
	a = m.M
	D = 0
	goto m
b:
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H == 0 {
		return b
	}
	Y = Fn2031(m, b, 16814247, H)
	a = m.M
	if !(Y <= -1) {
		return b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		e = f
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		e = f
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
j:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
	e = c
	goto a
}
func Fn1335(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1314(m, G)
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
	b = Fn1316(m, l0, H, d, l1)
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
	Fn2323(m, d)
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
	c = Fn2864(m, 19600108, s)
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
	u = Fn2798(m, 1, h)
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
	Fn2323(m, c)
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
	Fn2323(m, b)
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
	L = Fn892(m, g)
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
	z = 461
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
func Fn1344(m *base.Module, l0 int32) int32 {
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
	A = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, A, 16897668)
	a = m.M
	return -1
a:
	return e
e:
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, z, 16897599)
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
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	c = Fn3715(m, G, 19705864, l)
	a = m.M
	if c == E {
		d = l
		goto b
	}
	f = Fn903(m, c, l0)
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
	Fn2323(m, c)
	a = m.M
c:
	if f != 0 {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	J = Fn4474(m, I)
	a = m.M
	d = base.B2i32(J == H)
b:
	K = Fn4469(m)
	a = m.M
	if K == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	Fn4471(m, 16961385, b+32)
	a = m.M
i:
	if d == 0 {
		goto d
	}
	r = 16
	L = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, _consts[11]))
	O = Fn3713(m, l0, N, b, 16925912, b+r)
	a = m.M
	if -1 < O {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	Fn4471(m, 16961385, b)
	a = m.M
d:
	m.G0 = b + 48
g:
	P = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4554(m, i)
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
	Fn2323(m, g)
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
	Fn2323(m, f)
	a = m.M
	d = j
	goto b
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = Fn1351(m, e, n, d+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if H != 0 {
		b = c
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if I != 19602000 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4465(m, J)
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
	Fn2323(m, c)
	a = m.M
d:
	b = 0
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 0 {
		goto j
	}
	O = Fn4469(m)
	a = m.M
	if O != 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[36]))
	Fn4465(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, _consts[36]))
	R = Fn4474(m, Q)
	a = m.M
	if R != 0 {
		goto l
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[37]))
	U = Fn4474(m, T)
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
	E = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, E, 16879709)
	a = m.M
	f = D
	goto c
f:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, B, 17021110)
	a = m.M
	f = A
	goto c
n:
	if l1 == 0 {
		goto o
	}
	if l1 != 19619644 {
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
	if c == 19619644 {
		K = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4465(m, K)
		a = m.M
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	if c != 0 {
		goto q
	}
	L = Fn888(m, o)
	a = m.M
	g = L
r:
	if g == 0 {
		goto b
	}
	Fn4456(m, g)
	a = m.M
	goto b
q:
	N = Fn903(m, o, c)
	a = m.M
	g = N
	goto r
j:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if W != 19602516 {
		i = b
		goto m
	}
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	t = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if t != 0 {
		goto s
	}
	X = Fn888(m, s)
	a = m.M
	h = X
t:
	if h == 0 {
		goto u
	}
	Fn4456(m, h)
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
	Fn2323(m, b)
	a = m.M
	goto a
s:
	Y = Fn903(m, s, t)
	a = m.M
	h = Y
	goto t
}
func Fn1503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, h, l, n, o, c, p, q, r, s, e, t, u, v, i int32
	var w, x, f, y, g, j, d int32
	_, _ = o, s
	k = m.G0
	b = k - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn4454(m, n, 16914178, b+16)
	a = m.M
	d = l
a:
	m.G0 = b + 32
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 19605132 {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[3]))
		s = Fn4454(m, r, 16953367, b)
		a = m.M
		d = q
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 19614240 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if t&536870912 != 0 {
		goto b
	}
	u = Fn2866(m, e, 19614240)
	a = m.M
	if u != 0 {
		goto b
	}
e:
	Fn4503(m, 16937485, 4611)
	a = m.M
	i = -1
f:
	if i != 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, x, 16804395)
		a = m.M
		d = w
		goto a
	}
d:
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	g = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if g == f {
		d = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	d = g
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = v
	goto f
}
func Fn1648(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, u, i, d, j, v, b, e, w, x, y, c, z, A, B, k int32
	var g, l, n, C, o, D, E, h, p, q, F, r, s int32
	var t int64
	f = 0
	u = m.G0
	i = 16
	d = u - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16936781
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16862936
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16862770
	*(*int32)(unsafe.Add(a, uint32(d))) = 16888370
	j = 17005385
	v = m.G0
	b = v - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = Fn5126(m, j, f)
	a = m.M
	if e < f {
		c = f
		goto b
	}
	if e != 0 {
		goto d
	}
	c = 19619644
b:
	m.G0 = b + 16
	if c == 0 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if z&2 == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = *(*int32)(unsafe.Add(a, _consts[40]))
	k = B + -1
	g = A + k*28
	l = g + 91548
	if 10 < uint32(k) {
		goto f
	}
	n = g + 97240
g:
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if C == 19606964 {
		goto h
	}
	o = n
i:
	D = *(*int32)(unsafe.Add(a, uint32(o+16)))
	h = D
j:
	if h != 0 {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, c)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16819062
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16819292
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
l:
	m.G0 = d + 16
	return
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	if e == 1 {
		x = Fn5127(m, b+8, b+4)
		a = m.M
		c = x
		goto b
	}
	y = Fn5128(m, b+8, b+4, 0, e)
	a = m.M
	c = y
	goto b
k:
	F = Fn2031(m, h, 16941426, c)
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
	Fn2323(m, c)
	a = m.M
c:
	if F < 0 {
		goto a
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto l
e:
	E = *(*int32)(unsafe.Add(a, _consts[39]))
	h = E
	goto j
f:
	n = l
	goto g
h:
	o = l
	goto i
}
func Fn1688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, d, r, s, L, t, N, u, g, O, P, e, c, Q, v, w int32
	var R, S, k, x, i, T, l, y, z, n, A, U, V, W, B, C int32
	var X, o, j, D, Y, b, p, E, Z, aa, ab, F, ac, h, G, ad int32
	var ae, q, H, f, af, ag, I, J int32
	_ = ag
	K = m.G0
	d = K - 32
	m.G0 = d
	r = Fn2343(m, l0, l1, 0, 1)
	a = m.M
	if r != 0 {
		goto b
	}
	s = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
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
	if O != 19608144 {
		goto h
	}
	P = m.G0
	e = P - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if Q != 19608144 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = *(*int32)(unsafe.Add(a, uint32(v+788)))
	if uint32(w) <= uint32(e) {
		k = c
		goto d
	}
	if uint32(e) < uint32(w+-16384) {
		k = c
		goto d
	}
	R = Fn4010(m, v, 16786071)
	a = m.M
	if R != 0 {
		b = 0
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = S
d:
	x = 0
	i = Fn1679(m, k)
	a = m.M
	if i == x {
		b = x
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	l = Fn3330(m, 16946424, e)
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
	Fn2323(m, i)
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
	af = *(*int32)(unsafe.Add(a, _consts[42]))
	ag = Fn4454(m, af, 16958526, d)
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
	Fn2323(m, f)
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
	Fn3245(m, G)
	a = m.M
	ad = Fn3325(m, G, 17000558, F)
	a = m.M
	if -1 < ad {
		goto k
	}
	Fn3249(m, h+12)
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
	o = Fn3433(m, c, 46, C, X, 1)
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
	Y = Fn3456(m, j, 0, o)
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
	ae = Fn3264(m, h+12)
	a = m.M
	q = ae
	goto l
}
func Fn1700(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = Fn2581(m, p, e<<2)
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Fn1228(m, q)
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
	Fn2323(m, l1)
	a = m.M
	return -1
}
func Fn1739(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16937432
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 4055
		E = *(*int32)(unsafe.Add(a, _consts[1]))
		F = *(*int32)(unsafe.Add(a, _consts[4]))
		G = Fn4459(m, E, F, 16855515, d)
		a = m.M
		m.G0 = d + i
		return 0
	}
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if f == j {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = I + -1
	Fn2386(m, f)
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
	t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	k = 19608960
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[44]))
	n = *(*int32)(unsafe.Add(a, _consts[45]))
	if g&4 == l {
		q = n
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[46]))
	J = *(*int32)(unsafe.Add(a, uint32(o+16)))
	K = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = J + K
	q = n + p<<2 + (p+3)&-4 + 4
f:
	b = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = r + 1
g:
	Fn2386(m, b)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, _consts[44])))
	if L&4 == 0 {
		goto a
	}
	Fn2054(m, b, k)
	a = m.M
a:
	if b == 0 {
		z = j
		goto e
	}
	c = b
	goto c
}
func Fn1792(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, g, b, s, t, u, v, w, x, c, y, h, i, j, k int32
	var z, e, f, l, A, d, n, o, B, p int32
	_, _ = q, u
	if l0 != 0 {
		goto c
	}
	q = 0
	r = m.G0
	g = 16
	b = r - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16937622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 714
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = Fn4459(m, s, t, 16855515, b)
	a = m.M
	m.G0 = b + g
b:
	p = -1
d:
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, x, 16928100)
		a = m.M
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(c)) {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return y * (1 - c&3)
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
e:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	d = A | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto e
	}
	if d < 0 {
		goto f
	}
	return d * (1 - j)
a:
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, B, 16800745)
	a = m.M
	goto b
f:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if d == o {
		p = o
		goto d
	}
	goto a
	goto a
}
func Fn1880(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = Fn4454(m, N, 16954299, c)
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
	Fn4503(m, 16937622, 1748)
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
	o = Fn509(m, l0)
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
	Fn2323(m, b)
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
func Fn1900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, d, l, n, o, p, q, r, s, t, e, f, g, u, h int32
	var v, w, i, x, j, y, z, A, B, b int32
	var C int64
	k = m.G0
	c = k - 16
	m.G0 = c
	d = 19620436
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
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, s, 16787668)
	a = m.M
	b = r
a:
	m.G0 = c + 16
	return b
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if t&3 == 1 {
		b = 19674560
		goto a
	}
	e = 0
	f = 8
	g = Fn1806(m, l1, c+f, f, 19)
	a = m.M
	if g < e {
		goto c
	}
	if uint32(g) < 9 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, u, 16801141)
	a = m.M
c:
	h = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if i == h {
		j = h
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = x
e:
	y = Fn4470(m, j, v)
	a = m.M
	if y == 0 {
		b = e
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, A, 16845704)
	a = m.M
	b = z
	goto a
d:
	C = *(*int64)(unsafe.Add(a, uint32(c)+8))
	B = Fn1848(m, l0, C)
	a = m.M
	b = B
	goto a
}
func Fn1901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, e, s, t, u, v, w, x, y, z, f, g, h, A, i int32
	var B, C, j, D, k, E, l, F, n, d, o, p, G, q, H, b int32
	var I int64
	r = m.G0
	c = r - 16
	m.G0 = c
	e = 19620436
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 == 0 {
		b = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&1 == 0 {
		b = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if w&3 != 2 {
		goto c
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, y, 16787668)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if z&3 == 1 {
		b = 19674560
		goto a
	}
	f = 0
	g = 8
	h = Fn1806(m, l1, c+g, g, 19)
	a = m.M
	if h < f {
		goto d
	}
	if uint32(h) < 9 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, A, 16801141)
	a = m.M
d:
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if j == i {
		k = i
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = D
f:
	E = Fn4470(m, k, B)
	a = m.M
	if E == 0 {
		b = f
		goto a
	}
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	n = F + 88
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if d == l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	Fn2323(m, d)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if G&3 == 2 {
		goto g
	}
	q = 9392
h:
	b = 19665168 + q
	goto a
e:
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = Fn1846(m, l0, I)
	a = m.M
	b = H
	goto a
g:
	q = 9376
	goto h
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
			Fn1942(m, c, 1, l0, l1, l2)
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
				Fn2323(m, d)
				a = m.M
			}
		}
		return
	}
	if c == 0 {
	} else {
		Fn1942(m, c, 0, l0, l1, l2)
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
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	t = 19646544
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
	c = Fn1944(m, l4, k)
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
	if T != 19646544 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if A != -1 {
		p = A
		goto f
	}
l:
	B = Fn2347(m, b)
	a = m.M
	if B != -1 {
		p = B
		goto f
	}
	e = Fn4477(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	if U == C {
		goto m
	}
	Fn4456(m, e)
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
	Fn2323(m, b)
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
	Fn2323(m, d)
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
	Fn2323(m, c)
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
	if Y != 19614452 {
		goto o
	}
	Z = Fn1961(m, c, b, p, d)
	a = m.M
	g = Z
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if D != 19614240 {
		goto p
	}
	F = 17017318
	G = C
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	X = Fn4454(m, G, F, f)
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
	Fn2323(m, e)
	a = m.M
	goto c
p:
	V = Fn2866(m, D, 19614240)
	a = m.M
	if V != 0 {
		goto r
	}
	E = 17017359
s:
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	F = E
	G = W
	goto q
r:
	E = 17017318
	goto s
o:
	aa = Fn1962(m, c, b, p, d)
	a = m.M
	g = aa
	goto b
}
func Fn1948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, h, i, af, D, p, q, E, F, G, r, H, ag, I, s, t int32
	var ah, J, K, j, ai, L, u, N, aj, v, O, ak, al, P, d, w int32
	var c, am, Q, x, y, an, k, ao, R, ap, e, S, T, f, l, U int32
	var V, W, z, X, aq, ar, Y, Z, as, g, at, au, av, aw, ax, b int32
	var n, A, ay, aa, B, ab, o, ac, ad, az, C int32
	_ = al
	ae = m.G0
	h = ae - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 19614240 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if af&536870912 != 0 {
		goto c
	}
	D = 19614240
	p = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if p != 0 {
		goto l
	}
	q = i
m:
	if q != D {
		goto n
	}
	t = 1
h:
	if t != 0 {
		goto c
	}
	C = 0
i:
	m.G0 = h + 16
	return C
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ah != 19646544 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if J != -1 {
		N = J
		goto j
	}
o:
	K = Fn2347(m, l1)
	a = m.M
	if K != -1 {
		N = K
		goto j
	}
	j = 0
	ai = m.G0
	L = 16
	u = ai - L
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	Fn4472(m, l2, j, j)
	a = m.M
	m.G0 = u + L
	C = j
	goto i
d:
	t = s
	goto h
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if G < 1 {
		s = F
		goto d
	}
	r = p + 16
	H = G
p:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag == D {
		goto q
	}
	I = H + -1
	if I == 0 {
		s = F
		goto d
	}
	r = r + 4
	H = I
	goto p
r:
	s = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if E != 0 {
		q = E
		goto m
	}
	goto r
q:
	t = 1
	goto h
j:
	aj = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	O = v + 88
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	al = Fn1934(m, l0, l1, N, h+12)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if P == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d == 0 {
		goto k
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	if d == w {
		b = w
		goto a
	}
	if c == 0 {
		b = w
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if Q&67108864 == 0 {
		goto s
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	an = Fn4006(m, y, 2)
	a = m.M
	if an == x {
		goto t
	}
	k = y + 88
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	ap = *(*int32)(unsafe.Add(a, _consts[17]))
	e = Fn3310(m, 16900528)
	a = m.M
	if e == R {
		goto e
	}
	Fn4458(m, y, ap, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto e
	}
	Fn2323(m, e)
	a = m.M
e:
	f = 0
	Fn4471(m, 16900479, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if l == f {
		b = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		b = f
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		b = f
		goto a
	}
	Fn2323(m, l)
	a = m.M
	n = 0
f:
	if n == 0 {
		A = 0
		ay = m.G0
		aa = 16
		B = ay - aa
		m.G0 = B
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
		Fn4472(m, l2, A, A)
		a = m.M
		m.G0 = B + aa
	}
k:
	ab = v + 88
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ak
	if o == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto g
	}
	Fn2323(m, o)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = az
	goto i
a:
	n = b
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if as&64 != 0 {
		goto u
	}
	g = d
v:
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if -1 < au {
		goto b
	}
	if -1 < Q {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if av&1073741824 == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if aw&64 == 0 {
		goto b
	}
	ax = Fn2866(m, g, c)
	a = m.M
	n = ax
	goto f
t:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if W < 1 {
		b = x
		goto a
	}
	z = c + 16
	X = W
w:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = Fn4470(m, d, aq)
	a = m.M
	if ar != 0 {
		goto x
	}
	Y = X + -1
	if Y == 0 {
		b = x
		goto a
	}
	z = z + 4
	X = Y
	goto w
x:
	n = 1
	goto f
b:
	b = base.B2i32(g == c)
	goto a
u:
	g = Z
	goto v
}
func Fn1969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, c, P, s, t, Q, R, u, b, S, v, T, U, w, f, x int32
	var y, h, z, i, j, A, B, C, k, D, V, E, l, n, F, W int32
	var G, H, X, I, o, J, p, Y, g, q, Z, aa, ab, r, K, L int32
	var N, d, e int32
	_ = X
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if P != 19646544 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		p = s
		goto e
	}
g:
	t = Fn2347(m, l1)
	a = m.M
	if t != -1 {
		p = t
		goto e
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	u = R + 88
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if S == v {
		goto h
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = U + 88
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	if f == T {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	e = -1
a:
	m.G0 = c + 16
	return e
e:
	Y = m.G0
	g = Y - 16
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if Z&32 != 0 {
		goto i
	}
	if q == 19614240 {
		goto j
	}
	aa = Fn2866(m, q, 19614240)
	a = m.M
	if aa == 0 {
		goto k
	}
j:
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ab, 16855102)
	a = m.M
	d = -1
b:
	m.G0 = g + 16
	e = d
	goto a
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 19614240 {
		goto l
	}
	G = 17017318
	H = v
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	X = Fn4454(m, H, G, c)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		e = -1
		goto a
	}
	o = -1
	J = I + o
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		e = o
		goto a
	}
	Fn2323(m, b)
	a = m.M
	e = o
	goto a
l:
	z = 19614240
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto n
	}
	j = h
o:
	if j != z {
		goto p
	}
	n = 1
f:
	if n != 0 {
		goto q
	}
	F = 17017359
r:
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	G = F
	H = W
	goto m
d:
	n = l
	goto f
n:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if C < 1 {
		l = B
		goto d
	}
	k = i + 16
	D = C
s:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if V == z {
		goto t
	}
	E = D + -1
	if E == 0 {
		l = B
		goto d
	}
	k = k + 4
	D = E
	goto s
u:
	l = 0
	goto d
p:
	A = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if A != 0 {
		j = A
		goto o
	}
	goto u
t:
	n = 1
	goto f
q:
	F = 17017318
	goto r
i:
	r = Fn1934(m, l0, l1, p, g+12)
	a = m.M
	if r == -3 {
		d = -1
		goto b
	}
	K = -1
	if r == K {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if L != 0 {
		goto w
	}
v:
	Fn4463(m, l1)
	a = m.M
	d = K
	goto b
k:
	Fn4503(m, 16937485, 2946)
	a = m.M
	d = -1
	goto b
w:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if N == 0 {
		goto x
	}
	Fn1942(m, N, 2, l0, l1, 0)
	a = m.M
x:
	Fn1972(m, l0, p, r, L)
	a = m.M
	d = 0
	goto b
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	f = Fn1934(m, l0, l1, l2, d+12)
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
	Fn1942(m, j, 2, l0, l1, 0)
	a = m.M
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
g:
	Fn1972(m, l0, l2, f, c)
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
	Fn2323(m, c)
	a = m.M
	b = h
	goto a
}
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	F = Fn1988(m, l0, s, 0)
	a = m.M
	if F != 0 {
		goto i
	}
j:
	h = b + 12
	t = 4
	i = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	if i == 19634640 {
		goto b
	}
	if i == 19635216 {
		goto b
	}
	G = Fn2866(m, i, 19634640)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = Fn2866(m, H, 19635216)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4503(m, 16937459, 3147)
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
	Fn2323(m, l0)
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
	O = Fn1962(m, l0, L, N, l2)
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
	if e != 19635428 {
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
func Fn1991(m *base.Module, l0 int32, l1 int32) int32 {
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
	if S != 19646544 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if s != -1 {
		K = s
		goto g
	}
j:
	t = Fn2347(m, l1)
	a = m.M
	if t != -1 {
		K = t
		goto g
	}
	d = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	u = T + 88
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if U == v {
		goto k
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2323(m, i)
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
	L = Fn1934(m, l0, l1, K, j+12)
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
	if O == 19611248 {
		goto c
	}
	if O == 19614240 {
		goto c
	}
	f = Fn2867(m, l0, 19702004)
	a = m.M
	if f == 0 {
		goto m
	}
	r = Fn903(m, f, l1)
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
	Fn2323(m, f)
	a = m.M
	g = r
b:
	m.G0 = j + 16
	h = g
	goto a
k:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 19614240 {
		goto n
	}
	G = 17017318
	H = v
o:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	Z = Fn4454(m, H, G, c)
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
	Fn2323(m, b)
	a = m.M
	h = d
	goto a
n:
	z = 19614240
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
	F = 17017359
t:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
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
	F = 17017318
	goto t
e:
	g = 0
	goto b
c:
	Fn4463(m, l1)
	a = m.M
	goto e
m:
	ab = Fn4469(m)
	a = m.M
	if ab != 0 {
		goto e
	}
	goto c
	goto c
}
func Fn2101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, e, h, t, i, j, u, v, w, k, x, V, y, l, n, o int32
	var z, A, B, p, q, b, C, W, D, E, F, G, H, I, J, r int32
	var K, X, L, Y, f, c, N, g, O, P, s, Q, R, S, T, d int32
	U = m.G0
	e = U - 16
	m.G0 = e
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 19613064 {
		goto g
	}
	t = 19613064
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
	if z == 19614240 {
		goto l
	}
	A = l0
m:
	if z == 19611248 {
		goto n
	}
	B = A
o:
	p = B
k:
	q = 0
	b = Fn2863(m, 19634640, q)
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
	W = Fn2673(m, b, p)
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
	Fn2323(m, b)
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
	g = Fn920(m, 19710196, e+8, -2147483646, N)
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
	G = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2323(m, T)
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
func Fn2127(m *base.Module, l0 int32) {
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
	F = *(*int32)(unsafe.Add(a, _consts[12]))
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, e)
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
		O = *(*int32)(unsafe.Add(a, _consts[12]))
		A = O + 3824
		P = *(*int32)(unsafe.Add(a, uint32(A)))
		*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	}
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	B = Q + 3752
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
	}
	Fn2592(m, l0+(v<<17>>31-base.B2i32(v&24 != 0))<<3)
	a = m.M
	return
}
func Fn2130(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 19615168
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[49]))
		k = *(*int32)(unsafe.Add(a, _consts[50]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[51]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4589(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[52]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
			}
			Fn2386(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
			if B&4 == 0 {
			} else {
				Fn2054(m, b, i)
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
			t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	return 19619644
}
func Fn2133(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 19615168
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[49]))
		k = *(*int32)(unsafe.Add(a, _consts[50]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[51]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4589(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[52]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
			}
			Fn2386(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
			if B&4 == 0 {
			} else {
				Fn2054(m, b, i)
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
			t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	return 19619644
}
func Fn2155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 19615168
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[49]))
		k = *(*int32)(unsafe.Add(a, _consts[50]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[51]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4589(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[52]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
			}
			Fn2386(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
			if B&4 == 0 {
			} else {
				Fn2054(m, b, i)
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
			t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	return 19619644
}
func Fn2157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, i, j, e, k, l, z, A, n, o, b, p, B, f, q, d int32
	var r, g, C, D, s, t, u, v, w, h, x, E, y, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 0 {
		i = 19615168
		j = 0
		e = *(*int32)(unsafe.Add(a, _consts[49]))
		k = *(*int32)(unsafe.Add(a, _consts[50]))
		if e&4 == j {
			o = k
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[51]))
			z = *(*int32)(unsafe.Add(a, uint32(l+16)))
			A = *(*int32)(unsafe.Add(a, uint32(l+12)))
			n = z + A
			o = k + n<<2 + (n+3)&-4 + 4
		}
		b = Fn4589(m, o, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != j))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = i
			p = *(*int32)(unsafe.Add(a, _consts[52]))
			if 1073741823 < p {
			} else {
				*(*int32)(unsafe.Add(a, _consts[52])) = p + 1
			}
			Fn2386(m, b)
			a = m.M
			B = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
			if B&4 == 0 {
			} else {
				Fn2054(m, b, i)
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
			t = *(*int32)(unsafe.Add(a, _consts[12]))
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
	return 19619644
}
func Fn2165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, d, j, k, C, D, l, n, b, o, E, p, q, r, s int32
	var t, e, u, F, v, w, G, H, x, y, f, g, z, A, B, c int32
	h = 0
	i = 19616524
	d = *(*int32)(unsafe.Add(a, _consts[53]))
	j = *(*int32)(unsafe.Add(a, _consts[54]))
	if d&4 == h {
		n = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[55]))
	C = *(*int32)(unsafe.Add(a, uint32(k+16)))
	D = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = C + D
	n = j + l<<2 + (l+3)&-4 + 4
d:
	b = Fn4589(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	o = *(*int32)(unsafe.Add(a, _consts[56]))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[56])) = o + 1
e:
	Fn2386(m, b)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	if E&4 == 0 {
		goto b
	}
	Fn2054(m, b, i)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[12]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	u = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | F&3
	v = b + 20
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	w = q + 3824
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	H = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+16, l1)
	a = m.M
	if -1 < H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = p
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	f = 0
	if y == f {
		B = f
		goto c
	}
	c = f
a:
	return c
c:
	Fn2323(m, b)
	a = m.M
	c = B
	goto a
f:
	g = Fn2162(m, b, 0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		c = g
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = g
		goto a
	}
	B = g
	goto c
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	Fn4503(m, 16937432, 265)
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
	E = Fn2176(m, l0, D, l5)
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
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if f == o {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = O + -1
	Fn2386(m, f)
	a = m.M
	b = f
l:
	if d != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
n:
	u = *(*int32)(unsafe.Add(a, _consts[12]))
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
	p = Fn4588(m, 19608672)
	a = m.M
	if p == 0 {
		t = o
		goto e
	}
	b = p
	goto l
m:
	q = Fn2580(m, d, 4)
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
	Fn2323(m, b)
	a = m.M
f:
	P = Fn4493(m)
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
	Fn2323(m, c)
	a = m.M
	return 0
h:
	G = 0
	l = l1
	n = G
	H = G
o:
	I = Fn2176(m, l0, l, l5)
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
func Fn2305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, W, X, Y, Z, aa, u, l, v, ab, n, ac, ad, ae, w int32
	var x, af, o, k, ag, g, p, ah, ai, aj, ak, al, y, z, d, am int32
	var A, B, an, C, ao, D, E, ap, F, G, H, aq, c, ar, as, at int32
	var q, r, au, h, s, av, aw, ax, ay, az, I, J, e, aA, K, L int32
	var aB, N, aC, O, P, aD, Q, R, S, aE, i, j, T, U, V, f int32
	_, _, _, _ = aa, ap, ar, aD
	t = -1
	b = Fn2349(m, l0, 19700032)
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
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = Fn4454(m, Z, 16779323, Y)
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
	Fn2323(m, b)
	a = m.M
	f = V
	goto a
k:
	if l1 == 0 {
		goto l
	}
	ab = 19699116
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if ac&32 != 0 {
		goto m
	}
	if n == 19614240 {
		goto n
	}
	ad = Fn2866(m, n, 19614240)
	a = m.M
	if ad == 0 {
		goto o
	}
n:
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ae, 16789825)
	a = m.M
	o = -1
g:
	q = o
p:
	if q != 0 {
		j = q
		goto h
	}
	r = 19699040
	au = m.G0
	h = au - 16
	m.G0 = h
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if av&32 != 0 {
		goto q
	}
	if s == 19614240 {
		goto r
	}
	aw = Fn2866(m, s, 19614240)
	a = m.M
	if aw == 0 {
		goto s
	}
r:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ax, 16855102)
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
	k = 19699116
	ag = m.G0
	g = ag - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if ah&32 != 0 {
		goto t
	}
	if p == 19614240 {
		goto u
	}
	ai = Fn2866(m, p, 19614240)
	a = m.M
	if ai == 0 {
		goto v
	}
u:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aj, 16855102)
	a = m.M
	c = -1
c:
	m.G0 = g + 16
	if c != 0 {
		goto w
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[42]))
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4458(m, at, as, k)
	a = m.M
	j = -1
	goto h
m:
	w = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < w {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = w + 1
x:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = x + 1
y:
	af = Fn1946(m, b, ab, l1)
	a = m.M
	o = af
	goto g
o:
	Fn4503(m, 16937485, 2799)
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
	Fn4503(m, 16937485, 3288)
	a = m.M
	c = -1
	goto c
z:
	al = *(*int32)(unsafe.Add(a, _consts[59]))
	if al != 19646544 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	if y != -1 {
		H = y
		goto i
	}
A:
	z = Fn2347(m, k)
	a = m.M
	if z != -1 {
		H = z
		goto i
	}
	d = Fn4477(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(d+4)))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if am == A {
		goto B
	}
	Fn4456(m, d)
	a = m.M
d:
	c = -1
	goto c
i:
	aq = Fn1978(m, b, k, H, 0)
	a = m.M
	c = aq
	goto c
B:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if B != 19614240 {
		goto C
	}
	D = 17017318
	E = A
D:
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ap = Fn4454(m, E, D, g)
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
	Fn2323(m, d)
	a = m.M
	goto d
C:
	an = Fn2866(m, B, 19614240)
	a = m.M
	if an != 0 {
		goto E
	}
	C = 17017359
F:
	ao = *(*int32)(unsafe.Add(a, _consts[3]))
	D = C
	E = ao
	goto D
E:
	C = 17017318
	goto F
q:
	ay = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ay != 0 {
		goto G
	}
	i = 0
	goto b
s:
	Fn4503(m, 16937485, 3288)
	a = m.M
	i = -1
	goto b
G:
	az = *(*int32)(unsafe.Add(a, _consts[62]))
	if az != 19646544 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, _consts[63]))
	if I != -1 {
		S = I
		goto j
	}
H:
	J = Fn2347(m, r)
	a = m.M
	if J != -1 {
		S = J
		goto j
	}
	e = Fn4477(m)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e+4)))
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	if aA == K {
		goto I
	}
	Fn4456(m, e)
	a = m.M
e:
	i = -1
	goto b
j:
	aE = Fn1978(m, b, r, S, 0)
	a = m.M
	i = aE
	goto b
I:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != 19614240 {
		goto J
	}
	O = 17017318
	P = K
K:
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = e
	aD = Fn4454(m, P, O, h)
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
	Fn2323(m, e)
	a = m.M
	goto e
J:
	aB = Fn2866(m, L, 19614240)
	a = m.M
	if aB != 0 {
		goto L
	}
	N = 17017359
M:
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	O = N
	P = aC
	goto K
L:
	N = 17017318
	goto M
}
func Fn2344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, g, h, i, j, k, l, n, f, o, p, q, c, r, s int32
	var e int32
	if l0 != l1 {
		goto d
	}
	switch l2 + -2 {
	case 0:
		e = 1
		goto b
	case 1:
		goto e
	default:
	}
d:
	b = Fn2341(m, l0, l1, l2)
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
b:
	return e
e:
	return 0
f:
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if d == 19571784 {
		return base.B2i32(b == 19571608)
	}
	if b != 19571608 {
		goto g
	}
	c = 1
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		e = c
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		e = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	e = c
	goto b
g:
	g = 0
	if b == 19571624 {
		c = g
		goto a
	}
	if b == 19619644 {
		c = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if h == 0 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+36)))
	if i != 0 {
		f = i
		goto c
	}
h:
	j = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if j == 0 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		f = k
		goto c
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if l != 0 {
		goto j
	}
	c = 1
	goto a
c:
	o = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	p = 1
	if o < p {
		goto k
	}
	q = p
l:
	c = q
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		c = 1
		goto a
	}
	f = n
	goto c
k:
	q = o
	goto l
}
func Fn2349(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, o, p, q, r, d, h, s, t, i, u, v, e int32
	var w, x, y, z, A, B, C, b, D, E, F, G, H, I, j, k int32
	var f int32
	_, _ = r, y
	l = m.G0
	c = l - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if n&16 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	r = Fn4454(m, q, 17024118, c)
	a = m.M
	f = p
c:
	m.G0 = c + 32
	return f
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if h == 0 {
		goto f
	}
	s = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	e = s
g:
	if e != 0 {
		f = e
		goto c
	}
h:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[42]))
	B = Fn4474(m, A)
	a = m.M
	if B == z {
		goto a
	}
	C = 0
	b = Fn4477(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[42]))
	E = Fn4470(m, b, D)
	a = m.M
	if E == C {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if G != 0 {
		goto b
	}
	H = Fn2355(m, b, 19717060, l1)
	a = m.M
	if H != 0 {
		goto i
	}
	I = Fn2355(m, b, 19717656, l0)
	a = m.M
	if I == 0 {
		goto b
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
d:
	f = 0
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	y = Fn4454(m, x, 17029700, c+16)
	a = m.M
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if t == 0 {
		goto j
	}
	i = Fn3380(m, l1, 0)
	a = m.M
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+32)))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	e = v
	goto g
a:
	goto d
b:
	Fn4456(m, b)
	a = m.M
	goto a
}
func Fn2357(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, e, h, b, i, f, j, k, l, n, o, p, g, q, r, s int32
	var c, t, u, d int32
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 != 0 {
		goto d
	}
	d = 0
b:
	m.G0 = e + 16
	return d
d:
	h = Fn2340(m, l0, 19701436, e+12)
	a = m.M
	if h < 1 {
		d = h
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 19571608 {
		goto e
	}
	c = 1
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = c
		goto b
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto b
e:
	i = 0
	if b == 19571624 {
		c = i
		goto a
	}
	if b == 19619644 {
		c = i
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if j == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+36)))
	if k != 0 {
		g = k
		goto c
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if l == 0 {
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != 0 {
		g = n
		goto c
	}
g:
	o = *(*int32)(unsafe.Add(a, uint32(f+52)))
	if o != 0 {
		goto h
	}
	c = 1
	goto a
c:
	q = m.T0[g].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	r = 1
	if q < r {
		goto i
	}
	s = r
j:
	c = s
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		c = 1
		goto a
	}
	g = p
	goto c
i:
	s = q
	goto j
}
func Fn2439(m *base.Module) int32 {
	a := m.M
	var L, N, O, d, n, o, p, q, r, P, e, f, s, t, u, v int32
	var w, Q, g, h, x, y, z, A, B, R, C, S, D, T, E, i int32
	var j, F, G, U, V, H, I, W, k, J, X, Y, Z, aa, ab, ac int32
	var ad, ae int32
	var af, l, ag, b, c, K, ah int64
	_, _, _, _, _, _, _, _, _ = N, S, T, U, V, W, aa, ab, ac
	L = *(*int32)(unsafe.Add(a, _consts[64]))
	if L != 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[64])) = 1
	*(*int32)(unsafe.Add(a, _consts[65])) = 19624704
	Fn2496(m, 19624796)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[66]))
	d = O
c:
	if 0 < d {
		o = d
		goto d
	}
	Fn2448(m, 19624796)
	a = m.M
	n = 16
	*(*int32)(unsafe.Add(a, _consts[66])) = n
	o = n
d:
	p = (16 - o) << 2
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67]))) = r
	P = *(*int32)(unsafe.Add(a, _consts[66]))
	e = P + -1
	*(*int32)(unsafe.Add(a, _consts[66])) = e
	if q == r {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[64])) = q
	f = e
e:
	if 0 < f {
		t = f
		goto f
	}
	Fn2448(m, 19624796)
	a = m.M
	s = 16
	*(*int32)(unsafe.Add(a, _consts[66])) = s
	t = s
f:
	u = (16 - t) << 2
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67]))) = w
	Q = *(*int32)(unsafe.Add(a, _consts[66]))
	g = Q + -1
	*(*int32)(unsafe.Add(a, _consts[66])) = g
	if v == w {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[68])) = v
	h = g
g:
	if 0 < h {
		y = h
		goto h
	}
	Fn2448(m, 19624796)
	a = m.M
	x = 16
	*(*int32)(unsafe.Add(a, _consts[66])) = x
	y = x
h:
	z = (16 - y) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67])))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[67]))) = B
	R = *(*int32)(unsafe.Add(a, _consts[66]))
	C = R + -1
	*(*int32)(unsafe.Add(a, _consts[66])) = C
	if A == B {
		h = C
		goto g
	}
	S = 0
	*(*int64)(unsafe.Add(a, _consts[69])) = 0
	*(*int32)(unsafe.Add(a, _consts[70])) = A
b:
	D = *(*int32)(unsafe.Add(a, _consts[71]))
	if D == 1 {
		goto a
	}
	if D == 19624704 {
		goto a
	}
	T = 19927864
	E = 10000
	i = 0
i:
	j = *(*int32)(unsafe.Add(a, _consts[72]))
	if j != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, _consts[72])) = F
	if j == 0 {
		goto l
	}
	G = i + -1
	if uint32(i) < 2 {
		goto m
	}
	U = Fn9168(m)
	a = m.M
n:
	if uint32(G) < 100 {
		goto o
	}
	H = 100
p:
	I = E + -1
	if I != 0 {
		E = I
		i = H
		goto i
	}
	Fn2427(m, 21, 17037361, 0)
	a = m.M
l:
	W = 0
	k = *(*int32)(unsafe.Add(a, _consts[71]))
	if k != 0 {
		goto q
	}
	J = 19624704
r:
	*(*int32)(unsafe.Add(a, _consts[71])) = J
	if k != 0 {
		goto s
	}
	Fn2493(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[71]))
	if uint32(X) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[71])) = 1
s:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = Y
a:
	Z = Fn2494(m)
	a = m.M
	if Z != 0 {
		goto t
	}
	aa = 0
	af = *(*int64)(unsafe.Add(a, _consts[73]))
	l = af + 1
	*(*int64)(unsafe.Add(a, _consts[73])) = l
	ag = *(*int64)(unsafe.Add(a, _consts[74]))
	b = ag
u:
	if l <= b {
		goto v
	}
	ab = 0
	c = *(*int64)(unsafe.Add(a, _consts[74]))
	if c == b {
		goto w
	}
	K = c
x:
	*(*int64)(unsafe.Add(a, _consts[74])) = K
	if c != b {
		b = c
		goto u
	}
v:
	ac = 0
	ah = *(*int64)(unsafe.Add(a, _consts[75]))
	*(*int64)(unsafe.Add(a, _consts[75])) = ah + 1
	ad = *(*int32)(unsafe.Add(a, _consts[76]))
	*(*int32)(unsafe.Add(a, _consts[76])) = ad + 1
t:
	ae = *(*int32)(unsafe.Add(a, _consts[77]))
	return ae
j:
	F = j
	goto k
m:
	V = Fn9187(m, 0)
	a = m.M
	goto n
o:
	H = G
	goto p
q:
	J = k
	goto r
w:
	K = l
	goto x
}
func Fn2569(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, f, n, o, p, q, r, d, s, g, h, i, c, b, t int32
	var j int32
	var u, v, w, x, y, z, k int64
	_, _, _, _, _ = l, n, r, s, t
	l = 968
	e = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if e != 0 {
		goto d
	}
	f = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(f)
	if e != 0 {
		n = Fn5057(m, 19666136, -1, 1)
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
	d = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	s = base.B2i32(d == 1)
	if d == 1 {
		goto i
	}
	g = d
j:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(g)
	if d == 1 {
		goto b
	}
	h = 19666136
	i = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if i&1 == 0 {
		goto c
	}
	c = i
k:
	if c&2 == 0 {
		goto l
	}
	Fn5157(m, h, 1905, h)
	a = m.M
b:
	return
d:
	f = e
	goto e
h:
	q = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = q
	y = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = y
	z = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = z
	goto a
g:
	p = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = p
	w = *(*int64)(unsafe.Add(a, _consts[83]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = w
	x = *(*int64)(unsafe.Add(a, _consts[84]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	goto a
f:
	o = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = o
	u = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = u
	v = *(*int64)(unsafe.Add(a, _consts[87]))
	*(*int64)(unsafe.Add(a, uint32(l1))) = v
	goto a
i:
	g = 0
	goto j
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto c
l:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	t = base.B2i32(b == c&255)
	if b == c&255 {
		goto n
	}
	j = b
o:
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(j)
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
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn2597(m, l2)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	x = Fn9480(m, w)
	a = m.M
	Fn5228(m, x, 1, l0, 16888818, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return
a:
	Fn2597(m, l2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[23]))
	K = Fn9480(m, J)
	a = m.M
	Fn5228(m, K, 1, l0, 16888840, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2597(m, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(g)
	y = m.G0
	i = y - 16
	m.G0 = i
	z = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if z != 0 {
		goto e
	}
	A = 0
	B = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(B)
	d = *(*int32)(unsafe.Add(a, _consts[23]))
	e = Fn9480(m, d)
	a = m.M
	C = Fn5844(m, e, 17032012, 20)
	a = m.M
	if l0 == A {
		goto f
	}
	D = Fn9540(m, l0)
	a = m.M
	E = Fn5844(m, e, l0, D)
	a = m.M
	F = Fn5844(m, e, 17032206, 2)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	G = Fn9572(m, d, 17029099, b)
	a = m.M
	H = Fn9492(m, 10, d)
	a = m.M
	I = Fn9475(m, d)
	a = m.M
	f = 0
	Fn5228(m, e, f, f, f, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn9233(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2617(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, d, i, j, e, k, l, f, n, o, b, p, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
	} else {
		j = i + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = j
		if j != 0 {
		} else {
			Fn2323(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = o
		if o != 0 {
		} else {
			Fn2323(m, f)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89])))
	if 5 < uint32(p) {
		Fn2592(m, l0)
		a = m.M
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[89]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[90]))) = l0
	return
}
func Fn2661(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, u, v, w, x, l, n, d, o, y, e, f, c, g int32
	var p, h, q, r, s, t, z, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		return 0
	}
	j = 12
	k = l0 + j
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	v = *(*int32)(unsafe.Add(a, uint32(b+j)))
	if u != v {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4467(m, x, 16857087)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = -1
		return w
	}
	l = 16
	n = l0 + l
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(b+l)))
	if o < d {
		p = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = y + d<<3
	f = d
c:
	c = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto d
	}
	if c != 19635428 {
		goto e
	}
d:
	g = f + 1
	if g <= o {
		e = e + 8
		f = g
		goto c
	}
	p = g
b:
	h = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		i = h
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		i = h
		goto a
	}
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return i
e:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = f + 1
	t = l0 + 20
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = z + -1
	i = c
	goto a
}
func Fn2732(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aA = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, G, aA, 16896653)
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
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91])))
	if s == aC {
		goto m
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[91]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[92]))) = aE + -1
	Fn2386(m, s)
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
	W = *(*int32)(unsafe.Add(a, _consts[12]))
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
	Fn2323(m, c)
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
	Fn2323(m, h)
	a = m.M
	p = g
	goto b
a:
	c = k
	goto d
j:
	j = 0
	i = Fn1692(m, j)
	a = m.M
	if i == j {
		k = j
		goto a
	}
	q = Fn1709(m, i, l0)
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
	Fn2323(m, i)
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
	Fn2323(m, q)
	a = m.M
g:
	k = i
	goto a
r:
	n = Fn2953(m, l0, 0)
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
	Fn2323(m, e)
	a = m.M
	g = x
	h = n
	goto c
v:
	e = 0
	goto e
m:
	P = Fn4590(m, 19637168, N)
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
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93])))
	if v == aL {
		goto w
	}
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[93]))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[94]))) = aN + -1
	Fn2386(m, v)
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
	al = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ae = Fn4590(m, 19637168, ad)
	a = m.M
	if ae != 0 {
		f = ae
		goto x
	}
	goto i
	goto i
}
func Fn2758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, af, b, ag, k, A, ah, ai, aj, ak, al, l, am, r, B, an int32
	var ao, ap, aq, i, ar, n, C, D, g, h, as, at, E, au, av, aw int32
	var ax, ay, az, F, G, s, H, I, J, t, u, aA, aB, K, L, j int32
	var v, N, O, w, x, c, P, d, Q, R, o, aC, p, q, aD, aE int32
	var S, e, T, U, V, W, X, y, Y, aF, Z, aG, aa, ab, ac, ad int32
	var ae, z int32
	_ = al
	f = 0
	af = m.G0
	b = af - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	if l2 == f {
		goto f
	}
	ag = m.G0
	k = ag - 16
	m.G0 = k
	A = 1
	if l2 == 0 {
		l = A
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ah == 19611248 {
		goto g
	}
	Fn4503(m, 16938006, 2949)
	a = m.M
	l = 0
b:
	m.G0 = k + 16
	if l == 0 {
		z = f
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	am = m.G0
	r = am - 16
	m.G0 = r
	B = 4
	an = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+87))))
	if ao&B != 0 {
		goto h
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aq, 16900653)
	a = m.M
	j = ap
a:
	m.G0 = r + 16
	if j == 0 {
		z = f
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+28))
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if N == 0 {
		goto i
	}
	w = N
	x = v
j:
	if w != 0 {
		goto k
	}
	c = 19619644
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if x != 0 {
		goto m
	}
	d = 19619644
n:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
o:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
p:
	if P != 0 {
		goto q
	}
	o = 19619644
r:
	aC = 0
	p = *(*int32)(unsafe.Add(a, _consts[12]))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95])))
	if q == aC {
		goto s
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[95]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96]))) = aE + -1
	Fn2386(m, q)
	a = m.M
	e = q
t:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = c
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = T + 1
u:
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	V = *(*int32)(unsafe.Add(a, uint32(U+3836)))
	W = V + 4
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	y = e + -8
	*(*int32)(unsafe.Add(a, uint32(X))) = y
	Y = e + -4
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X | aF&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = o
	Z = U + 3824
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aG + 1
	*(*int32)(unsafe.Add(a, uint32(y))) = V
	*(*int32)(unsafe.Add(a, uint32(W))) = y
	ae = e
v:
	z = ae
c:
	m.G0 = b + 32
	return z
g:
	ai = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ai == 0 {
		l = A
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 16913264
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[3]))
	al = Fn4454(m, ak, 16804505, k)
	a = m.M
	l = aj
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ar = Fn4626(m, 16913264, i, 1, 3)
	a = m.M
	if ar == 0 {
		j = 0
		goto a
	}
	n = 1
	if i < n {
		j = n
		goto a
	}
	C = i & 3
	if uint32(i) < 4 {
		H = 0
		I = b
		goto w
	}
	D = 0
	g = l1 + 28
	h = b
x:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	at = *(*int32)(unsafe.Add(a, uint32(g+-12)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	E = 4
	au = *(*int32)(unsafe.Add(a, uint32(h+E)))
	av = *(*int32)(unsafe.Add(a, uint32(g+-8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(h+8)))
	ax = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(h+12)))
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	F = 16
	G = h + F
	s = D + E
	if i&2147483644 != s {
		D = s
		g = g + F
		h = G
		goto x
	}
	if C == 0 {
		j = n
		goto a
	}
	H = s
	I = G
w:
	J = C
	t = H<<2 + l1 + 16
	u = I
y:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	aB = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	K = 4
	L = J + -1
	if L != 0 {
		J = L
		t = t + K
		u = u + K
		goto y
	}
	j = n
	goto a
i:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = v
	x = O
	goto j
k:
	c = w
	goto l
m:
	d = x
	goto n
q:
	o = P
	goto r
z:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto d
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ab
	if ab != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
d:
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	ae = 0
	goto v
s:
	S = Fn4588(m, 19636064)
	a = m.M
	if S == 0 {
		goto z
	}
	e = S
	goto t
}
func Fn2808(m *base.Module, l0 int32) {
	a := m.M
	var h, v, i, d, j, e, w, k, l, x, y, z, n, A, B, f int32
	var g, o, b, p, q, r, s, C, t, D, c, u, E, F int32
	h = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		goto d
	}
	if l0 == 19731580 {
		goto c
	}
d:
	i = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto e
	}
	j = -4
	e = l0 + j
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	k = w & j
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	l = d + 4
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x&3 | k
	y = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	n = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B & 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f+-1 < 0 {
		goto f
	}
	g = f<<2 + l0 + 12
	o = f
g:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	Fn2323(m, b)
	a = m.M
a:
	r = o + -1
	if 0 < r {
		g = g + -4
		o = r
		goto g
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s != 19637168 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = C + -1
	if 19 < t {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	c = D + t<<3
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92])))
	if 1999 < uint32(u) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = l0
	return
c:
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(s+160)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2809(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, ag, ah, aS, aT, ai, aU, aj, J, ak, K, aV, al, L, aW, u int32
	var N, aX, O, am, aY, an, aZ, j, P, ao, ap, a0, a1, aq, a2, ar int32
	var v, a3, a4, a5, w, Q, a6, a7, as, a8, c, at, a9, x, au, av int32
	var y, ba, bb, bc, b, k, bd, be, aw, bf, bg, e, R, bh, bi, S int32
	var ax, z, bj, bk, bl, l, bm, ay, az, A, aA, T, n, bn, bo, aB int32
	var bp, bq, f, U, br, bs, V, aC, o, bt, bu, aD, bv, bw, g, W int32
	var bx, by, X, aE, B, bz, bA, bB, p, bC, aF, aG, C, aH, q, bD int32
	var bE, aI, bF, bG, h, Y, bH, bI, Z, aJ, r, bJ, bK, aK, bL, bM int32
	var i, aa, bN, bO, ab, aL, bP, aM, s, bQ, bR, ac, bS, ad, D, bT int32
	var aN, bU, bV, E, bW, bX, F, aO, aP, G, bY, bZ, b0, aQ, t, b1 int32
	var b2, ae, b3, af, H, b4, aR, b5 int32
	var I int64
	_, _ = bU, b5
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d != 0 {
		goto z
	}
	ag = 17021373
	ah = Fn9540(m, ag)
	a = m.M
	if -1 < ah {
		goto A
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aT, 16876201)
	a = m.M
	aj = aS
B:
	return aj
z:
	J = Fn5319(m)
	a = m.M
	if J != 0 {
		goto C
	}
	P = 0
D:
	if P == 0 {
		goto E
	}
	if P < 1 {
		goto k
	}
	ao = 17019262
	ap = Fn9540(m, ao)
	a = m.M
	if -1 < ap {
		goto F
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, a1, 16876201)
	a = m.M
	ar = a0
G:
	return ar
A:
	ai = 0
	aU = Fn3308(m, ag, ah, 1, ai, ai)
	a = m.M
	aj = aU
	goto B
k:
	return 0
E:
	if 1 < d {
		goto H
	}
	v = 4
I:
	if -1 < v {
		goto J
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, a4, 16884362)
	a = m.M
	b = a3
d:
	if b == 0 {
		goto a
	}
	k = 40
	bd = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bd) < uint32(k) {
		goto K
	}
	be = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < be-aw {
		e = aw
		goto l
	}
K:
	bf = Fn3247(m, b, 1, k)
	a = m.M
	if 0 <= bf {
		goto L
	}
	ax = -1
M:
	if ax < 0 {
		goto a
	}
	if d < 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z != 0 {
		goto N
	}
	bj = Fn3257(m, b, 16979853, 6)
	a = m.M
	A = bj
g:
	if A < 0 {
		goto a
	}
	if d == 1 {
		goto O
	}
	aA = d + -1
	T = l0 + 20
P:
	n = 44
	bn = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bn) < uint32(n) {
		goto Q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aB = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bo-aB {
		f = aB
		goto m
	}
Q:
	bp = Fn3247(m, b, 1, n)
	a = m.M
	if 0 <= bp {
		goto R
	}
	aC = -1
S:
	if aC < 0 {
		goto a
	}
	o = 32
	bt = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bt) < uint32(o) {
		goto T
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aD = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bu-aD {
		g = aD
		goto n
	}
T:
	bv = Fn3247(m, b, 1, o)
	a = m.M
	if 0 <= bv {
		goto U
	}
	aE = -1
V:
	if aE < 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(T)))
	if B != 0 {
		goto W
	}
	bz = Fn3257(m, b, 16979853, 6)
	a = m.M
	C = bz
h:
	if C < 0 {
		goto a
	}
	aH = aA + -1
	if aH == 0 {
		goto f
	}
	aA = aH
	T = T + 4
	goto P
C:
	ak = Fn1956(m, J, 19698520)
	a = m.M
	if ak != 0 {
		u = ak
		goto X
	}
	K = -1
	aV = Fn4469(m)
	a = m.M
	if aV != 0 {
		j = K
		goto e
	}
	al = 0
	L = Fn1692(m, al)
	a = m.M
	if L == al {
		j = K
		goto e
	}
	aW = Fn1960(m, J, 19698520, L)
	a = m.M
	if aW < 0 {
		j = K
		goto e
	}
	u = L
X:
	N = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if N+-1 < 0 {
		goto Y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u+12)))
	O = N<<2 + aX + -4
	am = N
Z:
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if aY == l0 {
		j = 1
		goto e
	}
	an = am + -1
	if 1 <= an {
		O = O + -4
		am = an
		goto Z
	}
Y:
	aZ = Fn1701(m, u, l0)
	a = m.M
	j = aZ >> 31
e:
	P = j
	goto D
F:
	aq = 0
	a2 = Fn3308(m, ao, ap, 1, aq, aq)
	a = m.M
	ar = a2
	goto G
a:
	if b == 0 {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aP
	if aP != 0 {
		goto i
	}
	Fn2323(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	bY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97])))
	if bY != 0 {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bZ
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[97]))) = 1
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[98]))) = b
ab:
	b0 = Fn4477(m)
	a = m.M
	aQ = Fn5319(m)
	a = m.M
	if aQ == 0 {
		goto b
	}
	t = Fn1956(m, aQ, 19698520)
	a = m.M
	if t == 0 {
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(t+4)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1+87))))
	if b2&2 == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if ae+-1 < 0 {
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(t+12)))
	af = ae<<2 + b3 + -4
	H = ae
ac:
	b4 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b4 == l0 {
		goto ad
	}
	aR = H + -1
	if aR < 1 {
		goto b
	}
	af = af + -4
	H = aR
	goto ac
H:
	v = d * 3
	goto I
J:
	a5 = 0
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	if Q == a5 {
		goto ae
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98]))) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[97]))) = a7 + -1
	c = Q
af:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I
	at = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = at
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	if v == at {
		goto p
	}
	a9 = Fn3247(m, c, v, 127)
	a = m.M
	if -1 < a9 {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = av
	if av != 0 {
		goto j
	}
	Fn2323(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	ba = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97])))
	if ba != 0 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[97]))) = 1
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98]))) = c
	b = 0
	goto d
ae:
	as = Fn2579(m, 36)
	a = m.M
	if as != 0 {
		c = as
		goto af
	}
	a8 = Fn4493(m)
	a = m.M
	b = a8
	goto d
p:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(bc)
	b = c
	goto d
ag:
	Fn2582(m, c)
	a = m.M
	b = 0
	goto d
l:
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bh = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bh + -1 {
	case 0:
		goto ah
	case 1:
		goto ai
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(R+e<<2))) = k
	S = e
q:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = S + 1
	ax = 0
	goto M
L:
	bg = *(*int32)(unsafe.Add(a, uint32(b+20)))
	e = bg
	goto l
ai:
	*(*uint16)(unsafe.Add(a, uint32(R+e<<1))) = uint16(k)
	S = e
	goto q
ah:
	*(*uint8)(unsafe.Add(a, uint32(R+e))) = uint8(k)
	bi = *(*int32)(unsafe.Add(a, uint32(b+20)))
	S = bi
	goto q
f:
	r = 41
	bJ = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bJ) < uint32(r) {
		goto aj
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aK = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bK-aK {
		i = aK
		goto r
	}
aj:
	bL = Fn3247(m, b, 1, r)
	a = m.M
	if 0 <= bL {
		goto ak
	}
	aL = -1
al:
	if aL < 0 {
		goto a
	}
	bP = Fn4477(m)
	a = m.M
	aM = Fn5319(m)
	a = m.M
	if aM == 0 {
		goto c
	}
	s = Fn1956(m, aM, 19698520)
	a = m.M
	if s == 0 {
		goto c
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ+87))))
	if bR&2 == 0 {
		goto c
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if ac+-1 < 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(s+12)))
	ad = ac<<2 + bS + -4
	D = ac
am:
	bT = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bT == l0 {
		goto an
	}
	aN = D + -1
	if aN < 1 {
		goto c
	}
	ad = ad + -4
	D = aN
	goto am
N:
	bk = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if bk == 19610276 {
		bl = Fn1829(m, b, z, 10, 0)
		a = m.M
		A = bl
		goto g
	}
	l = Fn2334(m, z)
	a = m.M
	if l == 0 {
		A = -1
		goto g
	}
	bm = Fn3254(m, b, l)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto s
	}
	Fn2323(m, l)
	a = m.M
s:
	A = bm
	goto g
O:
	q = 44
	bD = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if uint32(bD) < uint32(q) {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if 0 < bE-aI {
		h = aI
		goto t
	}
ao:
	bF = Fn3247(m, b, 1, q)
	a = m.M
	if 0 <= bF {
		goto ap
	}
	aJ = -1
aq:
	if aJ < 0 {
		goto a
	}
	goto f
m:
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	br = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch br + -1 {
	case 0:
		goto ar
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(U+f<<2))) = n
	V = f
u:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = V + 1
	aC = 0
	goto S
R:
	bq = *(*int32)(unsafe.Add(a, uint32(b+20)))
	f = bq
	goto m
as:
	*(*uint16)(unsafe.Add(a, uint32(U+f<<1))) = uint16(n)
	V = f
	goto u
ar:
	*(*uint8)(unsafe.Add(a, uint32(U+f))) = uint8(n)
	bs = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = bs
	goto u
n:
	W = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bx + -1 {
	case 0:
		goto at
	case 1:
		goto au
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(W+g<<2))) = o
	X = g
v:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = X + 1
	aE = 0
	goto V
U:
	bw = *(*int32)(unsafe.Add(a, uint32(b+20)))
	g = bw
	goto n
au:
	*(*uint16)(unsafe.Add(a, uint32(W+g<<1))) = uint16(o)
	X = g
	goto v
at:
	*(*uint8)(unsafe.Add(a, uint32(W+g))) = uint8(o)
	by = *(*int32)(unsafe.Add(a, uint32(b+20)))
	X = by
	goto v
W:
	bA = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if bA == 19610276 {
		bB = Fn1829(m, b, B, 10, 0)
		a = m.M
		C = bB
		goto h
	}
	p = Fn2334(m, B)
	a = m.M
	if p == 0 {
		C = -1
		goto h
	}
	bC = Fn3254(m, b, p)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aG
	if aG != 0 {
		goto w
	}
	Fn2323(m, p)
	a = m.M
w:
	C = bC
	goto h
t:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bH + -1 {
	case 0:
		goto av
	case 1:
		goto aw
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(Y+h<<2))) = q
	Z = h
x:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = Z + 1
	aJ = 0
	goto aq
ap:
	bG = *(*int32)(unsafe.Add(a, uint32(b+20)))
	h = bG
	goto t
aw:
	*(*uint16)(unsafe.Add(a, uint32(Y+h<<1))) = uint16(q)
	Z = h
	goto x
av:
	*(*uint8)(unsafe.Add(a, uint32(Y+h))) = uint8(q)
	bI = *(*int32)(unsafe.Add(a, uint32(b+20)))
	Z = bI
	goto x
r:
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	bN = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch bN + -1 {
	case 0:
		goto ax
	case 1:
		goto ay
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(aa+i<<2))) = r
	ab = i
y:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab + 1
	aL = 0
	goto al
ak:
	bM = *(*int32)(unsafe.Add(a, uint32(b+20)))
	i = bM
	goto r
ay:
	*(*uint16)(unsafe.Add(a, uint32(aa+i<<1))) = uint16(r)
	ab = i
	goto y
ax:
	*(*uint8)(unsafe.Add(a, uint32(aa+i))) = uint8(r)
	bO = *(*int32)(unsafe.Add(a, uint32(b+20)))
	ab = bO
	goto y
az:
	bV = Fn3264(m, b)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	bW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97])))
	if bW != 0 {
		goto aA
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[97]))) = 1
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[98]))) = b
aB:
	return bV
c:
	Fn4456(m, bP)
	a = m.M
	goto az
an:
	bU = Fn1707(m, s, D+-1, D, 0)
	a = m.M
	goto c
aA:
	Fn2582(m, b)
	a = m.M
	goto aB
o:
	goto ab
aa:
	Fn2582(m, b)
	a = m.M
	goto o
b:
	Fn4456(m, b0)
	a = m.M
	goto k
ad:
	b5 = Fn1707(m, t, H+-1, H, 0)
	a = m.M
	goto b
}
func Fn2813(m *base.Module, l0 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(d))) = 16937735
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1280
		F = *(*int32)(unsafe.Add(a, _consts[1]))
		G = *(*int32)(unsafe.Add(a, _consts[4]))
		H = Fn4459(m, F, G, 16855515, d)
		a = m.M
		m.G0 = d + j
		return 0
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
	if f == k {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = J + -1
	Fn2386(m, f)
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
	u = *(*int32)(unsafe.Add(a, _consts[12]))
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
	l = 19637456
	n = 0
	g = *(*int32)(unsafe.Add(a, _consts[100]))
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	if g&4 == n {
		r = o
		goto f
	}
	p = *(*int32)(unsafe.Add(a, _consts[102]))
	K = *(*int32)(unsafe.Add(a, uint32(p+16)))
	L = *(*int32)(unsafe.Add(a, uint32(p+12)))
	q = K + L
	r = o + q<<2 + (q+3)&-4 + 4
f:
	b = Fn4589(m, r, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != n))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	s = *(*int32)(unsafe.Add(a, _consts[103]))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[103])) = s + 1
g:
	Fn2386(m, b)
	a = m.M
	N = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if N&4 == 0 {
		goto a
	}
	Fn2054(m, b, l)
	a = m.M
a:
	if b == 0 {
		A = k
		goto e
	}
	c = b
	goto c
}
func Fn2835(m *base.Module) int32 {
	a := m.M
	var i, c, q, e, f, H, I, r, b, s, t, u, J, v, w, x int32
	var y, z, j, A, K, B, L, d, C, g, D, h, k, E, N, l int32
	var F, O, n, o, p, G, P int32
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	if -1 < c {
		goto e
	}
	Fn4503(m, 16937432, 265)
	a = m.M
	d = 0
b:
	if d == 0 {
		goto a
	}
	if c < 1 {
		goto a
	}
	if c == 1 {
		o = 0
		goto f
	}
	C = d + 12
	g = 4
	D = 0
	h = i + 91576
g:
	k = *(*int32)(unsafe.Add(a, uint32(h+-28)))
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = E + 1
h:
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(N+g+-4))) = k
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < F {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = F + 1
i:
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(O+g))) = l
	n = D + 2
	if c&2147483646 != n {
		g = g + 8
		D = n
		h = h + 56
		goto g
	}
	if c&1 == 0 {
		goto a
	}
	o = n
f:
	p = *(*int32)(unsafe.Add(a, uint32(i+91548+o*28)))
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < G {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = G + 1
j:
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(P+o<<2))) = p
a:
	return d
e:
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	if f == q {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = I + -1
	Fn2386(m, f)
	a = m.M
	b = f
l:
	if c != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
n:
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	A = b + -4
	K = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | K&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	B = w + 3824
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	d = b
	goto b
c:
	d = v
	goto b
k:
	r = Fn4588(m, 19608672)
	a = m.M
	if r == 0 {
		v = q
		goto c
	}
	b = r
	goto l
m:
	s = Fn2580(m, c, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = s
	if s != 0 {
		goto n
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	Fn2323(m, b)
	a = m.M
d:
	J = Fn4493(m)
	a = m.M
	v = J
	goto c
}
func Fn2859(m *base.Module, l0 int32) int32 {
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
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = Q + -1
	j = P + s*28
	t = j + 91548
	if 10 < uint32(s) {
		goto j
	}
	u = j + 97240
k:
	R = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	if R == l0 {
		goto l
	}
	v = u
m:
	w = v + 16
n:
	k = *(*int32)(unsafe.Add(a, uint32(w)))
	l = 19702064
	n = b + 12
	S = m.G0
	c = S - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if o == 19614240 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(o+84)))
	if T&536870912 != 0 {
		goto b
	}
	U = Fn2866(m, o, 19614240)
	a = m.M
	if U != 0 {
		goto b
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
f:
	m.G0 = c + 16
	if p != 0 {
		goto a
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[42]))
	ad = Fn4454(m, ac, 16943095, ab)
	a = m.M
a:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return ao
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ae = Fn9540(m, f)
	a = m.M
	K = Fn9531(m, f, 46, ae+1)
	a = m.M
	if K == 0 {
		goto o
	}
	q = K - f
	if -1 < q {
		goto p
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ag, 16884045)
	a = m.M
	g = af
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	if g == 0 {
		goto a
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	N = b + 12
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	an = Fn3312(m, al, am, ak)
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
	V = *(*int32)(unsafe.Add(a, _consts[106]))
	if V != 19646544 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, _consts[107]))
	if x != -1 {
		G = x
		goto g
	}
q:
	y = Fn2347(m, l)
	a = m.M
	if y != -1 {
		G = y
		goto g
	}
	d = Fn4477(m)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if W == z {
		goto r
	}
	Fn4456(m, d)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	p = -1
	goto f
g:
	aa = Fn1934(m, k, l, G, c+12)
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
	if A != 19614240 {
		goto t
	}
	C = 17017318
	D = z
u:
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	Z = Fn4454(m, D, C, c)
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
	Fn2323(m, d)
	a = m.M
	goto d
t:
	X = Fn2866(m, A, 19614240)
	a = m.M
	if X != 0 {
		goto v
	}
	B = 17017359
w:
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	C = B
	D = Y
	goto u
v:
	B = 17017318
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19707264
	goto a
p:
	if f != 0 {
		L = 0
		ah = Fn3308(m, f, q, 1, L, L)
		a = m.M
		g = ah
		goto c
	}
	if q == 0 {
		g = 19697544
		goto c
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, aj, 16884097)
	a = m.M
	g = ai
	goto c
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	z = Fn2874(m, l0, l1, e+12, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(e)+12))
	b = A & -2
	if l2 == j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = base.B2i32(b == 19619644)
e:
	if b == 0 {
		i = j
		goto b
	}
	q = 0
	if base.B2i32(l2 == q)|base.B2i32(b != 19619644) == q {
		i = j
		goto b
	}
	if z == 0 {
		goto f
	}
	B = Fn903(m, b, l0)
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
	Fn2323(m, l)
	a = m.M
c:
	m.G0 = e + 16
	return i
f:
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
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
	F = Fn889(m, f, b, n, n, n)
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
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	I = Fn4459(m, f, t, 16854222, c+16)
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
	Fn2323(m, g)
	a = m.M
d:
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	if b == p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	L = Fn4489(m, f, w, 16794399, c+48)
	a = m.M
	d = p
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	J = Fn4459(m, f, t, 16854176, c)
	a = m.M
	d = o
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	N = Fn4489(m, f, w, 16794356, c+32)
	a = m.M
	d = p
	goto a
}
func Fn2877(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, i, r, s, t, u, v, w, x, h, e, y, z, j, k int32
	var l, f, A, n, g, c, o, p, b int32
	_ = u
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if r&32 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = Fn4454(m, t, 17025033, d)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	return b
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+84))))
	if w&16 != 0 {
		x = Fn2066(m, l0, l1)
		a = m.M
		b = x
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(h+144)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[42]))
		Fn4467(m, A, 16940812)
		a = m.M
		b = -1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	c = 0
	if g == c {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		b = c
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		b = c
		goto a
	}
	Fn2323(m, g)
	a = m.M
	b = c
	goto a
c:
	if -1 < e {
		l = e
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+16)))
	z = *(*int32)(unsafe.Add(a, uint32(h+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = j >> 31
	l = (y+z*(j^k-k)+3)&-4 + e
f:
	f = l0 + l
	goto d
}
func Fn2983(m *base.Module, l0 int32) {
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
	v = *(*int32)(unsafe.Add(a, _consts[12]))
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
				Fn2323(m, b)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
func Fn3129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ah, 16900653)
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
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	at = m.G0
	k = at - 16
	m.G0 = k
	f = Fn509(m, H)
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
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ai = Fn4626(m, 16942208, g, v, v)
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
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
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
	J = Fn1792(m, f)
	a = m.M
	if J != -1 {
		i = J
		goto j
	}
	au = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if K == au {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if L == 0 {
		goto b
	}
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	ax = Fn4470(m, L, aw)
	a = m.M
	if ax == av {
		goto b
	}
	Fn4460(m, s)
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
	Fn2323(m, f)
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
	aB = Fn4459(m, s, I, 16846570, k)
	a = m.M
	goto b
w:
	N = -2147483648
	goto x
q:
	t = -1
	goto e
h:
	n = 19619644
	goto c
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, l, f, v, g, w, G, n, H, d, x, o, y, z int32
	var A, p, h, i, j, k, e, I, J, K, b, L, B, C, N, O int32
	var q, P, Q, R, S, c, D, E, T, F, r int32
	switch l1 {
	case 0:
		r = 19697544
		goto b
	case 1:
		goto e
	default:
	}
	l = l0 + l1
	f = l0
f:
	v = 127
	if uint32(l) <= uint32(f) {
		d = v
		goto d
	}
	if f&3 == 0 {
		goto g
	}
	n = f
h:
	H = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if -1 < H {
		f = n + 1
		goto f
	}
i:
	d = 255
d:
	if l1 != 0 {
		goto j
	}
	c = 19697544
a:
	if c != 0 {
		goto k
	}
	return 0
b:
	return r
e:
	s = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	t = s & 255
	if s < 0 {
		goto l
	}
	u = t*24 + 19724404
m:
	return u
l:
	u = t<<5 + 19723380
	goto m
g:
	g = f
n:
	w = g + 4
	if uint32(l) < uint32(w) {
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G&-2139062144 == 0 {
		g = w
		goto n
	}
	goto i
o:
	if g == l {
		d = v
		goto d
	}
	n = g
	goto h
k:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if D&32 == 0 {
		goto p
	}
	if D&64 != 0 {
		goto q
	}
	E = 28
r:
	F = c + E
s:
	if l1 == 0 {
		r = c
		goto b
	}
	base.MemoryCopy(m, F, l0, l1)
	r = c
	goto b
j:
	if 128 <= uint32(d) {
		goto t
	}
	x = 1
	h = 20
	i = x
	j = 0
	k = 64
	e = x
c:
	if -1 < l1 {
		goto u
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, J, 16782917)
	a = m.M
	c = I
	goto a
v:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, S, 16782867)
	a = m.M
	c = R
	goto a
t:
	o = 28
	if !(256 <= uint32(d)) {
		y = 1
		z = 0
		h = o
		i = y
		j = z
		k = z
		e = y
		goto c
	}
	if !(65536 <= uint32(d)) {
		A = 0
		h = o
		i = A
		j = 1
		k = A
		e = 2
		goto c
	}
	if 1114112 <= uint32(d) {
		goto v
	}
	p = 0
	h = o
	i = p
	j = p
	k = p
	e = 4
	goto c
u:
	if !(uint32(l1) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(e))%32)))) {
		K = Fn4493(m)
		a = m.M
		c = K
		goto a
	}
	b = Fn2589(m, h+e*(l1+1))
	a = m.M
	if b == 0 {
		L = Fn4493(m)
		a = m.M
		c = L
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19646544
	B = *(*int32)(unsafe.Add(a, _consts[108]))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = B + 1
w:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	C = b + 16
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = N&-256 | e<<2 | k | 32
	if !(127 < uint32(d)) {
		O = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+l1))) = uint8(O)
		c = b
		goto a
	}
	q = b + 28
	if i != 0 {
		P = 0
		*(*uint8)(unsafe.Add(a, uint32(q+l1))) = uint8(P)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		Q = 0
		*(*uint16)(unsafe.Add(a, uint32(q+l1<<1))) = uint16(Q)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(q+l1<<2))) = 0
	c = b
	goto a
p:
	T = *(*int32)(unsafe.Add(a, uint32(c+28)))
	F = T
	goto s
q:
	E = 20
	goto r
}
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, c, i, j, P, p, g, q, Q, t, u, k, v, w, e int32
	var x, y, l, z, A, B, C, D, R, r, h, s, S, E, F, n int32
	var G, H, f, I, J, o, K, L, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = Fn3402(m, l0, l1, l2, l3, b+28, b+24)
	a = m.M
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != -1 {
		goto h
	}
	d = c
a:
	m.G0 = b + 32
	return d
f:
	d = 0
	goto a
h:
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	if i < 256 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = m.G0
	p = P - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	g = Fn3324(m, 17032219, b)
	a = m.M
	if g != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = p + 16
	if l <= -1 {
		goto k
	}
	d = c
	goto a
g:
	Fn2323(m, c)
	a = m.M
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	C = 16
	D = b + C
	R = m.G0
	r = R - C
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	h = Fn3324(m, 17032308, D)
	a = m.M
	if h != 0 {
		goto l
	}
	o = -1
c:
	m.G0 = r + 16
	if o <= -1 {
		goto m
	}
	d = c
	goto a
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto g
	}
	d = z
	goto a
j:
	q = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != 0 {
		goto n
	}
	t = Q
o:
	u = 0
	k = Fn3700(m, g, t, 1, u, u)
	a = m.M
	if k != 0 {
		goto p
	}
	e = -1
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		l = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		l = e
		goto b
	}
	Fn2323(m, g)
	a = m.M
	l = e
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = q
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		e = q
		goto d
	}
	Fn2323(m, k)
	a = m.M
	e = q
	goto d
n:
	t = j
	goto o
m:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = K
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = K
		goto a
	}
	goto g
l:
	s = 0
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	if j != 0 {
		goto q
	}
	E = S
r:
	F = 0
	n = Fn3700(m, h, E, 1, F, F)
	a = m.M
	if n != 0 {
		goto s
	}
	f = -1
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		o = f
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		o = f
		goto c
	}
	Fn2323(m, h)
	a = m.M
	o = f
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = s
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = s
		goto e
	}
	Fn2323(m, n)
	a = m.M
	f = s
	goto e
q:
	E = j
	goto r
}
func Fn3538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ai = Fn4626(m, 16841078, l2, 1, 2)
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
	b = Fn509(m, aj)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
	a = m.M
h:
	if l != -1 {
		n = l
		goto i
	}
l:
	F = 0
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	ay = Fn4454(m, ax, 16830940, o)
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
		am = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, am, 16928100)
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
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aq, 16800745)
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
	if R != 19646544 {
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
		aB = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, aB, 16876140)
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
	aP = Fn3540(m, l0, ag, u-ag, aO)
	a = m.M
	i = aP
	goto a
u:
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if aK&16 != 0 {
		goto I
	}
	Fn4503(m, 16937790, 2441)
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
	g = Fn3297(m, T, Z)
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
func Fn3634(m *base.Module, l0 int32) {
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
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	p = K + 3824
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = L + -1
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = N & 1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 19619644 {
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
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = *(*int32)(unsafe.Add(a, uint32(b+180)))
	r = R + -1
	g = Q + r*28
	s = g + 91548
	if 10 < uint32(r) {
		goto e
	}
	t = g + 97240
f:
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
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
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 19619644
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
	Fn2323(m, d)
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
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	E = Z + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + -1
m:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	F = ab + 3752
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G < 1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + -1
n:
	Fn2592(m, l0+(z<<17>>31-base.B2i32(z&24 != 0))<<3)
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
func Fn3993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, x, h, y, e, i, j, k, z, A, B, C, b, c, l int32
	var n, o, p, q, r, g, s, D, t, E, u, v, d int32
	_ = C
	w = m.G0
	f = w - 16
	m.G0 = f
	if uint32(l2+-1) < 2 {
		goto b
	}
	x = Fn4626(m, 16784110, l2, 1, 2)
	a = m.M
	if x != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = f + 16
	return d
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		e = 0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = y
c:
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k != 0 {
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = Fn4454(m, B, 16837169, f)
	a = m.M
	d = A
	goto a
e:
	b = m.T0[k].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b == 0 {
		d = 0
		goto a
	}
	if e == 0 {
		d = b
		goto a
	}
	c = Fn4588(m, 19607888)
	a = m.M
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
h:
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = c + -4
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | D&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	t = o + 3824
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = g
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = c
		goto a
	}
	Fn2323(m, b)
	a = m.M
	d = c
	goto a
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = Fn4625(m, l1, l2, c, l3, 19653676, 1, 2, c, c, b+8)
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
	if l != 19619644 {
		goto f
	}
e:
	r = Fn2873(m, g, 19703192, 0)
	a = m.M
	h = r
g:
	if h != 0 {
		d = h
		goto a
	}
	i = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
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
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = Fn4454(m, y, 16920166, b)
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
	s = Fn2876(m, g, 19703192, l, 0)
	a = m.M
	h = s
	goto g
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn2581(m, G, d<<2)
	a = m.M
	if p != 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	I = Fn1228(m, H)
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
	U = Fn4148(m, b, T+1)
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
func Fn4241(m *base.Module, l0 int32) {
	a := m.M
	var J, K, s, L, N, O, c, t, b, g, P, u, v, Q, h, R int32
	var d, w, i, S, j, k, T, e, U, V, l, W, X, n, Y, x int32
	var o, Z, aa, y, z, p, A, ab, B, q, ac, C, r, D, E, F int32
	var ad, ae, G, f, H, I int32
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	s = K + 88
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+56))))
	if N != 1 {
		b = 0
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	c = *(*int32)(unsafe.Add(a, uint32(O+28)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		b = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
	b = c
d:
	g = l0 + 48
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn4239(m, P)
	a = m.M
	u = l0 + 52
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	Q = *(*int32)(unsafe.Add(a, uint32(v+8)))
	h = Q + -1
	if h < 0 {
		goto h
	}
	R = *(*int32)(unsafe.Add(a, uint32(v+12)))
	d = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	w = 16792353
	i = 16797582
	if d == 0 {
		e = i
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if S != 19576388 {
		e = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if j == 0 {
		e = i
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if k == 0 {
		goto i
	}
	T = Fn9534(m, w, k)
	a = m.M
	if T != 0 {
		goto e
	}
	l = j
f:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	X = Fn515(m, W, h)
	a = m.M
	if !(-1 < X) {
		n = 0
		Y = m.G0
		x = 16
		o = Y - x
		m.G0 = o
		*(*int32)(unsafe.Add(a, uint32(o)+12)) = n
		Fn4472(m, 16867495, n, n)
		a = m.M
		m.G0 = o + x
	}
	if b == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+28)))
	y = aa + 32
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		A = z
		goto g
	}
	p = Fn1692(m, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y))) = p
	if p != 0 {
		A = p
		goto g
	}
	B = -1
j:
	if !(-1 < B) {
		q = 0
		ac = m.G0
		C = 16
		r = ac - C
		m.G0 = r
		*(*int32)(unsafe.Add(a, uint32(r)+12)) = q
		Fn4472(m, 16912141, q, q)
		a = m.M
		m.G0 = r + C
	}
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
	Fn2323(m, b)
	a = m.M
b:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	G = ae + 88
	f = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = L
	if f == ad {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	if I != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	return
h:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if b == D {
		goto b
	}
	goto k
a:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, V, e)
	a = m.M
	l = U
	goto f
e:
	e = 16898171
	goto a
i:
	if w == k {
		l = j
		goto f
	}
	goto e
g:
	ab = Fn1701(m, A, b)
	a = m.M
	B = ab >> 31
	goto j
}
func Fn4287(m *base.Module) int32 {
	a := m.M
	var j, d, e, E, F, k, l, g, n, o, G, H, p, q, c, r int32
	var I, b, h, s, t, u, v, w, x, y, z, A, i, B, J, C int32
	var K, f int32
	var D int64
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	if e == j {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = F + -1
	Fn2386(m, e)
	a = m.M
	b = e
d:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = D
	*(*int64)(unsafe.Add(a, uint32(b+8))) = D
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	s = h + 114792
	t = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	if 1073741823 < t {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114]))) = t + 1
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
	Fn2323(m, b)
	a = m.M
	return 0
a:
	return f
c:
	k = 19655200
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[110]))
	n = *(*int32)(unsafe.Add(a, _consts[111]))
	if g&4 == l {
		q = n
		goto g
	}
	o = *(*int32)(unsafe.Add(a, _consts[112]))
	G = *(*int32)(unsafe.Add(a, uint32(o+16)))
	H = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = G + H
	q = n + p<<2 + (p+3)&-4 + 4
g:
	c = Fn4589(m, q, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != l))<<3)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[113])) = r + 1
h:
	Fn2386(m, c)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, _consts[110])))
	if I&4 == 0 {
		goto b
	}
	Fn2054(m, c, k)
	a = m.M
b:
	if c == 0 {
		f = j
		goto a
	}
	b = c
	goto d
f:
	x = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn4325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, c, f, r, g, e, h, i, j, k, s int32
	var t, u, v, d int32
	_ = q
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 19655544 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
		c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		r = Fn4681(m, c, l1, b+12)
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
				Fn2323(m, c)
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
				t = *(*int32)(unsafe.Add(a, _consts[5]))
				u = *(*int32)(unsafe.Add(a, _consts[1]))
				Fn4458(m, u, t, l1)
				a = m.M
				d = s
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[3]))
		q = Fn4454(m, p, 16959637, b)
		a = m.M
		d = o
	}
	m.G0 = b + 16
	return d
}
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, d, e, k, b, r, G, h, H, i, I, s, j, J, l, c int32
	var t, u, v, w, n, x, y, z, o, A, B, K, f, C, L, N int32
	var p, O, P, Q, g, D, E, q int32
	_, _ = P, Q
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 == 0 {
		goto d
	}
	e = Fn2333(m, l2)
	a = m.M
	if e != 0 {
		goto g
	}
	q = -1
e:
	m.G0 = d + 16
	return q
d:
	q = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	k = 0
	b = Fn3380(m, e, d+12)
	a = m.M
	if b == k {
		g = k
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b&3 == 0 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G != 0 {
		goto h
	}
	C = b - b
i:
	if r == C {
		goto j
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, N, 16842831)
	a = m.M
	g = L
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
	Fn2323(m, e)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	q = -1
	goto e
j:
	p = Fn2575(m, r+1)
	a = m.M
	if p != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = Fn1228(m, O)
	a = m.M
	g = k
	goto c
b:
	C = f - b
	goto i
a:
	t = c + -5
	u = c + -4
m:
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto m
	}
	z = w
	o = n
n:
	A = 1
	B = z + A
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 0 {
		z = B
		o = o + A
		goto n
	}
	f = B
	goto b
h:
	h = b + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		f = i
		goto b
	}
	s = 3
	j = b + s
	if j&s == 0 {
		c = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		f = j
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	c = l
	goto a
l:
	Q = Fn9535(m, p, b)
	a = m.M
	g = p
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto d
}
func Fn4372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, h, aa, x, ab, u, i, y, z, A, ac, d, o, ad, ae, af int32
	var ag, p, ah, ai, aj, ak, B, al, am, C, an, ao, D, ap, aq, ar int32
	var as, e, E, b, F, G, at, au, H, av, f, q, I, j, aw, ax int32
	var r, J, K, L, N, O, v, P, ay, az, s, c, t, k, Q, R int32
	var S, w, T, aA, aB, aC, aD, aE, aF, U, l, V, W, X, Y, n int32
	var g int32
	_, _, _ = ag, ak, aD
	Z = m.G0
	h = Z - 16
	m.G0 = h
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 19605664 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	x = 0
	ab = m.G0
	u = ab - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	i = Fn3324(m, 16959468, h)
	a = m.M
	if i == x {
		goto d
	}
	Fn4368(m, l0, x, 0, i)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2323(m, i)
	a = m.M
d:
	m.G0 = u + 16
	g = -1
a:
	m.G0 = h + 16
	return g
k:
	A = -1
	ac = m.G0
	d = ac - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&32 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	ag = Fn4459(m, l0, af, 16959994, d+16)
	a = m.M
	e = -1
b:
	m.G0 = d + 32
	if -1 < e {
		goto l
	}
	E = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = 16905030
	G = Fn9540(m, F)
	a = m.M
	if -1 < G {
		goto m
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, au, 16876201)
	a = m.M
	f = at
n:
	if f == 0 {
		goto e
	}
	q = Fn4461(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I != -5524 {
		goto o
	}
	Fn4479(m)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, _consts[3]))
	r = ax
f:
	Fn4458(m, l0, r, f)
	a = m.M
	Fn4486(m, l0, q)
	a = m.M
	if b == 0 {
		goto q
	}
	J = Fn4461(m, l0)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
r:
	Fn1185(m, J, b)
	a = m.M
	Fn4451(m, l0, J)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto e
	}
	Fn2323(m, f)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		g = A
		goto a
	}
	v = -1
	P = O + v
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = v
		goto a
	}
	Fn2323(m, b)
	a = m.M
	g = v
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	az = m.G0
	s = az - 16
	m.G0 = s
	c = Fn5101(m, ay, 6)
	a = m.M
	if c != 0 {
		goto s
	}
	t = Fn4461(m, l0)
	a = m.M
	k = Fn3310(m, 16929077)
	a = m.M
	if k == 0 {
		goto g
	}
	Fn4368(m, l0, t, 0, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	Fn2323(m, k)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		n = -1
		goto c
	}
	w = -1
	T = S + w
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T == 0 {
		X = w
		Y = t
		goto i
	}
	n = w
c:
	m.G0 = s + 16
	if n < 0 {
		g = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1759
	g = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if p == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		aj = *(*int32)(unsafe.Add(a, _consts[3]))
		ak = Fn4459(m, l0, aj, 16959970, d)
		a = m.M
		e = -1
		goto b
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if B == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if !(al < 1) {
		am = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4466(m, l0, am, 16924740)
		a = m.M
		e = -1
		goto b
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if C == 0 {
		goto v
	}
	an = Fn2007(m, C)
	a = m.M
	if !(an < 1) {
		ao = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4466(m, l0, ao, 16924732)
		a = m.M
		e = -1
		goto b
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if D == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if !(ap < 1) {
		aq = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4466(m, l0, aq, 16925058)
		a = m.M
		e = -1
		goto b
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	as = Fn1013(m, l0, ar, 0, o, p)
	a = m.M
	e = as >> 31
	goto b
m:
	H = 0
	av = Fn3308(m, F, G, 1, H, H)
	a = m.M
	f = av
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[116])))
	if j == 0 {
		goto p
	}
	if q == 0 {
		r = j
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aw != j {
		r = j
		goto f
	}
	Fn4451(m, l0, q)
	a = m.M
	r = j
	goto f
i:
	Fn2323(m, Y)
	a = m.M
	n = X
	goto c
s:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&8 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = Fn4454(m, aC, 16959418, s)
	a = m.M
	l = -1
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		n = l
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		n = l
		goto c
	}
	X = l
	Y = c
	goto i
x:
	aE = Fn4364(m, l0, c, 8, 1758, l2)
	a = m.M
	if !(0 <= aE) {
		l = -1
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF != 0 {
		goto y
	}
	U = -1
z:
	l = U
	goto j
y:
	U = 0
	goto z
}
func Fn4397(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, b, A, B, c, d, r, i, s, t, u, j, C, k, l, v int32
	var n, w, x, y, o, D, p, q, E, F, W, e, G, X, Y, H int32
	var I, Z, f, J, aa, ab, K, L, ac, g, N, ad, ae, O, P, af int32
	var ag, Q, ah, R, z, S, ai, aj, T, ak, U, h int32
	V = m.G0
	b = V - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != 0 {
		goto f
	}
	c = A
g:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if i == 0 {
		k = r
		l = i
		goto b
	}
	if i != r&255 {
		k = r
		l = i
		goto b
	}
	s = d + 1
	t = 16811201
h:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j == 0 {
		k = u
		l = j
		goto b
	}
	C = 1
	if j == u&255 {
		s = s + C
		t = t + C
		goto h
	}
	k = u
	l = j
b:
	if l-k&255 == 0 {
		goto d
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if n == 0 {
		p = v
		q = n
		goto c
	}
	if n != v&255 {
		p = v
		q = n
		goto c
	}
	w = d + 1
	x = 16942192
i:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if o == 0 {
		p = y
		q = o
		goto c
	}
	D = 1
	if o == y&255 {
		w = w + D
		x = x + D
		goto i
	}
	p = y
	q = o
c:
	if q-p&255 == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if E == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	F = b + 32
	W = m.G0
	e = W - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = F
	G = e + 12
	Fn3245(m, G)
	a = m.M
	X = Fn3325(m, G, 16834842, F)
	a = m.M
	if -1 < X {
		goto k
	}
	Fn3249(m, e+12)
	a = m.M
	H = 0
l:
	m.G0 = e + 48
	h = H
a:
	m.G0 = b + 48
	return h
e:
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z != 0 {
		goto m
	}
	h = 19619644
	goto a
f:
	c = B
	goto g
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if L == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	ac = m.G0
	g = ac - 48
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b
	N = g + 12
	Fn3245(m, N)
	a = m.M
	ad = Fn3325(m, N, 16834845, b)
	a = m.M
	if -1 < ad {
		goto o
	}
	Fn3249(m, g+12)
	a = m.M
	O = 0
p:
	m.G0 = g + 48
	h = O
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
	I = b + 16
	Z = m.G0
	f = Z - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = I
	J = f + 12
	Fn3245(m, J)
	a = m.M
	aa = Fn3325(m, J, 16832626, I)
	a = m.M
	if -1 < aa {
		goto q
	}
	Fn3249(m, f+12)
	a = m.M
	K = 0
r:
	m.G0 = f + 48
	h = K
	goto a
k:
	Y = Fn3264(m, e+12)
	a = m.M
	H = Y
	goto l
q:
	ab = Fn3264(m, f+12)
	a = m.M
	K = ab
	goto r
n:
	P = Fn9540(m, c)
	a = m.M
	if -1 < P {
		goto s
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ag, 16876201)
	a = m.M
	R = af
t:
	h = R
	goto a
o:
	ae = Fn3264(m, g+12)
	a = m.M
	O = ae
	goto p
s:
	Q = 0
	ah = Fn3308(m, c, P, 1, Q, Q)
	a = m.M
	R = ah
	goto t
m:
	S = Fn9540(m, z)
	a = m.M
	if -1 < S {
		goto u
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aj, 16876201)
	a = m.M
	U = ai
v:
	h = U
	goto a
u:
	T = 0
	ak = Fn3308(m, z, S, 1, T, T)
	a = m.M
	U = ak
	goto v
}
func Fn4479(m *base.Module) {
	a := m.M
	var c, g, d, b, e, f int32
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + 88
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = c
	if b == c {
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
	return
}
func Fn4490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, A, d, j, B, C, c, k, l, f, n, D, o, g, p int32
	var q, r, s, h, t, u, v, w, x, i, y, z int32
	e = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	A = m.G0
	d = A - 48
	m.G0 = d
	j = d + 12
	Fn3245(m, j)
	a = m.M
	B = Fn3325(m, j, l2, l3)
	a = m.M
	if -1 < B {
		C = Fn3264(m, d+12)
		a = m.M
		c = C
	} else {
		Fn3249(m, d+12)
		a = m.M
		c = 0
	}
	m.G0 = d + 48
	if c == 0 {
	} else {
		Fn4458(m, l0, l1, c)
		a = m.M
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
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(f+32))) = uint8(D)
	o = f + 28
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = b
	if g == 0 {
	} else {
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
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	}
	s = f + 24
	h = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = b
	if h == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = u
			if u != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		if w != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	x = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	if i == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = z
			if z != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	return
}
func Fn4527(m *base.Module, l0 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[119])))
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
	b = Fn2580(m, 1, 56)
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
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	y = Fn1228(m, x)
	a = m.M
	p = -1
	goto c
}
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, r, 16791540)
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
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	e = *(*int32)(unsafe.Add(a, uint32(o+l1<<2)+uint32(_consts[120])))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		b = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	b = e
	goto a
d:
	n = Fn1784(m, l1)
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
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = Fn4454(m, k, 17013586, c)
	a = m.M
	b = f
	goto a
}
func Fn4677(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, B, i, f, j, k, C, D, l, n, b, o, E, p, q, r int32
	var s, t, g, u, F, v, G, c, w, d, x, y, e, z, A int32
	h = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	i = 19657844
	f = *(*int32)(unsafe.Add(a, _consts[121]))
	j = *(*int32)(unsafe.Add(a, _consts[122]))
	if f&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[123]))
		C = *(*int32)(unsafe.Add(a, uint32(k+16)))
		D = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = C + D
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4589(m, n, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[124]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[124])) = o + 1
		}
		Fn2386(m, b)
		a = m.M
		E = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
		if E&4 == 0 {
		} else {
			Fn2054(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		p = 0
		base.MemoryFill(m, b+8, p, int32(128))
		q = *(*int32)(unsafe.Add(a, _consts[12]))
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
func Fn4748(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, p, G, d, H, j, I, J, K, k, q, L, f, r, s, l int32
	var N, h, t, u, b, v, g, w, x, y, i, n, c, z, A, B int32
	var C, o, O, D, P, E, Q, R, e int32
	F = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	G = m.G0
	d = G - 16
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	j = *(*int32)(unsafe.Add(a, uint32(H+3848)))
	if j != 0 {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4466(m, p, J, 16820272)
	a = m.M
	b = I
b:
	m.G0 = d + 16
	if b == 0 {
		e = F
		goto a
	}
	v = 0
	g = Fn3633(m, 19649256, b, v)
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
	Fn2323(m, b)
	a = m.M
e:
	if g == 0 {
		e = v
		goto a
	}
	y = 0
	i = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if i == 19619644 {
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
	Fn2323(m, g)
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
	Fn2323(m, c)
	a = m.M
	return c
a:
	return e
h:
	K = Fn510(m, j, l0, d+12)
	a = m.M
	if K < 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if k == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if q == 19619052 {
		b = k
		goto b
	}
	L = Fn2866(m, q, 19619052)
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
	Fn2323(m, f)
	a = m.M
d:
	l = Fn2262(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	if l == 0 {
		goto c
	}
	N = Fn512(m, j, l0, l)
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
	Fn2323(m, h)
	a = m.M
c:
	b = 0
	goto b
j:
	o = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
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
	R = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, R, 16899713)
	a = m.M
	e = Q
	goto a
}
func Fn4774(m *base.Module, l0 int32) int32 {
	a := m.M
	var u, c, k, f, g, v, w, h, l, n, o, p, i, d, x, q int32
	var y, r, s, b, z, A, t, B, e, C, D, j int32
	_ = z
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	if u != 0 {
		C = *(*int32)(unsafe.Add(a, _consts[23]))
		D = Fn9480(m, C)
		a = m.M
		Fn5228(m, D, 1, 16938740, 17020672, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = 0
		k = 2
		for {
			f = k + -1
			g = c + 8
			v = *(*int32)(unsafe.Add(a, uint32(l0+c)))
			if v != 0 {
				c = g
				k = f
				continue
			}
			break
			break
		}
		if f == 1 {
			e = 0
		} else {
			j = 0
			w = *(*int32)(unsafe.Add(a, _consts[126]))
			h = j
			l = j - f
			n = c + j
			for {
				o = l + 1
				p = 8
				i = n + p
				d = h + p
				x = *(*int32)(unsafe.Add(a, uint32(w+h)))
				if x != 0 {
					h = d
					l = o
					n = i
					continue
				}
				break
				break
			}
			q = -1
			if 536870910 < uint32(o) {
				e = q
			} else {
				y = *(*int32)(unsafe.Add(a, _consts[127]))
				r = 1
				if uint32(r) < uint32(i) {
					s = i
				} else {
					s = r
				}
				b = Fn9583(m, y, s)
				a = m.M
				if b == 0 {
					e = q
				} else {
					z = 0
					A = *(*int32)(unsafe.Add(a, _consts[127]))
					t = *(*int32)(unsafe.Add(a, _consts[126]))
					if A == t {
					} else {
						if d == 0 {
						} else {
							base.MemoryCopy(m, b, t, d)
						}
					}
					if g == 0 {
					} else {
						base.MemoryCopy(m, b+d+-8, l0, g)
					}
					B = 0
					*(*int32)(unsafe.Add(a, _consts[126])) = b
					*(*int32)(unsafe.Add(a, _consts[127])) = b
					e = B
				}
			}
		}
		return e
	}
}
func Fn4776(m *base.Module) int32 {
	a := m.M
	var d, p, g, h, K, L, q, e, r, s, t, u, j, v, N, w int32
	var O, b, x, y, k, l, z, P, Q, A, R, c, B, C, S, T int32
	var D, U, E, n, V, W, o, i, F, G, H, I, J, f int32
	d = 0
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[12]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	if h == p {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = L + -1
	Fn2386(m, h)
	a = m.M
	e = h
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = e + -4
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | N&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	w = r + 3824
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	b = e
j:
	if b == 0 {
		f = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto b
	}
	k = y
	l = x + 8
k:
	z = Fn9540(m, k)
	a = m.M
	if -1 < z {
		goto l
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Q, 16876201)
	a = m.M
	c = P
m:
	if c != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		goto c
	}
	f = d
a:
	return f
o:
	b = p
	goto j
h:
	q = Fn4588(m, 19608672)
	a = m.M
	if q == 0 {
		goto o
	}
	e = q
	goto i
b:
	f = b
	goto a
p:
	if 1073741823 < i {
		goto d
	}
	I = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J != 0 {
		k = J
		l = l + 8
		goto k
	}
	goto b
c:
	Fn2323(m, b)
	a = m.M
	return 0
n:
	if c == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if T&33554432 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
q:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	E = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if U <= n {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(V+n<<2))) = c
	o = 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < o {
		goto p
	}
	if 1073741823 < i {
		goto g
	}
	F = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	Fn2323(m, c)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		f = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		f = d
		goto a
	}
	goto c
l:
	A = 0
	R = Fn3308(m, k, z, 1, A, A)
	a = m.M
	c = R
	goto m
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	o = -1
	goto f
r:
	W = Fn1700(m, b, c)
	a = m.M
	o = W
	goto f
}
func Fn4788(m *base.Module, l0 int32) int32 {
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
	t = Fn1692(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = t
	if t == k {
		c = k
	} else {
		u = Fn5097(m, b+12)
		a = m.M
		p = *(*int32)(unsafe.Add(a, uint32(b)+40))
		v = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = w
			if w != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if x == 0 {
			c = u
		} else {
			Fn2582(m, x)
			a = m.M
			c = u
		}
	}
	m.G0 = b + 48
	if c != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if ae != 19578504 {
			af = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(e)+16)) = af
			r = 0
			ag = *(*int32)(unsafe.Add(a, _consts[3]))
			ah = Fn4454(m, ag, 16798471, e+16)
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
					Fn2323(m, c)
					a = m.M
					d = r
				}
			}
		} else {
			d = c
		}
	} else {
		y = 0
		V = *(*int32)(unsafe.Add(a, _consts[1]))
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
					Fn2323(m, n)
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
		Fn3245(m, C)
		a = m.M
		X = Fn3325(m, C, 16922611, e)
		a = m.M
		if -1 < X {
			Y = Fn3264(m, f+12)
			a = m.M
			g = Y
		} else {
			Fn3249(m, f+12)
			a = m.M
			g = 0
		}
		m.G0 = f + 48
		if g == 0 {
			I = 0
			ab = *(*int32)(unsafe.Add(a, _consts[1]))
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
						Fn2323(m, o)
						a = m.M
					}
				}
			}
			l = 0
			N = *(*int32)(unsafe.Add(a, _consts[1]))
			ac = *(*int32)(unsafe.Add(a, _consts[128]))
			j = Fn4499(m, N, ac, l, q, l, l)
			a = m.M
			if j == l {
			} else {
				ad = *(*int32)(unsafe.Add(a, uint32(j+4)))
				Fn4458(m, N, ad, j)
				a = m.M
				O = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < O {
				} else {
					P = O + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = P
					if P != 0 {
					} else {
						Fn2323(m, j)
						a = m.M
					}
				}
			}
			d = l
		} else {
			h = 0
			D = *(*int32)(unsafe.Add(a, _consts[1]))
			Z = *(*int32)(unsafe.Add(a, _consts[128]))
			i = Fn4499(m, D, Z, g, q, h, h)
			a = m.M
			if i == h {
			} else {
				aa = *(*int32)(unsafe.Add(a, uint32(i+4)))
				Fn4458(m, D, aa, i)
				a = m.M
				E = *(*int32)(unsafe.Add(a, uint32(i)))
				if 1073741823 < E {
				} else {
					F = E + -1
					*(*int32)(unsafe.Add(a, uint32(i))) = F
					if F != 0 {
					} else {
						Fn2323(m, i)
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
					Fn2323(m, g)
					a = m.M
					d = h
				}
			}
		}
	}
	m.G0 = e + 32
	return d
}
func Fn4830(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, o, f, g, O, P, p, d, q, r, s, t, i, u, Q, v int32
	var R, b, S, w, j, k, x, T, U, y, V, c, z, A, B, W int32
	var X, C, Y, D, l, Z, aa, n, E, F, G, H, I, J, K, L int32
	var N, e int32
	h = 0
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	if g == o {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))) = P + -1
	Fn2386(m, g)
	a = m.M
	d = g
i:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[12]))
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
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	if w == S {
		goto b
	}
	j = w
	k = 19851636
k:
	x = Fn9540(m, j)
	a = m.M
	if -1 < x {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, U, 16876201)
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
	p = Fn4588(m, 19608672)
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
	Fn2323(m, c)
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
	Fn2323(m, J)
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
	Fn2323(m, b)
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
	V = Fn3308(m, j, x, 1, y, y)
	a = m.M
	c = V
	goto m
e:
	Fn4503(m, 16937432, 569)
	a = m.M
	n = -1
	goto f
r:
	aa = Fn1700(m, b, c)
	a = m.M
	n = aa
	goto f
}
func Fn4847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, X, u, i, v, j, k, w, x, y, l, z, Y, A, n, o int32
	var p, Z, aa, c, ab, ac, ad, B, ae, f, C, b, af, ag, ah, d int32
	var ai, aj, ak, D, al, E, q, am, F, g, G, H, I, an, ao, ap int32
	var J, aq, ar, as, at, r, e, K, L, au, av, h, N, O, P, Q int32
	var R, s, S, T, aw, U, V, W int32
	_, _, _ = ae, al, at
	if l2 == 2 {
		goto i
	}
	t = 2
	X = Fn4626(m, 16897963, l2, t, t)
	a = m.M
	if X == 0 {
		return 0
	}
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if i == 19578504 {
		f = u
		goto d
	}
	v = 19578504
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto j
	}
	k = i
k:
	if k != v {
		goto l
	}
	o = 1
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if o != 0 {
		f = p
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, _consts[130]))
	aa = m.G0
	c = aa - 16
	m.G0 = c
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	if p != 19619644 {
		goto m
	}
	B = 16896318
n:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16983339
	*(*int32)(unsafe.Add(a, uint32(c))) = 16897963
	ae = Fn4454(m, ab, 16823403, c)
	a = m.M
	m.G0 = c + 16
	return 0
d:
	C = 4
	b = *(*int32)(unsafe.Add(a, uint32(l1+C)))
	af = *(*int32)(unsafe.Add(a, uint32(b+C)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+87))))
	if ag&16 != 0 {
		goto o
	}
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	if b != 19619644 {
		goto p
	}
	D = 16896318
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(d))) = 16897963
	al = Fn4454(m, ai, 16823403, d)
	a = m.M
	m.G0 = d + 16
	return 0
a:
	o = n
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if y < 1 {
		n = x
		goto a
	}
	l = j + 16
	z = y
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y == v {
		goto s
	}
	A = z + -1
	if A == 0 {
		n = x
		goto a
	}
	l = l + 4
	z = A
	goto r
t:
	n = 0
	goto a
l:
	w = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if w != 0 {
		k = w
		goto k
	}
	goto t
s:
	o = 1
	goto e
m:
	ac = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+12)))
	B = ad
	goto n
o:
	E = f + 80
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	am = m.G0
	F = 16
	g = am - F
	m.G0 = g
	G = 4
	H = *(*int32)(unsafe.Add(a, uint32(b+G)))
	I = *(*int32)(unsafe.Add(a, uint32(q+G)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if an&F == 0 {
		goto f
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if ao&16 == 0 {
		goto f
	}
	if q != b {
		goto u
	}
	r = 0
g:
	m.G0 = g + 16
	if r == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(E)))
	K = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = K + 1
v:
	L = f + 80
	au = *(*int32)(unsafe.Add(a, uint32(L)))
	av = Fn3442(m, au, e)
	a = m.M
	if av != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = N + 1
w:
	*(*int32)(unsafe.Add(a, uint32(f+80))) = b
	if h == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = P
	if P != 0 {
		goto c
	}
	Fn2323(m, h)
	a = m.M
c:
	Q = *(*int32)(unsafe.Add(a, uint32(f+12)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if R < 1 {
		goto h
	}
	s = Q + 16
	S = R
x:
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if aw != 19578504 {
		goto y
	}
	Fn4848(m, T, e, b)
	a = m.M
y:
	U = S + -1
	if U != 0 {
		s = s + 4
		S = U
		goto x
	}
h:
	V = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < V {
		goto b
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	return 19619644
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	D = ak
	goto q
f:
	J = 12
	aq = *(*int32)(unsafe.Add(a, uint32(H+J)))
	ar = *(*int32)(unsafe.Add(a, uint32(I+J)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aq
	as = *(*int32)(unsafe.Add(a, _consts[3]))
	at = Fn4454(m, as, 16831626, g)
	a = m.M
	r = -1
	goto g
u:
	ap = Fn3443(m, q, b)
	a = m.M
	r = ap
	goto g
}
func Fn4857(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, i, d, u, v, w, c, x, y, j, e, k, l, z, A int32
	var n, B, o, g, C, p, D, E, F, G, q, f, r, s int32
	var h int64
	_, _, _ = w, z, E
	t = m.G0
	b = t - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(i)+4))
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	switch u {
	case 0:
		goto f
	case 1:
		c = 16854268
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 4:
		goto i
	case 5:
		goto j
	case 6:
		goto k
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	w = Fn4454(m, v, 16855399, b)
	a = m.M
b:
	m.G0 = b + 48
	return
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	q = G + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = d
	if f == F {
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
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = Fn4454(m, D, p, b+16)
	a = m.M
	goto b
f:
	if d != 0 {
		goto l
	}
	p = 0
	goto e
a:
	if d == 0 {
		p = c
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = y + 88
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = d
	if e == x {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	n = b + 32
	B = m.G0
	o = 16
	g = B - o
	m.G0 = g
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = n
	Fn4490(m, C, A, c, n)
	a = m.M
	m.G0 = g + o
	goto b
g:
	c = 16854387
	goto a
k:
	c = 16899477
	goto a
j:
	c = 16899421
	goto a
i:
	c = 16882847
	goto a
h:
	c = 16798720
	goto a
}
func Fn4904(m *base.Module, l0 int32) {
	a := m.M
	var A, b, n, B, o, e, C, c, d, D, p, f, E, g, q, F int32
	var h, G, r, H, s, i, I, t, J, u, j, K, v, L, w, k int32
	var N, x, y, O, z, l, P int32
	A = m.G0
	b = A - 64
	m.G0 = b
	if l0 != 0 {
		n = 0
		B = m.G0
		o = 16
		e = B - o
		m.G0 = e
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
		C = *(*int32)(unsafe.Add(a, _consts[23]))
		Fn5580(m, 19721924, C, 17031048, n)
		a = m.M
		m.G0 = e + o
		c = l0
		for {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d == 39 {
				v = 0
				L = m.G0
				w = 16
				k = L - w
				m.G0 = k
				*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
				N = *(*int32)(unsafe.Add(a, _consts[23]))
				Fn5580(m, 19721924, N, 17029374, v)
				a = m.M
				m.G0 = k + w
				c = c + 4
				continue
			}
			if d == 0 {
				break
			}
			if 94 < uint32(d+-32) {
				if 255 < uint32(d) {
					if uint32(d) < 65536 {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
						t = b + 48
						J = m.G0
						u = 16
						j = J - u
						m.G0 = j
						*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
						K = *(*int32)(unsafe.Add(a, _consts[23]))
						Fn5580(m, 19721924, K, 16782056, t)
						a = m.M
						m.G0 = j + u
						c = c + 4
						continue
					}
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
					r = b + 32
					H = m.G0
					s = 16
					i = H - s
					m.G0 = i
					*(*int32)(unsafe.Add(a, uint32(i)+12)) = r
					I = *(*int32)(unsafe.Add(a, _consts[23]))
					Fn5580(m, 19721924, I, 16782049, r)
					a = m.M
					m.G0 = i + s
					c = c + 4
					continue
					continue
				}
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
				g = 16
				q = b + g
				F = m.G0
				h = F - g
				m.G0 = h
				*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
				G = *(*int32)(unsafe.Add(a, _consts[23]))
				Fn5580(m, 19721924, G, 16782063, q)
				a = m.M
				m.G0 = h + g
				c = c + 4
				continue
				continue
			}
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			D = m.G0
			p = 16
			f = D - p
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
			E = *(*int32)(unsafe.Add(a, _consts[23]))
			Fn5580(m, 19721924, E, 16938423, b)
			a = m.M
			m.G0 = f + p
			c = c + 4
			continue
			break
		}
		x = 17031048
	} else {
		x = 17005220
	}
	y = 0
	O = m.G0
	z = 16
	l = O - z
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Fn5580(m, 19721924, P, x, y)
	a = m.M
	m.G0 = l + z
	m.G0 = b + 64
	return
}
func Fn4942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, k, y, l, z, n, A, B, o, C, h, e, D, b, g, E int32
	var i, p, F, G, H, q, r, j, s, I, J, d, f, t, u, K int32
	var v, w, x int32
	_, _, _, _ = F, G, I, J
	c = *(*int32)(unsafe.Add(a, uint32(l0+l4*76+l5<<2)+uint32(_consts[131])))
	if c == 0 {
		goto b
	}
	k = l1 + 52
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l5
	l = l1 + 48
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if A&8 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+28)))
	o = *(*int32)(unsafe.Add(a, uint32(c+B)))
	if o != 0 {
		goto f
	}
e:
	C = Fn889(m, l1, c, l2, l3&7, 0)
	a = m.M
	f = C
g:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = y
	t = -1
	u = l1 + 48
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + t
	if f == 0 {
		x = t
		goto c
	}
	if f != 19659080 {
		goto h
	}
	return 1
c:
	return x
b:
	x = 0
	goto c
f:
	h = 0
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l2, l3, h)
	a = m.M
	D = m.G0
	b = D - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if e != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 0 {
		d = 0
		goto a
	}
j:
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	F = Fn4459(m, l1, p, 16854222, b+16)
	a = m.M
	d = i
a:
	m.G0 = b + 64
	f = d
	goto g
i:
	if g == 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	Fn2323(m, e)
	a = m.M
d:
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	I = Fn4489(m, l1, s, 16794399, b+48)
	a = m.M
	d = j
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	G = Fn4459(m, l1, p, 16854176, b)
	a = m.M
	d = i
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	J = Fn4489(m, l1, s, 16794356, b+32)
	a = m.M
	d = j
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto b
	}
	Fn2323(m, f)
	a = m.M
	goto b
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, e, q, r, i, s, j, k, f, c, t, l, u, g, h int32
	var n, o, v, w, d int32
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if e < l2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, q, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == r {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	g = t
g:
	h = int32(1) << (uint(g) % 32)
	n = 0
	o = Fn4942(m, s, i, b+8, -2147483646, base.I32_extend8_s(g), n)
	a = m.M
	if o == n {
		goto c
	}
	if 0 <= o {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	u = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[132]))))
	g = u + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = v & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	goto c
}
func Fn4963(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, b, e, q, r, i, s, j, k, f, c, t, l, u, g, n int32
	var h, o, v, w, d int32
	p = m.G0
	b = p - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	if e < l2 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, q, 16884651)
	a = m.M
	d = e
a:
	m.G0 = b + 16
	return d
d:
	r = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = Fn1784(m, l2)
	a = m.M
	if k == r {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	if j&255 == 0 {
		goto b
	}
	f = j
e:
	c = f & 255
	if 15 < uint32(c) {
		goto f
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))))
	g = t
g:
	n = 1
	h = n << (uint(g) % 32)
	o = Fn4942(m, s, i, b+8, -2147483646, base.I32_extend8_s(g), n)
	a = m.M
	if o == 0 {
		goto c
	}
	if 0 <= o {
		goto h
	}
	d = -1
	goto a
b:
	d = 0
	goto a
f:
	l = 4
	u = int32(*(*int8)(unsafe.Add(a, uint32(int32(uint32(c)>>(uint(l)%32)))+uint32(_consts[132]))))
	g = u + l
	goto g
c:
	if c != h&255 {
		f = int32(int64(f) ^ int64(h))
		goto e
	}
	goto b
h:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = v & int32(int64(h)^int64(int32(-1)))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	goto c
}
func Fn5035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, i, t, u, j, f, v, g, w, k, x, l, y, n, c, o int32
	var p, h, z, A, q, d, r, s, b int32
	e = 0
	i = -1
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	u = m.G0
	j = 16
	f = u - j
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
	v = Fn5582(m, t, 16901921, e, e)
	a = m.M
	m.G0 = f + j
	if v < 0 {
		b = i
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[133]))))
	if w == 4 {
		goto c
	}
	k = 0
	x = Fn5066(m, g+114052, 1889, k)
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
	z = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134]))) = base.B2i32(l1 != h) - base.B2i32(y != h) + z
	*(*int32)(unsafe.Add(a, uint32(n))) = l2
	A = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	if A != 0 {
		goto d
	}
	q = h
e:
	d = Fn4952(m, 6, q)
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
	Fn2323(m, c)
	a = m.M
	b = d
a:
	return b
d:
	q = 24607
	goto e
}
func Fn5126(m *base.Module, l0 int32, l1 int32) int32 {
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
	o = *(*int32)(unsafe.Add(f, _consts[4]))
	Fn4467(m, o, 16800365)
	f = m.M
	return -1
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, e, S, T, U, g, V, W, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, h, ag, i, j, k, l, n, o, ah, p, ai, b, aj int32
	var ak, al, am, q, an, ao, ap, r, aq, ar, s, as, at, t, au, av int32
	var aw, u, ax, c, ay, az, aA, aB, v, aC, aD, aE, w, aF, aG, x int32
	var aH, aI, y, aJ, z, aK, d, aL, aM, aN, aO, A, aP, aQ, aR, B int32
	var aS, aT, C, aU, aV, D, aW int32
	var E, aX, aY, F, aZ, a0, G, H, I, a1, a2, J, a3, a4, a5, a6 int64
	var a7, a8, K, a9, ba, L, bb, bc, bd, be, bf, bg, N, bh, bi, O int64
	var bj, bk, bl, bm, bn, bo, P int64
	Q = 0
	R = m.G0
	e = R - 80
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if S == Q {
		goto f
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = E
g:
	af = *(*int32)(unsafe.Add(a, _consts[143]))
	if af == 0 {
		goto h
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
d:
	m.G0 = e + 80
	return
f:
	T = 0
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(U)
	g = e + 64
	V = 19665168
	W = m.G0
	f = W - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, _consts[136]))
	Y = *(*int32)(unsafe.Add(a, _consts[137]))
	Z = *(*int32)(unsafe.Add(a, _consts[138]))
	aa = *(*int32)(unsafe.Add(a, _consts[139]))
	ab = *(*int32)(unsafe.Add(a, _consts[140]))
	if ab == T {
		goto i
	}
	base.MemoryCopy(m, V, int32(17278496), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[141])) = 8750607829840520312
i:
	Fn5450(m, f, 19674472)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto j
	}
	aX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aY
k:
	m.G0 = f + 16
	ae = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ae == 0 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[137])) = Y
	*(*int32)(unsafe.Add(a, _consts[138])) = Z
	*(*int32)(unsafe.Add(a, _consts[139])) = aa
	Fn5185(m, 19670984)
	a = m.M
	ad = Fn5698(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[136])) = X
	*(*int32)(unsafe.Add(a, _consts[142])) = ad
	*(*int32)(unsafe.Add(a, _consts[140])) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	goto k
h:
	h = e + 24
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag + -2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(e+52))) = j
	*(*int32)(unsafe.Add(a, uint32(e+40))) = j
	*(*int64)(unsafe.Add(a, uint32(e+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+44))) = 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if k == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e+28))) = k
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+32))) = l
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+36))) = n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e+56))) = o
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if ah != 0 {
		goto r
	}
	p = e + 24
	ai = m.G0
	b = ai - 80
	m.G0 = b
	if p != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+60))) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e+44))) = I
	*(*int64)(unsafe.Add(a, uint32(e+28))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e+52))) = 1
	*(*int64)(unsafe.Add(a, uint32(e+36))) = I
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967298
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+60))) = i
	*(*int64)(unsafe.Add(a, uint32(e+36))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e+32))) = i
	H = -1
	*(*int64)(unsafe.Add(a, uint32(e+52))) = H
	*(*int64)(unsafe.Add(a, uint32(e+44))) = H
	goto e
r:
	if l2 != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	u = e + 24
	ax = m.G0
	c = ax - 80
	m.G0 = c
	if u != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = c + 80
	goto d
s:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aj != 0 {
		goto v
	}
	ak = 0
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(al)
	Fn5269(m, b+24, 19665168)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != ak {
		*(*int32)(unsafe.Add(a, uint32(l0))) = q
		a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a2
		an = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
		goto a
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[143]))
	if ao != 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
	Fn5187(m, b+8, b+24, p)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = r
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a4
		aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
		goto a
	}
	Fn5193(m, b+8, b+24, 0)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = s
		a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
		as = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
		goto a
	}
	Fn5194(m, b+8, b+24)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
		au = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	*(*int64)(unsafe.Add(a, _consts[144])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
t:
	z = e + 24
	aK = m.G0
	d = aK - 80
	m.G0 = d
	if z != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16965301
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16783280
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = d + 80
	goto d
u:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if ay != 0 {
		goto x
	}
	az = 0
	aA = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(aA)
	Fn5269(m, c+24, 19665168)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != az {
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		ba = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ba
		aC = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
		goto b
	}
x:
	aD = *(*int32)(unsafe.Add(a, _consts[143]))
	if aD != 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
	Fn5187(m, c+8, c+24, u)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		bc = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bc
		aF = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
		goto b
	}
	Fn5193(m, c+8, c+24, e+8)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bd
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aG
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = x
		be = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = be
		aH = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
		goto b
	}
	Fn5194(m, c+8, c+24)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bf
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		bg = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
		aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
		goto b
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, _consts[144])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
w:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[135])))
	if aL != 0 {
		goto y
	}
	aM = 0
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[135])) = uint8(aN)
	Fn5269(m, d+24, 19665168)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bh
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aO
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if A != aM {
		*(*int32)(unsafe.Add(a, uint32(l0))) = A
		bi = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
		aP = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
		goto c
	}
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[143]))
	if aQ != 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[144])) = 1
	Fn5187(m, d+8, d+24, z)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bj
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		bk = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bk
		aS = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
		goto c
	}
	Fn5193(m, d+8, d+24, l2)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bl
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aT
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = C
		bm = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
		aU = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU
		goto c
	}
	Fn5194(m, d+8, d+24)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aV
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		bo = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
		aW = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
		goto c
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	*(*int64)(unsafe.Add(a, _consts[144])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	goto c
}
func Fn5237(m *base.Module, l0 int32) {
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
	aM = *(*int32)(unsafe.Add(a, _consts[145]))
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn4437(m, y+5524, 0)
	a = m.M
	aN = Fn5336(m)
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
								Fn2323(m, g)
								a = m.M
							}
						}
					}
					Fn2578(m, f)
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
	h = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31]))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = Q
			if Q != 0 {
			} else {
				Fn2323(m, h)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = 0
		R = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < R {
		} else {
			S = R + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			if S != 0 {
			} else {
				Fn2323(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = 0
		T = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < T {
		} else {
			U = T + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = U
			if U != 0 {
			} else {
				Fn2323(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = 0
		V = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < V {
		} else {
			W = V + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = W
			if W != 0 {
			} else {
				Fn2323(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = 0
		X = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < X {
		} else {
			Y = X + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = Y
			if Y != 0 {
			} else {
				Fn2323(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = 0
		Z = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < Z {
		} else {
			aa = Z + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = aa
			if aa != 0 {
			} else {
				Fn2323(m, n)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	if o == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = 0
		ab = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < ab {
		} else {
			ac = ab + -1
			*(*int32)(unsafe.Add(a, uint32(o))) = ac
			if ac != 0 {
			} else {
				Fn2323(m, o)
				a = m.M
			}
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	if p == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = 0
		ad = *(*int32)(unsafe.Add(a, uint32(p)))
		if 1073741823 < ad {
		} else {
			ae = ad + -1
			*(*int32)(unsafe.Add(a, uint32(p))) = ae
			if ae != 0 {
			} else {
				Fn2323(m, p)
				a = m.M
			}
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153]))) = 0
		af = *(*int32)(unsafe.Add(a, uint32(r)))
		if 1073741823 < af {
		} else {
			ag = af + -1
			*(*int32)(unsafe.Add(a, uint32(r))) = ag
			if ag != 0 {
			} else {
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	if s == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154]))) = 0
		ah = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < ah {
		} else {
			ai = ah + -1
			*(*int32)(unsafe.Add(a, uint32(s))) = ai
			if ai != 0 {
			} else {
				Fn2323(m, s)
				a = m.M
			}
		}
	}
	aj = l0 + 8
	aP = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn4818(m, aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(aj)))
	Fn5276(m, aQ, l0)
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
				aS = Fn5310(m, ak)
				a = m.M
				aT = *(*int32)(unsafe.Add(a, uint32(aS+152)))
				if aT == 0 {
				} else {
					Fn5579(m, 17033259, 0)
					a = m.M
				}
				t = 0
				aU = Fn5581(m, l0, 16813135, t, t)
				a = m.M
				Fn4460(m, l0)
				a = m.M
				al = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
				*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155]))) = t
				if al == t {
				} else {
					B = al
					for {
						am = *(*int32)(unsafe.Add(a, uint32(B)))
						Fn2578(m, B)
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
		an = *(*int32)(unsafe.Add(a, _consts[156]))
		if an < 0 {
		} else {
			aV = Fn9191(m, an)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[156])) = -1
		}
		ao = *(*int32)(unsafe.Add(a, _consts[157]))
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
								Fn2323(m, u)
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
		*(*int32)(unsafe.Add(a, _consts[157])) = 0
		aY = *(*int32)(unsafe.Add(a, _consts[158]))
		if aY != 0 {
		} else {
			aZ = 0
			aw = *(*int32)(unsafe.Add(a, _consts[159]))
			if aw == aZ {
			} else {
				Fn2578(m, aw)
				a = m.M
				a0 = 0
				*(*int32)(unsafe.Add(a, _consts[159])) = a0
			}
		}
		a1 = *(*int32)(unsafe.Add(a, _consts[160]))
		if a1 != 0 {
		} else {
			a2 = 0
			ax = *(*int32)(unsafe.Add(a, _consts[161]))
			if ax == a2 {
			} else {
				Fn2578(m, ax)
				a = m.M
				a3 = 0
				*(*int32)(unsafe.Add(a, _consts[161])) = a3
			}
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2929(m, b)
	a = m.M
	Fn2932(m, b, 19647344)
	a = m.M
	Fn2932(m, b, 19648080)
	a = m.M
	Fn2932(m, b, 19648292)
	a = m.M
	Fn2773(m, b, 19948580)
	a = m.M
	Fn2773(m, b, 19948368)
	a = m.M
	Fn2773(m, b, 19948792)
	a = m.M
	Fn2773(m, b, 19949004)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162])))
	if a4 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = 0
		Fn2932(m, b, 19656540)
		a = m.M
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163])))
	if a5 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = 0
		Fn2932(m, b, 19656328)
		a = m.M
	}
	Fn1240(m, b)
	a = m.M
	Fn2773(m, b, 19926612)
	a = m.M
	Fn2773(m, b, 19926824)
	a = m.M
	Fn2773(m, b, 19949216)
	a = m.M
	Fn2773(m, b, 19947584)
	a = m.M
	v = 476
	for {
		if v == 432 {
		} else {
			a6 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164])))
			Fn2932(m, b, a6)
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
		w = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[165])))
		*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[166]))) = 0
		if w == 0 {
		} else {
			aA = *(*int32)(unsafe.Add(a, uint32(w)))
			if 1073741823 < aA {
			} else {
				aB = aA + -1
				*(*int32)(unsafe.Add(a, uint32(w))) = aB
				if aB != 0 {
				} else {
					Fn2323(m, w)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[167]))) = 0
		aC = D + 12
		if aC != 49152 {
			D = aC
			continue
		}
		break
		break
	}
	Fn3491(m, b)
	a = m.M
	a7 = Fn5336(m)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168])))
	Fn2578(m, a8)
	a = m.M
	aK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = aK
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[169])))
	Fn2578(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[170]))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[169]))) = aK
	ba = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
	if ba < 1 {
	} else {
		aD = 0
		F = aD
		aE = aD
		for {
			bb = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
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
						Fn2323(m, x)
						a = m.M
					}
				}
			}
			aH = aE + 1
			bc = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[171]))) = aI
	bd = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172])))
	Fn2582(m, bd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[172]))) = aI
	be = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn2338(m, be+5792, 1)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn5815(m, bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	Fn2588(m, bg)
	a = m.M
	return
}
func Fn5351(m *base.Module, l0 int32) {
	a := m.M
	var o, p, c, b, q, d, i, j, r, g, k, s, t, u, l, v int32
	var n, w, x, y, e, f, z, A, B, C, D, E, F, h int32
	_, _, _, _, _, _, _ = x, z, B, C, D, E, F
	o = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[173]))
	if b == o {
		t = *(*int32)(unsafe.Add(a, _consts[23]))
		u = Fn9480(m, t)
		a = m.M
		Fn5228(m, u, 1, 16891864, 16932489, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		if b != q {
			*(*int32)(unsafe.Add(a, uint32(c))) = b
			l = 16891864
			v = m.G0
			n = v - 16
			m.G0 = n
			w = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
			if w != 0 {
				Fn9233(m)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				x = 0
				y = 1
				*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(y)
				e = *(*int32)(unsafe.Add(a, _consts[23]))
				f = Fn9480(m, e)
				a = m.M
				z = Fn5844(m, f, 17032012, 20)
				a = m.M
				A = Fn9540(m, l)
				a = m.M
				B = Fn5844(m, f, l, A)
				a = m.M
				C = Fn5844(m, f, 17032206, 2)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
				D = Fn9572(m, e, 16877206, c)
				a = m.M
				E = Fn9492(m, 10, e)
				a = m.M
				F = Fn9475(m, e)
				a = m.M
				h = 0
				Fn5228(m, f, h, h, h, -1)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			d = b + 100
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
				if l0 != 1 {
				} else {
					s = *(*int32)(unsafe.Add(a, _consts[1]))
					Fn5281(m, s)
					a = m.M
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = i
				Fn5277(m, b)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = r + -1
				g = 0
				*(*int32)(unsafe.Add(a, _consts[1])) = g
				*(*int32)(unsafe.Add(a, _consts[12])) = g
				Fn5280(m, b, 1, g)
				a = m.M
				k = *(*int32)(unsafe.Add(a, uint32(b+8)))
				if b != k+114856 {
					Fn2578(m, b)
					a = m.M
				} else {
					base.MemoryCopy(m, b, int32(17459824), int32(840))
					*(*int32)(unsafe.Add(a, uint32(k+3700))) = b
				}
			}
			m.G0 = c + 16
			return
		}
	}
}
func Fn5382(m *base.Module) {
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
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y + 88
	am = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ak
	A = 19721924
	s = b + 8
	an = m.G0
	B = 16
	c = an - B
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, _consts[174]))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+87))))
	if ap&B != 0 {
		at = 0
		au = *(*int32)(unsafe.Add(a, _consts[1]))
		av = *(*int32)(unsafe.Add(a, uint32(au+8)))
		C = *(*int32)(unsafe.Add(a, uint32(av+3840)))
		if C != 0 {
			aw = Fn1954(m, C, A, s)
			a = m.M
			t = aw
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = 0
			t = at
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = A
		aq = 0
		ar = *(*int32)(unsafe.Add(a, _consts[3]))
		as = Fn4454(m, ar, 17030080, c)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = aq
		t = -1
	}
	m.G0 = c + 16
	if -1 < t {
	} else {
		D = 0
		ax = *(*int32)(unsafe.Add(a, _consts[1]))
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
					Fn2323(m, d)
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
		g = Fn920(m, 19712252, f+12, -2147483647, e)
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
					Fn2323(m, g)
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
			az = *(*int32)(unsafe.Add(a, _consts[1]))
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
						Fn2323(m, i)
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
				Fn2323(m, u)
				a = m.M
			}
		}
	}
	R = 19721980
	v = b + 12
	aA = m.G0
	S = 16
	j = aA - S
	m.G0 = j
	aB = *(*int32)(unsafe.Add(a, _consts[175]))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+87))))
	if aC&S != 0 {
		aG = 0
		aH = *(*int32)(unsafe.Add(a, _consts[1]))
		aI = *(*int32)(unsafe.Add(a, uint32(aH+8)))
		T = *(*int32)(unsafe.Add(a, uint32(aI+3840)))
		if T != 0 {
			aJ = Fn1954(m, T, R, v)
			a = m.M
			w = aJ
		} else {
			*(*int32)(unsafe.Add(a, uint32(v))) = 0
			w = aG
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(j))) = R
		aD = 0
		aE = *(*int32)(unsafe.Add(a, _consts[3]))
		aF = Fn4454(m, aE, 17030080, j)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(v))) = aD
		w = -1
	}
	m.G0 = j + 16
	if -1 < w {
	} else {
		U = 0
		aK = *(*int32)(unsafe.Add(a, _consts[1]))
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
					Fn2323(m, k)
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
		o = Fn920(m, 19712252, n+12, -2147483647, l)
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
					Fn2323(m, o)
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
			aM = *(*int32)(unsafe.Add(a, _consts[1]))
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
						Fn2323(m, q)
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
				Fn2323(m, x)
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
				Fn2323(m, r)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn5461(m *base.Module, l0 int32, l1 int64) int32 {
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
func Fn5481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, g, h, i, d, j, k, l, n, o, p, q, r, s, e int32
	var t, u, v, w, x, y, f, z, A int32
	b = l0 & -2
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if c != 19637168 {
		if c != 19608672 {
			x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[176]))))
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(y)
			f = l1 + 2
			z = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
			A = int32(*(*uint16)(unsafe.Add(a, uint32(z&7<<1)+uint32(_consts[177]))))
			*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
			return
		}
		q = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if q == l2 {
			v = 216
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(v)
			w = 416
			*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(w)
			return
		}
		r = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[176]))))
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
		e = l1 + 2
		t = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
		u = int32(*(*uint16)(unsafe.Add(a, uint32(t&7<<1)+uint32(_consts[177]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
		return
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if g == l2 {
		if l2 != 2 {
			o = 217
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(o)
			p = 416
			*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(p)
			return
		}
		l = 218
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
		n = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(n)
		return
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	d = l1 + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j&7<<1)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	return
}
func Fn5485(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, d, e, b, h, i, j, c, k, l, n, f, o, p int32
	g = m.G0
	d = g - 16
	m.G0 = d
	e = l0 & -2
	b = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if b != 19571784 {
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
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[176]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
	f = l1 + 2
	o = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o&7<<1)+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(p)
	goto d
c:
	if b == 19610276 {
		c = 212
		goto a
	}
	if b == 19608672 {
		c = 213
		goto a
	}
	if e == 19619644 {
		c = 214
		goto a
	}
	if b == 19646544 {
		c = 215
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if h&2 == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	i = Fn2922(m, b, 1919, d+12)
	a = m.M
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = j
	c = 210
	goto a
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	if v == 19634640 {
		goto l
	}
	T = Fn2866(m, v, 19634640)
	a = m.M
	if T == 0 {
		goto m
	}
l:
	U = Fn2691(m, b, l1)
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
	ae = Fn5532(m, l0, l1, l2, ad, c)
	a = m.M
	j = ae
e:
	m.G0 = c + 16
	return j
f:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn4467(m, Q, t)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4518(m, R, H, F+u, G, E+u)
	a = m.M
	j = P
	goto e
k:
	p = 16942755
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if q&64 == f {
		g = f
		goto g
	}
	L = Fn9540(m, p)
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
	O = Fn9530(m, s, p, r)
	a = m.M
	g = base.B2i32(O == 0)
g:
	if g == 0 {
		goto a
	}
	t = 16942741
	goto f
j:
	k = 16942755
	d = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if l&64 == d {
		e = d
		goto h
	}
	I = Fn9540(m, k)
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
	K = Fn9530(m, o, k, n)
	a = m.M
	e = base.B2i32(K == 0)
h:
	if e == 0 {
		goto a
	}
	t = 16942714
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
	if w == 19635216 {
		goto r
	}
	V = Fn2866(m, w, 19635216)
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
	if X != 19635216 {
		goto b
	}
	Y = Fn4594(m, b)
	a = m.M
	if Y != 0 {
		goto b
	}
	Z = Fn4594(m, l1)
	a = m.M
	if Z == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[12]))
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
	ac = Fn2691(m, b, l1)
	a = m.M
	i = ac
	goto d
i:
	Fn4503(m, 16937459, 3121)
	a = m.M
	i = -1
	goto d
}
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4518(m, r, s, t+d, u, v+d)
	a = m.M
	e = 0
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l1
	p = *(*int32)(unsafe.Add(a, _consts[178]))
	q = Fn4454(m, p, 16936342, b+48)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l1
	n = *(*int32)(unsafe.Add(a, _consts[178]))
	o = Fn4454(m, n, 16822853, b+32)
	a = m.M
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(c+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	k = *(*int32)(unsafe.Add(a, _consts[178]))
	l = Fn4454(m, k, 16834197, b+16)
	a = m.M
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	i = Fn4454(m, h, 16856502, b)
	a = m.M
	goto a
}
func Fn5568(m *base.Module, l0 int32, l1 int32) int32 {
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
	q = 16942755
	g = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+n)))
	if r&64 == g {
		h = g
		goto b
	}
	A = Fn9540(m, q)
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
	C = Fn9530(m, t, q, s)
	a = m.M
	h = base.B2i32(C == 0)
b:
	if h == 0 {
		goto g
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[178]))
	Fn4467(m, E, 16942714)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4518(m, F, k, o+u, l, p+u)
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
	H = Fn5532(m, l0, d, v, G, b)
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
func Fn5597(m *base.Module) int32 {
	a := m.M
	var O, s, b, P, Q, R, S, T, n, U, V, h, o, p, W, c int32
	var q, X, Y, Z, t, u, d, aa, v, w, ab, x, ac, y, z, ad int32
	var A, B, C, ae, g, D, E, F, i, j, r, G, af, H, k, I int32
	var J, e, K, ag, ah, ai, l, L, N, f int32
	_, _ = T, ad
	O = m.G0
	s = 16
	b = O - s
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[179]))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&s != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19723964
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	T = Fn4454(m, S, 17030080, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R
i:
	G = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	H = af + 88
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if k == G {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	if J != 0 {
		goto b
	}
	Fn2323(m, k)
	a = m.M
b:
	f = 0
a:
	m.G0 = b + 16
	return f
j:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		f = n
		goto a
	}
	K = 0
	ag = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+87))))
	if ah&2 == K {
		l = K
		goto k
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+8)))
	l = base.B2i32(0 < ai)
k:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		f = l
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		f = l
		goto a
	}
	Fn2323(m, e)
	a = m.M
	f = l
	goto a
h:
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*int32)(unsafe.Add(a, uint32(U+8)))
	h = *(*int32)(unsafe.Add(a, uint32(V+3840)))
	if h == n {
		f = n
		goto a
	}
	o = 19723964
	p = b + 12
	W = m.G0
	c = W - 16
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if q == 19614240 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q+84)))
	if X&536870912 != 0 {
		goto c
	}
	Y = Fn2866(m, q, 19614240)
	a = m.M
	if Y != 0 {
		goto c
	}
	Fn4503(m, 16937485, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
f:
	m.G0 = c + 16
	if -1 < r {
		goto j
	}
	goto i
c:
	Z = *(*int32)(unsafe.Add(a, _consts[179]))
	if Z != 19646544 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[180]))
	if t != -1 {
		C = t
		goto g
	}
l:
	u = Fn2347(m, o)
	a = m.M
	if u != -1 {
		C = u
		goto g
	}
	d = Fn4477(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if aa == v {
		goto m
	}
	Fn4456(m, d)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	r = -1
	goto f
g:
	ae = Fn1934(m, h, o, C, c+12)
	a = m.M
	if ae != -3 {
		goto n
	}
	i = 0
	j = -1
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = i
	r = j
	goto f
m:
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if w != 19614240 {
		goto o
	}
	y = 17017318
	z = v
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	ad = Fn4454(m, z, y, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	Fn2323(m, d)
	a = m.M
	goto d
o:
	ab = Fn2866(m, w, 19614240)
	a = m.M
	if ab != 0 {
		goto q
	}
	x = 17017359
r:
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	y = x
	z = ac
	goto p
q:
	x = 17017318
	goto r
n:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g == 0 {
		D = 0
		i = D
		j = D
		goto e
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		i = g
		j = E
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = F + 1
	i = g
	j = E
	goto e
}
func Fn5732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aB, z, G, r, aC, t, u, aD, aE, H, g, I, J, K, L, N int32
	var A, O, aF, P, aG, e, B, aH, b, h, C, i, s, v, D, Q int32
	var aI, R, S, n, o, p, q, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, f, ad, ae, c, af, ag, ah, ai, aj, w, ak, al, x, d, am int32
	var aJ, aK, aL, aM, j, an, ao, k, ap, aq, aN, ar, as, at, au, E int32
	var av, l, aO, F, aw, y, ax, ay, az, aA int32
	_ = aN
	aB = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	G = z + 88
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = aB
	aC = 0
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	if u == aC {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33]))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[34]))) = aE + -1
	Fn2386(m, u)
	a = m.M
	g = u
u:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	K = *(*int32)(unsafe.Add(a, uint32(J+3836)))
	L = K + 4
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	A = g + -8
	*(*int32)(unsafe.Add(a, uint32(N))) = A
	O = g + -4
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = N | aF&3
	*(*int32)(unsafe.Add(a, uint32(g+28))) = I
	*(*int32)(unsafe.Add(a, uint32(g+24))) = 19614452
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
	h = Fn2792(m, B)
	a = m.M
	if h == B {
		f = B
		goto c
	}
	C = 0
	i = Fn3310(m, l0)
	a = m.M
	if i == C {
		goto i
	}
	s = Fn3373(m, l1)
	a = m.M
	if s == 0 {
		goto i
	}
	v = Fn770(m, 17062234, 8)
	a = m.M
	if v == 0 {
		R = s
		goto j
	}
	D = Fn770(m, 17062242, 2)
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
	Fn2323(m, h)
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
	Fn2323(m, i)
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
	Fn2323(m, o)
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
	Fn2323(m, n)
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
	Fn2323(m, q)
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
	Fn2323(m, e)
	a = m.M
b:
	if r == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	av = E + 88
	l = *(*int32)(unsafe.Add(a, uint32(av)))
	if l != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = r
m:
	return
t:
	H = Fn4588(m, 19611248)
	a = m.M
	if H != 0 {
		g = H
		goto u
	}
	Fn1928(m, 19614452)
	a = m.M
	e = 0
	goto v
x:
	c = Fn1511(m, z, f, e, 0)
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
	Fn2323(m, e)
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
	Fn2323(m, f)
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
	Fn2323(m, w)
	a = m.M
g:
	x = Fn4477(m)
	a = m.M
	d = Fn1181(m, x)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(am)))
	aK = *(*int32)(unsafe.Add(a, uint32(am+28)))
	if d == 0 {
		goto z
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if aL != 19851308 {
		goto A
	}
z:
	aM = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if aM == 19605132 {
		goto B
	}
A:
	Fn4503(m, 16938136, 86)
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
	Fn2323(m, d)
	a = m.M
h:
	if k != 0 {
		goto C
	}
	Fn4487(m, x)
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
	Fn2323(m, c)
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
	Q = 19690960
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = Q
	aI = Fn983(m, b)
	a = m.M
	n = v
	o = s
	p = aI
	q = D
	goto k
B:
	j = Fn4588(m, 19851308)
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
	Fn4583(m, j)
	a = m.M
	k = j
	goto p
C:
	aN = Fn1182(m, x, k)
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
	Fn2323(m, k)
	a = m.M
s:
	Fn4456(m, x)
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
	Fn1187(m, l, r)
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
	Fn2323(m, y)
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
	Fn2323(m, l)
	a = m.M
	goto a
}
func Fn5771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, g, j, r, s, t, u, v, h, d, i, w, x, y, z int32
	var A, e, B, f, C, k, l, n, c, b, D, o int32
	_, _, _, _, _, _ = q, r, w, B, C, D
	p = *(*int32)(unsafe.Add(a, _consts[181]))
	if p == 0 {
		return -2
	}
	q = 5744
	g = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if g != 0 {
		goto d
	}
	j = 1
e:
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(j)
	if g == 0 {
		goto f
	}
	r = Fn5057(m, 19670912, -1, 0)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, _consts[181]))
	if s != 0 {
		goto g
	}
	e = -2
a:
	B = 5744
	f = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	C = base.B2i32(f == 1)
	if f == 1 {
		goto h
	}
	k = f
i:
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(k)
	if f == 1 {
		goto b
	}
	l = 19670912
	n = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	if n&1 == 0 {
		goto c
	}
	c = n
j:
	if c&2 == 0 {
		goto k
	}
	Fn5157(m, l, 1905, l)
	a = m.M
b:
	return e
d:
	j = g
	goto e
g:
	if l0 != 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, _consts[183]))
	h = t
m:
	d = 0
	if h == d {
		e = d
		goto a
	}
	i = Fn4722(m, h, l1)
	a = m.M
	if i == 0 {
		e = d
		goto a
	}
	w = 5748
	x = *(*int32)(unsafe.Add(a, _consts[184]))
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, _consts[184])) = x - y
	z = *(*int32)(unsafe.Add(a, _consts[185]))
	A = *(*int32)(unsafe.Add(a, _consts[186]))
	m.T0[A].(func(*base.Module, int32, int32))(m, z, i)
	a = m.M
	e = d
	goto a
l:
	u = *(*int32)(unsafe.Add(a, _consts[187]))
	v = Fn4724(m, u, l0)
	a = m.M
	h = v
	goto m
h:
	k = 0
	goto i
c:
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto c
k:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[182])))
	D = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	o = b
p:
	*(*uint8)(unsafe.Add(a, _consts[182])) = uint8(o)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto j
	}
	goto n
o:
	o = 0
	goto p
}
func Fn5839(m *base.Module, l0 int32, l1 int32) int32 {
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
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = I
	al = Fn5582(m, ak, 16865454, 16873342, I)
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
	an = Fn9460(m, b+34, l+12, 10, 0)
	a = m.M
	m.G0 = l + J
	if uint32(an) < 10 {
		goto l
	}
	ao = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	f = ao
a:
	m.G0 = b + 48
	return f
l:
	g = 0
	u = b + 44
	K = 1
	L = 2
	ap = *(*int32)(unsafe.Add(a, _consts[189]))
	if ap < 1 {
		goto m
	}
	aq = Fn3396(m, l0, u, g, g, K, L)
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
	at = Fn9529(m, 16938844, as, 4)
	a = m.M
	if at != 0 {
		goto n
	}
	au = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	c = au
o:
	Fn2578(m, D)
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 8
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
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
	Fn2578(m, h)
	a = m.M
	C = -2
	goto f
w:
	ar = Fn5827(m, l0, u, g, g, K, L)
	a = m.M
	C = ar
	goto f
m:
	N = *(*int32)(unsafe.Add(a, _consts[190]))
	if N != -1 {
		P = N
		goto x
	}
	O = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[190])) = O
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
	n = Fn9555(m, l0)
	a = m.M
	h = Fn2575(m, n+1)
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
	av = Fn9482(m, E)
	a = m.M
	F = Fn9274(m, D, av)
	a = m.M
	if F < W {
		G = W
		goto k
	}
	X = Fn9462(m, F, E)
	a = m.M
	if X != 0 {
		G = X
		goto k
	}
	aw = Fn9191(m, F)
	a = m.M
	G = 0
k:
	c = G
	goto o
i:
	aF = Fn9472(m, c)
	a = m.M
	f = 0
	goto a
p:
	az = Fn9469(m, c)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if az == 0 {
		p = Y
		goto h
	}
	Fn9470(m, c)
	a = m.M
	p = Y
	goto h
u:
	*(*int32)(unsafe.Add(a, _consts[188])) = 58
	goto e
t:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	aC = *(*int32)(unsafe.Add(a, 0))
	aa = Fn9200(m, k, aC&4095)
	a = m.M
	if aa != 0 {
		goto H
	}
	d = 0
	goto b
s:
	Z = Fn9199(m, k, i+8)
	a = m.M
	if Z == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = Z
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
	*(*int32)(unsafe.Add(a, _consts[188])) = aa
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 58
	goto g
O:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b + 4
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	ad = Fn9200(m, k, aE&4095)
	a = m.M
	if ad != 0 {
		goto Q
	}
	e = 0
	goto c
N:
	ac = Fn9199(m, k, j+8)
	a = m.M
	if ac == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = ac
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
	*(*int32)(unsafe.Add(a, _consts[188])) = ad
	goto g
}
func Fn5845(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	ax = *(*int32)(unsafe.Add(a, _consts[189]))
	if ax < 1 {
		goto j
	}
	ay = Fn3396(m, l0, s, i, i, N, O)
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	g = -1
a:
	m.G0 = b + 4128
	return g
l:
	Y = 16
	aA = m.G0
	C = aA - Y
	m.G0 = C
	Z = Fn9258(m, B, C+12, 19949976, 19949980, 1)
	a = m.M
	aa = -1
	if Z != aa {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = 44
	h = aa
n:
	m.G0 = C + 16
	Fn2578(m, B)
	a = m.M
	if h == -1 {
		g = h
		goto a
	}
	if h != 4096 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	g = -1
	goto a
d:
	k = A
	goto c
g:
	Fn2578(m, c)
	a = m.M
	A = -2
	goto d
p:
	az = Fn5827(m, l0, s, i, i, N, O)
	a = m.M
	A = az
	goto d
j:
	P = *(*int32)(unsafe.Add(a, _consts[190]))
	if P != -1 {
		R = P
		goto q
	}
	Q = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[190])) = Q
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
	j = Fn9555(m, l0)
	a = m.M
	c = Fn2575(m, j+1)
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
	aB = *(*int32)(unsafe.Add(a, _consts[191]))
	aC = Fn9236(m, Z, aB, b+Y, 4096)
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
	aD = *(*int32)(unsafe.Add(a, _consts[189]))
	if aD < 1 {
		goto A
	}
	aE = Fn9540(m, e)
	a = m.M
	aF = Fn3394(m, e, aE, ab, f, D, ac)
	a = m.M
	p = aF
e:
	if p != 0 {
		goto B
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192])))
	if q != 0 {
		goto C
	}
B:
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	g = -1
	goto a
C:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(aI) < uint32(l2) {
		goto D
	}
	Fn2578(m, q)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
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
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[192]))) = d
	p = 0
	goto e
b:
	p = n
	goto e
F:
	aH = Fn5818(m, e, ab, f, D, ac)
	a = m.M
	n = aH
	goto b
A:
	ad = *(*int32)(unsafe.Add(a, _consts[190]))
	if ad != -1 {
		af = ad
		goto G
	}
	ae = Fn5820(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[190])) = ae
	af = ae
G:
	if af == 0 {
		goto F
	}
	aG = Fn9540(m, e)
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
	d = Fn2575(m, ah<<2)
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
	Fn2578(m, d)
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
	aJ = Fn9565(m, r, 0, L)
	a = m.M
T:
	Fn2578(m, q)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = aL
	goto a
h:
	aK = Fn9565(m, av, 0, au)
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
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, q, b, r, s, f, o, i, d, t, u, e, v, j, w, k int32
	var x, y, z, A, c, g, B, l, C, D, h, E, F, p int32
	_, _ = D, F
	n = 0
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1+76)))
	s = Fn524(m, r, b+36, n)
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
	Fn519(m, b+36)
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
		h = 16868017
		goto b
	default:
	case 2:
		goto k
	case 3:
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	D = Fn4454(m, C, 16834682, b)
	a = m.M
c:
	p = -1
h:
	m.G0 = b + 80
	return p
e:
	A = Fn8723(m, f, o+i, i)
	a = m.M
	if A == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16210
	g = -4
	goto g
d:
	k = 0
	x = Fn8700(m, k, k, k)
	a = m.M
	y = Fn8700(m, x, o, i)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 16795104
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	F = Fn4454(m, E, 16830555, b+16)
	a = m.M
	goto c
i:
	l = 16875404
	goto j
l:
	h = 16890529
	goto b
k:
	h = 16939073
	goto b
}
func Fn5924(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[12]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+73))))
	if B != 1 {
	} else {
		C = Fn8706(m, l0+8)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn5928(m *base.Module, l0 int32) {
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
		y = *(*int32)(unsafe.Add(a, _consts[12]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0+73))))
	if B != 1 {
	} else {
		C = Fn8724(m, l0+8)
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
				Fn2323(m, c)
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
				Fn2323(m, d)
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
				Fn2323(m, e)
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
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	if l != 0 {
		goto g
	}
	Fn5245(m, 16794878, 16841581)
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
	w = *(*int32)(unsafe.Add(a, _consts[193]))
	if l0 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	V = Fn4454(m, w, 16841643, b)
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
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = Fn4454(m, E, 16831349, c)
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
	j = Fn1813(m, l0)
	a = m.M
	if j != -1 {
		goto m
	}
	G = Fn4469(m)
	a = m.M
	if G == 0 {
		goto d
	}
	d = 0
	goto b
n:
	K = 920
	k = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if k != 0 {
		goto o
	}
	q = 1
p:
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(q)
	if k == 0 {
		goto q
	}
	L = Fn5057(m, 19666088, -1, 0)
	a = m.M
q:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[195]))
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
	i = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	O = base.B2i32(i == 1)
	if i == 1 {
		goto t
	}
	u = i
u:
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(u)
	if i == 1 {
		goto v
	}
	Fn5083(m, 19666088)
	a = m.M
v:
	if h != 0 {
		d = h
		goto b
	}
	P = Fn4469(m)
	a = m.M
	if P == 0 {
		goto w
	}
	d = 0
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = Fn4454(m, I, 16959368, c+16)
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
	R = *(*int32)(unsafe.Add(a, _consts[196]))
	S = Fn4454(m, R, 16922122, c+32)
	a = m.M
	d = Q
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	Y = Fn4454(m, w, 16960397, b+16)
	a = m.M
	e = v
	goto a
i:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[193]))
	if l0 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = l3
		W = Fn4454(m, y, 17003731, b+32)
		a = m.M
		e = x
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l3
	X = Fn4454(m, y, 17003773, b+48)
	a = m.M
	e = x
	goto a
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	p = Fn4625(m, l1, l2, d, l3, 19856600, o, o, d, d, c+12)
	a = m.M
	if p == d {
		l = d
		goto c
	}
	q = p
g:
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	A = 0
	X = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Y
	B = m.G0
	b = B - 64
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if r != 0 {
		goto h
	}
	f = 16972970
i:
	C = Fn575(m, e)
	a = m.M
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	n = Fn1816(m, e, b+60)
	a = m.M
	if n != -1 {
		goto k
	}
	D = Fn4469(m)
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
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn4454(m, G, 16959614, b+16)
	a = m.M
	g = F
a:
	m.G0 = b + 64
	if g == 0 {
		l = A
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Q = *(*int32)(unsafe.Add(a, _consts[199]))
	R = Fn5057(m, Q, -1, 0)
	a = m.M
	s = -14
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[200]))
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
	k = *(*int32)(unsafe.Add(a, _consts[199]))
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
	Fn5083(m, k)
	a = m.M
p:
	W = Fn5977(m, j, l0, y)
	a = m.M
	if W != 0 {
		goto q
	}
	x = 19619644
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
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = Fn4454(m, O, 16831319, b)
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
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	J = Fn4454(m, I, 16959330, b+48)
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
func Fn6058(m *base.Module, l0 int32, l1 int32) int32 {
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
		l = *(*int32)(unsafe.Add(a, _consts[201]))
		Fn4467(m, l, 16809213)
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
		Fn2582(m, q)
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
	i = Fn2581(m, t, h)
	a = m.M
	if i != 0 {
		goto f
	}
b:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn1228(m, u)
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
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	y = Fn4625(m, l1, l2, d, l3, 19860004, d, 1, d, d, q+12)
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
	if B == 19619052 {
		goto e
	}
	Z = Fn2866(m, B, 19619052)
	a = m.M
	if Z != 0 {
		goto e
	}
	aa = Fn4492(m)
	a = m.M
	C = 0
m:
	ac = *(*int32)(unsafe.Add(a, uint32(C+20)))
	b = ac
f:
	if 1029 < uint32(b+5) {
		goto n
	}
	g = b<<4 + 19674560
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
	if D == 19619052 {
		goto g
	}
	ad = Fn2866(m, D, 19619052)
	a = m.M
	if ad != 0 {
		goto g
	}
	ae = Fn4492(m)
	a = m.M
	s = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(s+20)))
	if c == 0 {
		b = E
		goto f
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if ag == 19610276 {
		goto p
	}
	F = 0
	ah = *(*int32)(unsafe.Add(a, _consts[3]))
	ai = Fn4454(m, ah, 16845885, F)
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
	Fn4503(m, 16937622, 714)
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
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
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
		al = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, al, 16928100)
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
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ap, 16800745)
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
	l = *(*int32)(unsafe.Add(a, _consts[12]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202])))
	if n == as {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[202]))) = at
	au = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203]))) = au + -1
	Fn2386(m, n)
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
	e = Fn2589(m, 20)
	a = m.M
	if e != 0 {
		goto z
	}
	aw = Fn4493(m)
	a = m.M
	g = 0
	goto a
x:
	f = Fn2589(m, 16)
	a = m.M
	if f == 0 {
		av = Fn4493(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 19610276
	R = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < R {
		goto A
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = R + 1
A:
	Fn2386(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	o = f
	goto y
z:
	U = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	V = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < V {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = V + 1
B:
	Fn2386(m, e)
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
func Fn6328(m *base.Module, l0 int32, l1 int32) int32 {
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
	f = Fn2579(m, e)
	a = m.M
	if f != 0 {
		goto d
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Fn1228(m, s)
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
	Fn2323(m, d)
	a = m.M
a:
	p = l + -1
	if 0 < p {
		i = i + -4
		l = p
		goto h
	}
g:
	Fn2582(m, g)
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
	Fn2323(m, c)
	a = m.M
b:
	return 19619644
}
func Fn6359(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, h, d, y, i, j, z, A, B, k, C, D, E, F int32
	var l, n, o, p, e, q, f, r, s, t, G, u, H, I, v, w int32
	var x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		h = -4
		d = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = c
		j = c + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[12]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = x
	F = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = x
	o = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if p < 1 {
	} else {
		e = E
		q = p + 1
		for {
			f = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = s
				if s != 0 {
				} else {
					Fn2323(m, f)
					a = m.M
				}
			}
			t = 1
			G = base.I32_rem_s(e+t, F)
			u = q + -1
			if t < u {
				e = G
				q = u
				continue
			}
			break
			break
		}
	}
	Fn2582(m, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if H == 0 {
	} else {
		Fn3649(m, l0)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[I].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
	} else {
		w = v + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = w
		if w != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn6385(m *base.Module, l0 int32, l1 int32) int32 {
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
	J = Fn1806(m, l1, i+I, I, 31)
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
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aD, 16801059)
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
	aE = Fn1784(m, 0)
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
	aG = *(*int32)(unsafe.Add(a, uint32(r&P<<2)+uint32(_consts[205])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(u&S<<2)+uint32(_consts[205])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(V&W<<2)+uint32(_consts[205])))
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
	h = f<<4 + 19674560
b:
	c = h
	goto a
e:
	aA = d + -1
	if uint64(aA) < 17179869152 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	aU = Fn1228(m, aT)
	a = m.M
	c = e
	goto a
i:
	if 1073741823 < uint32(f) {
		goto k
	}
	aO = 0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	if k == aO {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202]))) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203]))) = aQ + -1
	Fn2386(m, k)
	a = m.M
	l = k
m:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = f
	ac = 8
	*(*int32)(unsafe.Add(a, uint32(l+ac))) = ac
	h = l
	goto b
k:
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto n
	}
	aS = Fn4493(m)
	a = m.M
	h = 0
	goto b
l:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		aR = Fn4493(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	ab = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < ab {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = ab + 1
o:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	ad = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < ad {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = ad + 1
p:
	Fn2386(m, b)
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
	n = Fn2579(m, ag)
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
	aW = *(*int32)(unsafe.Add(a, uint32(C&am<<2)+uint32(_consts[205])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(F&ap<<2)+uint32(_consts[205])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(as&at<<2)+uint32(_consts[205])))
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
	a4 = Fn1802(m, n, ag, 1, 0)
	a = m.M
	Fn2582(m, n)
	a = m.M
	c = a4
	goto a
r:
	a5 = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = Fn1228(m, a5)
	a = m.M
	c = e
	goto a
w:
	ay = z
	goto x
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn575(m, l2)
	a = m.M
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, y, 16845731)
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
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if p == o {
		q = o
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = C
j:
	D = Fn4470(m, q, A)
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
	H = Fn4454(m, E, 16919480, b)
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
	L = Fn4454(m, I, 16919480, b+16)
	a = m.M
	d = -1
	goto a
b:
	h = Fn1790(m, c)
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
	Fn2323(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto l
	}
	z = Fn4469(m)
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
	g = Fn509(m, l2)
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
func Fn6433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4467(m, s, 16845731)
	a = m.M
b:
	l = -1
h:
	m.G0 = b + 32
	return l
a:
	h = 1
	i = Fn1805(m, c, l1, 8, h, h, 0)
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
	Fn2323(m, c)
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
	v = Fn4454(m, t, 16922155, b)
	a = m.M
	goto b
g:
	g = Fn509(m, l2)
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
func Fn6454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4467(m, s, 16845731)
	a = m.M
b:
	l = -1
h:
	m.G0 = b + 32
	return l
a:
	h = 0
	i = Fn1805(m, c, l1, 8, h, 1, h)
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
	Fn2323(m, c)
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
	v = Fn4454(m, t, 16922155, b)
	a = m.M
	goto b
g:
	g = Fn509(m, l2)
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
func Fn6468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	x = Fn575(m, l2)
	a = m.M
	if x != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4467(m, y, 16845731)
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
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if p == o {
		q = o
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = C
j:
	D = Fn4470(m, q, A)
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
	H = Fn4454(m, E, 16919480, b)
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
	L = Fn4454(m, I, 16919480, b+16)
	a = m.M
	d = -1
	goto a
b:
	h = Fn1790(m, c)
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
	Fn2323(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto l
	}
	z = Fn4469(m)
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
	g = Fn509(m, l2)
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
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4467(m, F, 16845731)
	a = m.M
c:
	v = -1
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if x == w {
		y = w
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = R
k:
	S = Fn4470(m, y, P)
	a = m.M
	if S == 0 {
		f = v
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	V = Fn4454(m, T, 16783564, c)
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
	Fn4503(m, 16937622, 1635)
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
	Fn2323(m, b)
	a = m.M
f:
	if d != -1 {
		goto e
	}
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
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
	j = Fn509(m, l2)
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
		J = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, J, 16928100)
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
	L = Fn1805(m, b, e+n, n, o, p, o)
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
func Fn6596(m *base.Module, l0 int32, l1 int32) int32 {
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
	if N != 19603868 {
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
	z = 17015497
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn5126(m, z, t)
	a = m.M
	if i < t {
		j = t
		goto a
	}
	if i != 0 {
		goto k
	}
	j = 19619644
a:
	m.G0 = c + 16
	q = j
b:
	m.G0 = b + 48
	return q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
	D = 17015497
	E = 16
	F = b + E
	w = 0
	Z = m.G0
	e = Z - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	o = Fn5126(m, D, w)
	a = m.M
	if o < w {
		p = w
		goto c
	}
	if o != 0 {
		goto m
	}
	p = 19619644
c:
	m.G0 = e + 16
	q = p
	goto b
f:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = U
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
	B = 17015497
	C = b + 32
	v = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	l = Fn5126(m, B, v)
	a = m.M
	if l < v {
		n = v
		goto e
	}
	if l != 0 {
		goto p
	}
	n = 19619644
e:
	m.G0 = d + 16
	q = n
	goto b
h:
	G = float64(-1)
	H = Fn1450(m, l1)
	a = m.M
	if base.F64_ne(H, G) != 0 {
		f = H
		goto i
	}
	s = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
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
		S = Fn5127(m, c+8, c+4)
		a = m.M
		j = S
		goto a
	}
	T = Fn5128(m, c+8, c+4, 0, i)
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
		X = Fn5127(m, d+8, d+4)
		a = m.M
		n = X
		goto e
	}
	Y = Fn5128(m, d+8, d+4, 0, l)
	a = m.M
	n = Y
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if o == 1 {
		ab = Fn5127(m, e+8, e+4)
		a = m.M
		p = ab
		goto c
	}
	ac = Fn5128(m, e+8, e+4, 0, o)
	a = m.M
	p = ac
	goto c
}
func Fn6623(m *base.Module, l0 int32, l1 int32) int32 {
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
	if k == 19579228 {
		goto e
	}
	x = Fn2866(m, k, 19579228)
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
	z = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, _consts[188])) = q
	*(*float64)(unsafe.Add(a, uint32(b)+72)) = u
	v = base.F64_neg(U)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = v
	Fn6624(m, b+48, b+16)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L ^ int64(-9223372036854775807-1)
	r = *(*int32)(unsafe.Add(a, _consts[188]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, C, 16838176)
	a = m.M
	h = B
b:
	m.G0 = b + 80
	return h
f:
	d = Fn1056(m, l1)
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
	Fn2323(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = R
	*(*float64)(unsafe.Add(a, uint32(c))) = S
	goto a
j:
	y = Fn4469(m)
	a = m.M
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	T = Fn1450(m, l1)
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
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	if j == E {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = G + -1
	e = j
d:
	Fn2386(m, e)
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
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, D, 16838435)
	a = m.M
	h = q
	goto b
k:
	g = Fn2589(m, 24)
	a = m.M
	if g == 0 {
		H = Fn4493(m)
		a = m.M
		t = H
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19579228
	s = *(*int32)(unsafe.Add(a, _consts[208]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[208])) = s + 1
	e = g
	goto d
}
func Fn6638(m *base.Module, l0 int32, l1 int32) int32 {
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
	if A == 19579228 {
		goto i
	}
	P = Fn2866(m, A, 19579228)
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
	R = *(*int32)(unsafe.Add(a, _consts[1]))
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
	*(*int32)(unsafe.Add(a, _consts[188])) = F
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
	*(*int32)(unsafe.Add(a, _consts[188])) = T
	q = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	G = *(*int32)(unsafe.Add(a, _consts[188]))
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
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Y = Fn4495(m, X, t, t)
	a = m.M
	i = t
b:
	m.G0 = b + 48
	return i
j:
	g = Fn1056(m, l1)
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
	Fn2323(m, g)
	a = m.M
f:
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aj
	*(*float64)(unsafe.Add(a, uint32(f))) = ak
	goto c
s:
	Q = Fn4469(m)
	a = m.M
	if Q != 0 {
		*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(f))) = -4616189618054758400
		goto c
	}
	al = Fn1450(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(f))) = al
	goto c
g:
	q = N
	goto d
m:
	y = Fn9436(m, x, L)
	a = m.M
	if uint64(base.I64_reinterpret_f64(y)<<1) < 18437736874454810624 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = 68
	q = y
	goto d
n:
	am = *(*float64)(unsafe.Add(a, uint32(s)+8))
	if base.F64_ne(base.F64_abs(am), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		N = math.Float64frombits(uint64(0x7ff8000000000000))
		goto g
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = U
	q = math.Float64frombits(uint64(0x7ff0000000000000))
	goto d
t:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = V
	N = y
	goto g
r:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ae, 16838435)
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
	J = 16931692
	v = 0
	Z = m.G0
	c = Z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	o = Fn5126(m, J, v)
	a = m.M
	if o < v {
		p = v
		goto e
	}
	if o != 0 {
		goto v
	}
	p = 19619644
e:
	m.G0 = c + 16
	i = p
	goto b
q:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, W, 16838176)
	a = m.M
	i = F
	goto b
u:
	K = base.I64_reinterpret_f64(j)
	u = base.I32_wrap_i64(int64(uint64(K) >> 32))
	H = base.I32_wrap_i64(K)
	if u+-1072693248|H == 0 {
		an = Fn9411(m, e)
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
	aq = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[209])))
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
	ao = *(*float64)(unsafe.Add(a, uint32(l<<3)+uint32(_consts[210])))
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
	ap = Fn9411(m, base.F64_abs(base.F64_div(e, j)))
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
		ab = Fn5127(m, c+8, c+4)
		a = m.M
		p = ab
		goto e
	}
	ac = Fn5128(m, c+8, c+4, 0, o)
	a = m.M
	p = ac
	goto e
}
func Fn6738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, S, 16803316)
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
	b = Fn4589(m, x, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != t))<<3)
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
	Fn2386(m, b)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l1+84))))
	if V&4 == 0 {
		goto b
	}
	Fn2054(m, b, l1)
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
	Fn2318(m, b, 0, 16836435, 16938269, 1941, 16872583)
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
		Z = Fn5057(m, c, -1, 1)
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
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H&255)+uint32(_consts[211]))))
	j = Fn9582(m, ad, 1)
	a = m.M
	if j == r {
		s = r
		goto c
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H&255)+uint32(_consts[211]))))
	if I == 0 {
		goto p
	}
	base.MemoryCopy(m, j, ab, I)
p:
	k = Fn9582(m, 25, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	base.MemoryCopy(m, k, ac, int32(200))
	d = Fn9577(m, 24)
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
	Fn5157(m, c, 1905, c)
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
	Fn2323(m, b)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	ak = Fn1228(m, aj)
	a = m.M
	return ak
k:
	A = *(*int32)(unsafe.Add(a, _consts[12]))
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
	*(*int32)(unsafe.Add(a, uint32(f))) = 16938329
	ae = *(*int32)(unsafe.Add(a, _consts[23]))
	af = Fn9489(m, ae, 17035231, f)
	a = m.M
	Fn9315(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn9580(m, j)
	a = m.M
	s = r
	goto c
q:
	Fn9580(m, k)
	a = m.M
	goto d
r:
	J = 0
	goto s
f:
	Fn5245(m, 16871547, 16930547)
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
func Fn6774(m *base.Module, l0 int32, l1 int32) int32 {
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
	g = Fn3380(m, l1, 0)
	a = m.M
	if g == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = Fn4724(m, t, g)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
	i = 12
	u = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	e = 0
	b = Fn920(m, u, d+i, -2147483647, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	j = Fn3380(m, b, 0)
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
	Fn2323(m, b)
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
	x = Fn4454(m, w, 16956931, d)
	a = m.M
	goto c
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = Fn4724(m, v, j)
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
	if n != 0 {
		c = n
		goto a
	}
	goto b
	goto b
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn4625(m, l2, l3, f, l4, 19878964, t, t, f, f, o+12)
	a = m.M
	if u == f {
		s = f
		goto e
	}
	v = u
l:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 19603868 {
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
	s = 19619644
e:
	m.G0 = o + 16
	return s
g:
	s = 0
	goto e
m:
	ar = Fn1450(m, p)
	a = m.M
	R = base.F32_demote_f64(ar)
	if base.F32_ne(R, float32(-1)) != 0 {
		b = R
		goto f
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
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
	B = 16893528
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = Fn4454(m, ad, B, l)
	a = m.M
	r = ac
r:
	m.G0 = l + 16
	C = 41
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	S = Fn8936(m, D)
	a = m.M
	T = Fn8938(m, D)
	a = m.M
	E = 16983957
	if base.F32_lt(b, float32(1)) != 0 {
		goto s
	}
	F = 16843160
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
	ah = Fn8942(m, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = Fn3330(m, 16783537, d)
	a = m.M
	e = ai
x:
	if e == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn903(m, al, e)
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
	Fn2323(m, e)
	a = m.M
h:
	if c == 0 {
		goto c
	}
	i = Fn1784(m, C)
	a = m.M
	if i == 0 {
		goto a
	}
	am = Fn2355(m, c, 19709052, i)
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
	Fn2323(m, i)
	a = m.M
i:
	if am == -1 {
		goto a
	}
	j = Fn1786(m, S)
	a = m.M
	if j == 0 {
		goto a
	}
	an = Fn2354(m, c, 16851509, j)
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
	Fn2323(m, j)
	a = m.M
j:
	if an == -1 {
		goto a
	}
	k = Fn1786(m, T)
	a = m.M
	if k == 0 {
		goto a
	}
	ao = Fn2354(m, c, 16793765, k)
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
	Fn2323(m, k)
	a = m.M
k:
	if ao == -1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4462(m, ap, c)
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
	Fn2323(m, c)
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
	B = 16899772
	goto q
s:
	F = E
	goto t
u:
	n = E
	goto v
w:
	aj = Fn9540(m, n)
	a = m.M
	ak = Fn3307(m, n, aj)
	a = m.M
	e = ak
	goto x
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	u = Fn4625(m, l2, l3, f, l4, 19879052, t, t, f, f, o+12)
	a = m.M
	if u == f {
		s = f
		goto e
	}
	v = u
l:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	V = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if V != 19603868 {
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
	s = 19619644
e:
	m.G0 = o + 16
	return s
g:
	s = 0
	goto e
m:
	ar = Fn1450(m, p)
	a = m.M
	R = base.F32_demote_f64(ar)
	if base.F32_ne(R, float32(-1)) != 0 {
		b = R
		goto f
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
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
	B = 16893528
q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ab
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	ae = Fn4454(m, ad, B, l)
	a = m.M
	r = ac
r:
	m.G0 = l + 16
	C = 41
	D = *(*int32)(unsafe.Add(a, uint32(z)))
	S = Fn8936(m, D)
	a = m.M
	T = Fn8938(m, D)
	a = m.M
	E = 16983957
	if base.F32_lt(b, float32(1)) != 0 {
		goto s
	}
	F = 16843160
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
	ah = Fn8942(m, C)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d+16))) = T
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	ai = Fn3330(m, 16783537, d)
	a = m.M
	e = ai
x:
	if e == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(r+4)))
	c = Fn903(m, al, e)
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
	Fn2323(m, e)
	a = m.M
h:
	if c == 0 {
		goto c
	}
	i = Fn1784(m, C)
	a = m.M
	if i == 0 {
		goto a
	}
	am = Fn2355(m, c, 19709052, i)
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
	Fn2323(m, i)
	a = m.M
i:
	if am == -1 {
		goto a
	}
	j = Fn1786(m, S)
	a = m.M
	if j == 0 {
		goto a
	}
	an = Fn2354(m, c, 16851509, j)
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
	Fn2323(m, j)
	a = m.M
j:
	if an == -1 {
		goto a
	}
	k = Fn1786(m, T)
	a = m.M
	if k == 0 {
		goto a
	}
	ao = Fn2354(m, c, 16793765, k)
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
	Fn2323(m, k)
	a = m.M
k:
	if ao == -1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r+4)))
	Fn4462(m, ap, c)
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
	Fn2323(m, c)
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
	B = 16899772
	goto q
s:
	F = E
	goto t
u:
	n = E
	goto v
w:
	aj = Fn9540(m, n)
	a = m.M
	ak = Fn3307(m, n, aj)
	a = m.M
	e = ak
	goto x
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, d, u, b, c, v, w, g, x, h, y, i, z int32
	var A, j, e, k, l, n, B, C, o, p, D, E, f int32
	_ = E
	if l1 == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[35]))
		Fn4467(m, q, 16889115)
		a = m.M
		return -1
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&1 == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, t, 16845936)
		a = m.M
		return -1
	}
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	c = Fn1789(m, l1, b+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == d {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, w, 16876685)
	a = m.M
d:
	m.G0 = b + 16
	if 0 < c {
		goto e
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if h == g {
		i = g
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = y
f:
	if i != 0 {
		f = -1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, z, 16851307)
	a = m.M
	return -1
a:
	return f
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c == A {
		f = d
		goto a
	}
	j = l0 + 32
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = l0 + 40
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		o = e
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	B = Fn6824(m, l0, e, l)
	a = m.M
	if n <= B {
		goto g
	}
	return -1
b:
	p = Fn2579(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	E = Fn1228(m, D)
	a = m.M
	return -1
c:
	Fn2582(m, o)
	a = m.M
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	o = C
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = c
	f = d
	goto a
}
func Fn7132(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, E, F, G, b, r, s, H, I, e, t, J, K, L, u, j int32
	var d, k, v, l, w, n, x, o, y, p, z, f, N, O, P, Q int32
	var A, g, R, S, T, U, B, h, V, W, X, Y, C, i, Z, aa int32
	var ab, ac, D, c int32
	_ = F
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 19619052 {
		goto b
	}
	E = Fn2866(m, q, 19619052)
	a = m.M
	if E != 0 {
		goto b
	}
	F = Fn4492(m)
	a = m.M
	b = 0
g:
	r = 16889865
	s = Fn9540(m, r)
	a = m.M
	if -1 < s {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, I, 16876201)
	a = m.M
	j = H
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	d = -1
	if j == 0 {
		c = d
		goto a
	}
	k = 0
	v = Fn2882(m, k, 19882372, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	if v == 0 {
		c = d
		goto a
	}
	l = 0
	w = Fn2882(m, l, 19882392, l, l0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		c = d
		goto a
	}
	n = 0
	x = Fn2882(m, n, 19882412, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = x
	if x == 0 {
		c = d
		goto a
	}
	o = 0
	y = Fn2882(m, o, 19882432, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	if y == 0 {
		c = d
		goto a
	}
	p = 0
	z = Fn2882(m, p, 19882452, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	if z == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn2836(m, f)
	a = m.M
	if N != 0 {
		goto c
	}
	O = Fn2928(m, f)
	a = m.M
	if 0 <= O {
		goto c
	}
	A = -1
j:
	if A < 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = Fn2836(m, g)
	a = m.M
	if R != 0 {
		goto d
	}
	S = Fn2928(m, g)
	a = m.M
	if 0 <= S {
		goto d
	}
	B = -1
k:
	if B < 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	V = Fn2836(m, h)
	a = m.M
	if V != 0 {
		goto e
	}
	W = Fn2928(m, h)
	a = m.M
	if 0 <= W {
		goto e
	}
	C = -1
l:
	if C < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Z = Fn2836(m, i)
	a = m.M
	if Z != 0 {
		goto f
	}
	aa = Fn2928(m, i)
	a = m.M
	if 0 <= aa {
		goto f
	}
	D = -1
m:
	c = D >> 31
a:
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = G
	goto g
h:
	e = 0
	t = Fn3308(m, r, s, 1, e, e)
	a = m.M
	if t == e {
		u = e
		goto n
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	L = Fn3312(m, K, t, J)
	a = m.M
	u = L
n:
	j = u
	goto i
c:
	P = Fn2857(m, f)
	a = m.M
	Q = Fn5134(m, l0, P, f)
	a = m.M
	A = Q
	goto j
d:
	T = Fn2857(m, g)
	a = m.M
	U = Fn5134(m, l0, T, g)
	a = m.M
	B = U
	goto k
e:
	X = Fn2857(m, h)
	a = m.M
	Y = Fn5134(m, l0, X, h)
	a = m.M
	C = Y
	goto l
f:
	ab = Fn2857(m, i)
	a = m.M
	ac = Fn5134(m, l0, ab, i)
	a = m.M
	D = ac
	goto m
}
func Fn7149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, s, b, t, u, v, g, w, e, h, x, i, y int32
	var z, j, k, l, f, n, o, A, d int32
	var B int64
	_ = w
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 != 0 {
		e = 0
		h = 1
		x = Fn1805(m, l1, c, 17, h, e, h)
		a = m.M
		if x < e {
			d = e
		} else {
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if uint32(i) < 9 {
				j = c | 1
				k = Fn3308(m, j, i, 0, 16795051, 0)
				a = m.M
				if k == 0 {
					d = e
				} else {
					l = l0 + 24
					f = *(*int32)(unsafe.Add(a, uint32(l)))
					*(*int32)(unsafe.Add(a, uint32(l))) = k
					if f == 0 {
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < n {
						} else {
							o = n + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = o
							if o != 0 {
							} else {
								Fn2323(m, f)
								a = m.M
							}
						}
					}
					A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
					B = *(*int64)(unsafe.Add(a, uint32(j+A)))
					*(*int64)(unsafe.Add(a, uint32(l0+12))) = B
					d = 19619644
				}
			} else {
				y = 0
				z = *(*int32)(unsafe.Add(a, _consts[22]))
				Fn4467(m, z, 16905725)
				a = m.M
				d = y
			}
		}
	} else {
		s = m.G0
		b = s - 16
		m.G0 = b
		t = *(*int32)(unsafe.Add(a, _consts[3]))
		if l1 != 19619644 {
			u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			v = *(*int32)(unsafe.Add(a, uint32(u+12)))
			g = v
		} else {
			g = 16896318
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16788313
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16789738
		*(*int32)(unsafe.Add(a, uint32(b))) = 16890200
		w = Fn4454(m, t, 16823403, b)
		a = m.M
		m.G0 = b + 16
		d = 0
	}
	m.G0 = c + 32
	return d
}
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	k = Fn4625(m, l2, l3, d, l4, 19883640, j, j, d, d, b+4)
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
	o = 16893528
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = Fn4454(m, B, o, f)
	a = m.M
	p = A
g:
	m.G0 = f + 16
	E = *(*int32)(unsafe.Add(a, uint32(p+20)))
	h = 0
	e = Fn7147(m, l0, w, h)
	a = m.M
	if e == h {
		c = h
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = 0
	g = Fn920(m, E, b+8, -2147483646, q)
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
	Fn2323(m, e)
	a = m.M
c:
	if g == 0 {
		c = q
		goto a
	}
	i = 19619644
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
	Fn2323(m, g)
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
	o = 16899772
	goto f
}
func Fn7228(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, W, X, Y, q, u, v, Z, aa, o, w, ab, ac, ad, x, r int32
	var c, y, ae, p, z, af, ag, A, ah, ai, B, aj, ak, al, am, d int32
	var e, an, C, D, s, E, f, ao, F, G, g, ap, H, I, h, aq int32
	var J, K, i, ar, L, N, j, as, O, P, k, at, Q, R, l, au int32
	var S, T, n, av, U, V, b int32
	_, _ = X, al
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 19619052 {
		goto l
	}
	W = Fn2866(m, t, 19619052)
	a = m.M
	if W != 0 {
		goto l
	}
	X = Fn4492(m)
	a = m.M
	q = 0
n:
	u = 16891558
	v = Fn9540(m, u)
	a = m.M
	if -1 < v {
		goto o
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, aa, 16876201)
	a = m.M
	r = Z
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	c = -1
	if r == 0 {
		b = c
		goto a
	}
	y = *(*int32)(unsafe.Add(a, _consts[32]))
	ae = m.G0
	p = ae - 16
	m.G0 = p
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z == 19619052 {
		goto m
	}
	af = Fn2866(m, z, 19619052)
	a = m.M
	if af != 0 {
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ag, 16899825)
	a = m.M
	d = -1
b:
	m.G0 = p + 16
	if d < 0 {
		b = c
		goto a
	}
	e = Fn1784(m, 4096)
	a = m.M
	an = Fn5134(m, l0, 16968546, e)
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
	Fn2323(m, e)
	a = m.M
c:
	if an < 0 {
		b = c
		goto a
	}
	s = 0
	E = Fn2882(m, s, 19884916, s, l0, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q+4))) = E
	if E == 0 {
		b = c
		goto a
	}
	f = Fn1784(m, 1)
	a = m.M
	ao = Fn5134(m, l0, 16964358, f)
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
	Fn2323(m, f)
	a = m.M
d:
	if ao < 0 {
		b = c
		goto a
	}
	g = Fn1784(m, 512)
	a = m.M
	ap = Fn5134(m, l0, 16967065, g)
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
	Fn2323(m, g)
	a = m.M
e:
	if ap < 0 {
		b = c
		goto a
	}
	h = Fn1784(m, 2)
	a = m.M
	aq = Fn5134(m, l0, 16947338, h)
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
	Fn2323(m, h)
	a = m.M
f:
	if aq < 0 {
		b = c
		goto a
	}
	i = Fn1784(m, 4096)
	a = m.M
	ar = Fn5134(m, l0, 16957286, i)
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
	Fn2323(m, i)
	a = m.M
g:
	if ar < 0 {
		b = c
		goto a
	}
	j = Fn1784(m, 8192)
	a = m.M
	as = Fn5134(m, l0, 16962609, j)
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
	Fn2323(m, j)
	a = m.M
h:
	if as < 0 {
		b = c
		goto a
	}
	k = Fn1784(m, 16384)
	a = m.M
	at = Fn5134(m, l0, 16965945, k)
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
	Fn2323(m, k)
	a = m.M
i:
	if at < 0 {
		b = c
		goto a
	}
	l = Fn1784(m, 1)
	a = m.M
	au = Fn5134(m, l0, 16964711, l)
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
	Fn2323(m, l)
	a = m.M
j:
	if au < 0 {
		b = c
		goto a
	}
	n = Fn1784(m, 2)
	a = m.M
	av = Fn5134(m, l0, 16964700, n)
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
	Fn2323(m, n)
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
	w = Fn3308(m, u, v, 1, o, o)
	a = m.M
	if w == o {
		x = o
		goto q
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = Fn3312(m, ac, w, ab)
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
	ah = Fn4469(m)
	a = m.M
	if ah != 0 {
		d = A
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, ai, 16965334)
	a = m.M
	d = A
	goto b
r:
	B = Fn2277(m, l0)
	a = m.M
	if B == 0 {
		aj = *(*int32)(unsafe.Add(a, _consts[4]))
		ak = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = ak
		al = Fn4454(m, aj, 16940840, p)
		a = m.M
		d = -1
		goto b
	}
	am = Fn2031(m, B, 16838532, y)
	a = m.M
	d = am
	goto b
}
func Fn7248(m *base.Module, l0 int32, l1 int32) int32 {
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
		v = Fn4600(m, l1, l1+16, u, 16849306, d+12, 0)
		a = m.M
		i = v
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4467(m, t, 16900702)
		a = m.M
		i = s
	}
	m.G0 = d + 16
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if j != 1 {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[8]))
			B = Fn4454(m, A, 16933384, b)
			a = m.M
			Fn519(m, b+48)
			a = m.M
			c = z
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+56))
			if w == 4 {
				C = *(*int32)(unsafe.Add(a, uint32(b)+48))
				e = Fn9322(m, 1, C, b+32, 16)
				a = m.M
				if e != 0 {
					Fn519(m, b+48)
					a = m.M
					k = Fn9540(m, e)
					a = m.M
					if -1 < k {
						l = 0
						H = Fn3308(m, e, k, 1, l, l)
						a = m.M
						n = H
					} else {
						F = 0
						G = *(*int32)(unsafe.Add(a, _consts[2]))
						Fn4467(m, G, 16876201)
						a = m.M
						n = F
					}
					c = n
				} else {
					f = 0
					D = *(*int32)(unsafe.Add(a, _consts[32]))
					E = Fn4495(m, D, f, f)
					a = m.M
					Fn519(m, b+48)
					a = m.M
					c = f
				}
			} else {
				x = 0
				y = *(*int32)(unsafe.Add(a, _consts[8]))
				Fn4467(m, y, 16877871)
				a = m.M
				Fn519(m, b+48)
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
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, E, b, F, t, G, H, u, I, J, h, K, L, N, n, o int32
	var O, v, P, w, p, Q, R, S, c, T, i, j, U, V, e, W int32
	var x, k, y, z, d, X, A, B, q, r, C, f, D, l, Y int32
	var g, Z int64
	_, _ = W, X
	s = 0
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	if uint32(l2+-1) < 2 {
		goto d
	}
	F = Fn4626(m, 16921595, l2, 1, 2)
	a = m.M
	if F == 0 {
		l = s
		goto b
	}
d:
	t = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = Fn524(m, G, b, t)
	a = m.M
	if H != 0 {
		l = t
		goto b
	}
	u = 0
	if l2 < 2 {
		p = u
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	J = m.G0
	h = J - 16
	m.G0 = h
	K = Fn1789(m, I, h+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if L == 0 {
		n = K
		goto e
	}
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, N, 16788227)
	a = m.M
	n = -1
e:
	m.G0 = h + 16
	if n != -1 {
		p = n
		goto c
	}
	o = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if v == o {
		w = o
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = P
f:
	if w != 0 {
		l = o
		goto b
	}
	p = -1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q
	Z = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	S = Fn7265(m, l0, 1, 3255, b+48, Z)
	a = m.M
	if S < 0 {
		D = u
		goto g
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if 1029 < uint32(c+5) {
		goto h
	}
	f = c<<4 + 19674560
a:
	D = f
g:
	l = D
b:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if Y == 0 {
		goto i
	}
	Fn519(m, b)
	a = m.M
i:
	m.G0 = b + 64
	return l
h:
	if 2147483646 < uint32(c+1073741823) {
		goto j
	}
	T = 0
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202])))
	if j == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[202]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[203]))) = V + -1
	Fn2386(m, j)
	a = m.M
	k = j
l:
	y = c >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = c ^ y - y
	z = 8
	*(*int32)(unsafe.Add(a, uint32(k+z))) = int32(uint32(c)>>30)&2 | z
	f = k
	goto a
j:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto m
	}
	X = Fn4493(m)
	a = m.M
	f = 0
	goto a
k:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		W = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	x = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = x + 1
n:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	k = e
	goto l
m:
	A = c >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = B + 1
o:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(c)>>30)&2 | 16
	q = d + 12
	r = c ^ A - A
p:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	C = int32(uint32(r) >> 30)
	if C != 0 {
		q = q + 4
		r = C
		goto p
	}
	f = d
	goto a
}
func Fn7296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	i = Fn4625(m, l1, l2, c, l3, 19886848, h, h, c, c, b+24)
	a = m.M
	if i == c {
		e = c
		goto a
	}
	f = i
c:
	o = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*int32)(unsafe.Add(a, uint32(g+804)))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if p == j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	q = *(*int32)(unsafe.Add(a, _consts[35]))
	r = Fn4454(m, q, 16849550, b+16)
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
		t = *(*int32)(unsafe.Add(a, _consts[35]))
		u = Fn4454(m, t, 16998104, b)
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
	e = 19619644
	goto a
}
func Fn7341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	j = Fn4625(m, l2, l3, e, l4, 19888144, q, q, e, e, h+8)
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
	Q = Fn7315(m, r, l0, k, s)
	a = m.M
	d = Q
a:
	m.G0 = h + 16
	return d
d:
	T = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w+136)))
	if x != 0 {
		y = x
		goto g
	}
	l = Fn4287(m)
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
	f = *(*int32)(unsafe.Add(a, _consts[12]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109])))
	if g == U {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = W + -1
	Fn2386(m, g)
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
	C = *(*int32)(unsafe.Add(a, _consts[12]))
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
	p = Fn7315(m, v, l0, u, c)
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
	Fn2323(m, c)
	a = m.M
	d = p
	goto a
e:
	c = A
	goto k
h:
	z = Fn4588(m, 19655200)
	a = m.M
	if z != 0 {
		b = z
		goto i
	}
	A = 0
	goto e
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, T, U, V, e, W, X, Y, j, s, Z, t, aa, u, ab, c int32
	var ac, ad, ae, f, af, v, w, x, y, ag, k, l, z, ah, g, A int32
	var B, ai, C, d, D, E, F, aj, G, ak, H, n, al, am, I, b int32
	var o, an, ao, J, K, L, N, ap, aq, p, O, ar, as, at, P, q int32
	var h, Q, R, i, au, av, aw, S int32
	_, _ = am, at
	if l2 == 2 {
		goto l
	}
	r = 2
	T = Fn4626(m, 16932780, l2, r, r)
	a = m.M
	if T == 0 {
		return 0
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = m.G0
	e = V - 16
	m.G0 = e
	W = Fn1789(m, U, e+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == 0 {
		j = W
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, Y, 16788227)
	a = m.M
	j = -1
m:
	m.G0 = e + 16
	if j != -1 {
		goto n
	}
	s = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if t == s {
		u = s
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = aa
o:
	if u != 0 {
		return 0
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn509(m, ab)
	a = m.M
	if c == 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
	Fn4503(m, 16937622, 714)
	a = m.M
c:
	C = -1
r:
	d = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	Fn2323(m, c)
	a = m.M
e:
	if d != -1 {
		goto s
	}
p:
	F = 0
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if G == F {
		H = F
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ak
t:
	if H == 0 {
		goto f
	}
	return 0
u:
	I = 0
	b = Fn774(m, d, I)
	a = m.M
	if b == 0 {
		S = I
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if o == 0 {
		J = b
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if an == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+20)))
	K = ao
w:
	L = 2147483647
	if uint32(d) < uint32(L) {
		goto x
	}
	N = L
i:
	ap = Fn4657(m)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = aq
	p = Fn9186(m, j, K, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[188]))
	Fn4658(m, ap)
	a = m.M
	if -1 < p {
		goto j
	}
	if O != 27 {
		goto j
	}
	ar = Fn7545(m)
	a = m.M
	if ar == 0 {
		goto i
	}
	P = 27
y:
	*(*int32)(unsafe.Add(a, _consts[188])) = P
	q = -1
z:
	if q != -1 {
		goto A
	}
	if b == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	Fn2323(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[12]))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212])))
	if au != 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[212]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[213]))) = b
C:
	return 0
f:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
	al = *(*int32)(unsafe.Add(a, _consts[32]))
	am = Fn4495(m, al, n, n)
	a = m.M
	return n
s:
	if -1 < d {
		goto u
	}
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&1 == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, ae, 16928100)
		a = m.M
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(f)) {
		af = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = af * (1 - f&3)
		goto d
	}
	v = 3
	w = int32(uint32(f) >> (uint(v) % 32))
	x = f & v
	y = w<<2 + c
	ag = *(*int32)(unsafe.Add(a, uint32(y+8)))
	k = ag
	l = y + 4
	z = w + -1
D:
	if 3 < uint32(k) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	g = ah | k<<30
	A = z + -1
	if 0 < A {
		k = g
		l = l + -4
		z = A
		goto D
	}
	if g < 0 {
		goto E
	}
	d = g * (1 - x)
	goto d
b:
	ai = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ai, 16800745)
	a = m.M
	goto c
E:
	if uint32(x) < 2 {
		goto b
	}
	B = -2147483648
	if g == B {
		C = B
		goto r
	}
	goto b
g:
	return S
A:
	aw = Fn776(m, b, q)
	a = m.M
	S = aw
	goto g
h:
	K = J
	goto w
v:
	J = o + 16
	goto h
x:
	N = d
	goto i
j:
	if -1 < p {
		q = p
		goto z
	}
	as = *(*int32)(unsafe.Add(a, _consts[32]))
	at = Fn4497(m, as)
	a = m.M
	P = O
	goto y
k:
	goto C
B:
	Fn2582(m, b)
	a = m.M
	goto k
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	N = Fn4626(m, 16891239, l2, s, s)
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
	Q = Fn1789(m, O, h+12)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if R == 0 {
		i = Q
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, S, 16788227)
	a = m.M
	i = -1
j:
	m.G0 = h + 16
	if i != -1 {
		goto k
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn4503(m, 16937622, 1591)
	a = m.M
	g = -1
d:
	m.G0 = e + 16
	D = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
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
	x = Fn509(m, j)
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
	Fn2323(m, b)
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
	Z = Fn1805(m, b, e+z, z, k, k, k)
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
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	af = Fn5582(m, ae, 16891249, 16864298, d)
	a = m.M
	m.G0 = l + G
	if af < 0 {
		c = ac
		goto a
	}
t:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, n)
	a = m.M
	if 0 <= g {
		goto u
	}
	I = 28
v:
	*(*int32)(unsafe.Add(a, _consts[188])) = I
	o = -1
w:
	if n != 0 {
		goto x
	}
	Fn5245(m, 16932635, 17018182)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if o != 0 {
		goto y
	}
	c = 19619644
	goto a
z:
	c = 0
	goto a
u:
	H = Fn9202(m, i, g)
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
	ag = *(*int32)(unsafe.Add(a, _consts[188]))
	if ag != 27 {
		goto f
	}
	ah = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	p = f + 12
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J&16 == ah {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ai & -17
	Fn4587(m, f)
	a = m.M
B:
	if J&8 == 0 {
		goto g
	}
	aj = Fn4669(m, f)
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
	Fn5299(m, n)
	a = m.M
	goto A
g:
	ak = *(*int32)(unsafe.Add(a, uint32(f+8)))
	al = Fn5362(m)
	a = m.M
	if al == 0 {
		goto i
	}
	am = Fn5336(m)
	a = m.M
	if ak != am {
		goto i
	}
	an = Fn7546(m, f)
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
	ao = *(*int32)(unsafe.Add(a, _consts[32]))
	ap = Fn4495(m, ao, r, r)
	a = m.M
	c = r
	goto a
}
func Fn7490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, t, c, h, i, j, u, v, k, b, w, l, x, n, y, z int32
	var A, d, B, C, D, e, f, E, o, F, p, g, q, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 == 0 {
		goto e
	}
	c = Fn2348(m, l0, l3)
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
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, z, 16808859)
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
	Fn2323(m, b)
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
	h = Fn506(m, c, l1)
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
	Fn2323(m, c)
	a = m.M
d:
	if h != 0 {
		b = h
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, v, 16898388)
	a = m.M
	return u
i:
	A = m.G0
	d = A - 16
	m.G0 = d
	B = Fn1789(m, b, d+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		e = B
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, D, 16788227)
	a = m.M
	e = -1
j:
	m.G0 = d + 16
	if e != -1 {
		goto k
	}
	f = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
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
func Fn7577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, S, v, h, T, U, V, d, W, X, Y, w, Z, e, aa, ab int32
	var ac, ad, ae, af, k, ag, x, l, ah, ai, aj, y, ak, al, am, f int32
	var n, z, i, A, an, B, o, j, C, g, ao, p, ap, D, E, F int32
	var G, H, I, q, r, J, K, L, c, s, N, O, b, P, aq, Q int32
	var ar, R, t int32
	_ = Z
	if l2 == 2 {
		goto d
	}
	u = 2
	S = Fn4626(m, 16810225, l2, u, u)
	a = m.M
	if S == 0 {
		return 0
	}
d:
	v = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	T = *(*int32)(unsafe.Add(a, uint32(h+v)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		goto e
	}
	V = m.G0
	d = V - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	if h != 19619644 {
		goto f
	}
	w = 16896318
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16835469
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16982853
	*(*int32)(unsafe.Add(a, uint32(d))) = 16810225
	Z = Fn4454(m, W, 16823403, d)
	a = m.M
	m.G0 = d + 16
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aa == 19608672 {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, ac, 16785316)
	a = m.M
	return ab
f:
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	w = Y
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&2 != 0 {
		goto i
	}
	Fn4503(m, 16937432, 333)
	a = m.M
	k = -1
j:
	if k < 1 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = k
	l = ag
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto m
	}
	y = x + -1
	if y != 0 {
		x = y
		l = l + 4
		goto l
	}
k:
	am = m.G0
	f = am - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 749 < n {
		b = 0
		goto a
	}
	z = Fn3380(m, h, f+12)
	a = m.M
	if z != 0 {
		goto n
	}
	b = 0
a:
	m.G0 = f + 16
	if b != 0 {
		t = b
		goto b
	}
	P = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if Q == P {
		R = P
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = ar
o:
	if R != 0 {
		t = b
		goto b
	}
	t = 19619644
b:
	return t
i:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	k = af
	goto j
m:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, al, 16814714)
	a = m.M
	return ak
n:
	i = Fn2579(m, 160)
	a = m.M
	if i == 0 {
		goto p
	}
	A = 0
	if !(A < n) {
		Fn2582(m, i)
		a = m.M
		b = A
		goto a
	}
	B = 0
	o = B
	j = B
	C = n
	g = 2147483647
q:
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	p = *(*int32)(unsafe.Add(a, uint32(ao+o)))
	ap = Fn3440(m, h, p)
	a = m.M
	if ap != 0 {
		c = j
		s = g
		goto c
	}
	D = Fn3380(m, p, f+8)
	a = m.M
	if D == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = 6
	H = base.I32_div_s((F+E)<<1+G, G)
	I = g + -1
	if H < I {
		goto s
	}
	q = I
t:
	r = Fn5864(m, z, E, D, F, q, i)
	a = m.M
	if q < r {
		c = j
		s = g
		goto c
	}
	J = base.B2i32(j == 0) | base.B2i32(r < g)
	if J != 0 {
		goto u
	}
	K = g
v:
	if J != 0 {
		goto w
	}
	L = j
x:
	c = L
	s = K
c:
	N = C + -1
	if N != 0 {
		o = o + 4
		j = c
		C = N
		g = s
		goto q
	}
	Fn2582(m, i)
	a = m.M
	if c != 0 {
		goto y
	}
	b = 0
	goto a
p:
	an = Fn4493(m)
	a = m.M
	b = an
	goto a
r:
	Fn2582(m, i)
	a = m.M
	b = 0
	goto a
s:
	q = H
	goto t
u:
	K = r
	goto v
w:
	L = p
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	b = c
	goto a
}
func Fn7596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, I, s, o, J, b, j, K, L, N, c, p, k, l, O, P int32
	var t, d, u, v, w, x, y, q, z, Q, A, R, g, h, S, B int32
	var C, D, r, T, U, e, f, E, F, G, H, i int32
	n = 0
	I = m.G0
	s = 16
	o = I - s
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = l3
	J = m.G0
	b = J - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	j = Fn5126(m, l2, n)
	a = m.M
	if j < n {
		c = n
		goto b
	}
	if j != 0 {
		goto f
	}
	c = 19619644
b:
	m.G0 = b + 16
	if c != 0 {
		goto g
	}
	i = 0
a:
	m.G0 = o + 16
	return i
g:
	if l1 != 0 {
		goto h
	}
	r = 0
i:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	U = Fn900(m, T, l0, c, r)
	a = m.M
	e = r
	f = U
c:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if e == 0 {
		i = f
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		i = f
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		i = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	i = f
	goto a
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	if j == 1 {
		L = Fn5127(m, b+8, b+4)
		a = m.M
		c = L
		goto b
	}
	N = Fn5128(m, b+8, b+4, 0, j)
	a = m.M
	c = N
	goto b
h:
	p = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	if l == p {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34]))) = P + -1
	Fn2386(m, l)
	a = m.M
	d = l
k:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	z = d + -4
	Q = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | Q&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = u
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 19614452
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = u
	A = v + 3824
	R = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = R + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = q
	g = d
l:
	if g == 0 {
		e = 0
		f = p
		goto c
	}
	h = Fn1784(m, l1)
	a = m.M
	if h == 0 {
		e = g
		f = p
		goto c
	}
	S = Fn2031(m, g, 16921998, h)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto e
	}
	Fn2323(m, h)
	a = m.M
e:
	D = 0
	if S < D {
		e = g
		f = D
		goto c
	}
	r = g
	goto i
j:
	t = Fn4588(m, 19611248)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	Fn1928(m, 19614452)
	a = m.M
	g = 0
	goto l
}
func Fn7628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, I, b, J, K, L, y, N, c, d, g, e, z, f, O, A int32
	var P, Q, l, h, n, o, R, B, S, T, q, C, U, D, V, i int32
	var W, X, j, r, Y, Z, aa, E, ab, ac, F, G, s, t, u, v int32
	var ad, k, ae, af, H, w, ag, ah, p int32
	x = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J<<8 | K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if l2 != 0 {
		goto h
	}
	y = l1
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + N
	c = b + 28
	d = b + 24
	g = b + 20
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = e & 3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 2 {
		goto d
	}
	if z != 0 {
		goto d
	}
	O = base.I32_rem_u_s(e, int32(400))
	A = 29
	P = base.I32_rem_u_s(e, int32(100))
	if P != 0 {
		l = A
		goto e
	}
	if O == 0 {
		l = A
		goto e
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[214])))
	l = Q
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1 {
		goto j
	}
	if h <= l {
		goto a
	}
j:
	if h != 0 {
		goto k
	}
	n = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < 1 {
		goto l
	}
	if n != 2 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	R = base.I32_rem_u_s(o, int32(400))
	B = 29
	S = base.I32_rem_u_s(o, int32(100))
	if S != 0 {
		q = B
		goto g
	}
	if R == 0 {
		q = B
		goto g
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[214])))
	q = T
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ab+-1) < 9999 {
		F = 0
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, ac, 16906739)
	a = m.M
	F = -1
m:
	G = F
o:
	if G < 0 {
		p = x
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 19897952 {
		goto p
	}
	ad = Fn7579(m, u, t, s, 19897952)
	a = m.M
	p = ad
c:
	m.G0 = b + 32
	return p
h:
	y = x - l1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 31
	goto a
k:
	if h != l+1 {
		goto q
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f + C
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 13 {
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + D
	goto a
q:
	i = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[215])))
	if f < 3 {
		j = i
		goto b
	}
	if z != 0 {
		j = i
		goto b
	}
	W = base.I32_rem_u_s(e, int32(100))
	if W == 0 {
		goto r
	}
	j = i + 1
b:
	r = e + -1
	Y = base.I32_div_s(r, int32(4))
	Z = base.I32_div_s(r, int32(-100))
	aa = base.I32_div_s(r, int32(400))
	E = e*365 + Y + Z + aa + h + j
	if uint32(E+-3652425) < 4291315237 {
		goto n
	}
	Fn7598(m, E+-365, c, d, g)
	a = m.M
	G = 0
	goto o
r:
	X = base.I32_rem_u_s(e, int32(400))
	if X != 0 {
		j = i
		goto b
	}
	j = i + 1
	goto b
p:
	if v == 19900044 {
		k = 0
		ae = Fn7580(m, u, t, s, k, k, k, k, 19619644, k, 19900044)
		a = m.M
		p = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	af = m.G0
	H = 16
	w = af - H
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = Fn910(m, ag, v, 16873617, b)
	a = m.M
	m.G0 = w + H
	p = ah
	goto c
}
func Fn7640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, r, s, t, N, g, O, n, u, P, l, Q, R, S, T int32
	var v, U, V, W, X, h, w, d, i, x, y, o, j, p, z, A int32
	var f, B, C, D, E, F, c, k, G, H, q, I, J, e int32
	var K, Y, Z, aa int64
	_, _ = O, T
	L = m.G0
	b = L - 64
	m.G0 = b
	if l0 != 19897952 {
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
	O = Fn9195(m, t, K, g+r)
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
	*(*int32)(unsafe.Add(a, _consts[188])) = n
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aa
	Q = Fn9377(m, l+8, b+u)
	a = m.M
	if Q != 0 {
		v = n
		goto i
	}
	R = *(*int32)(unsafe.Add(a, _consts[188]))
	if R != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
j:
	S = *(*int32)(unsafe.Add(a, _consts[32]))
	T = Fn4497(m, S)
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
	X = Fn7579(m, U+1900, V+1, W, 19897952)
	a = m.M
	e = X
a:
	m.G0 = b + 64
	return e
g:
	h = 0
	w = 16897411
	d = Fn3310(m, w)
	a = m.M
	if d == h {
		c = h
		goto b
	}
	i = Fn3310(m, w)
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
	k = Fn888(m, c)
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
	Fn2323(m, c)
	a = m.M
e:
	if k == 0 {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	q = Fn920(m, 19712572, b+16, -2147483646, 0)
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
	Fn2323(m, k)
	a = m.M
	e = q
	goto a
d:
	Fn2323(m, d)
	a = m.M
	c = F
	goto b
k:
	j = Fn4799(m, d)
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
	Fn2323(m, i)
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
	p = Fn2349(m, j, i)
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
	Fn2323(m, j)
	a = m.M
	f = p
	goto c
}
func Fn7677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, f, g, b, h, n, o, e, p, q, i, j, c int32
	_ = q
	k = m.G0
	d = k - 16
	m.G0 = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if l != 0 {
		f = 19619644
		g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if g == f {
			c = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19619644
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
			b = Fn920(m, 19723512, d+8, -2147483646, 0)
			a = m.M
			if b != 0 {
				if b != 19619644 {
					h = *(*int32)(unsafe.Add(a, uint32(b+4)))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
					if n&16 == 0 {
						o = *(*int32)(unsafe.Add(a, uint32(h+12)))
						*(*int32)(unsafe.Add(a, uint32(d))) = o
						e = 0
						p = *(*int32)(unsafe.Add(a, _consts[3]))
						q = Fn4454(m, p, 17026225, d)
						a = m.M
						i = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < i {
							c = e
						} else {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = j
							if j != 0 {
								c = e
							} else {
								Fn2323(m, b)
								a = m.M
								c = e
							}
						}
					} else {
						c = b
					}
				} else {
					c = b
				}
			} else {
				c = b
			}
		}
	} else {
		c = 19619644
	}
	m.G0 = d + 16
	return c
}
func Fn7697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	j = 19619644
h:
	k = 8
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+23))))
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = Fn7580(m, P<<(uint(k)%32)|O, N, L, K, J, I, G<<(uint(k)%32)|H<<16|F, j, base.B2i32(S == 0), T)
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
	Fn2323(m, d)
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
	l = 19619644
m:
	W = Fn7589(m, l, 16793667, f)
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
	Fn2323(m, f)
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
	Fn2323(m, b)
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
	u = 19619644
o:
	v = 8
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1+23))))
	aq = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = Fn7580(m, am<<(uint(v)%32)|al, ak, aj, ai, ah, ag, ae<<(uint(v)%32)|af<<16|ad, u, base.B2i32(ap == 0), aq)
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
	w = 19619644
t:
	at = Fn7589(m, w, 16793667, g)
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
	Fn2323(m, g)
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
func Fn7716(m *base.Module, l0 int32, l1 int32) int32 {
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
	if q == 19619644 {
		g = p
		goto b
	}
	v = 16785627
	S = m.G0
	e = S - 48
	m.G0 = e
	w = 19619644
	if q == w {
		c = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l0
	b = Fn913(m, q, v, 16963679, e+32)
	a = m.M
	if b != 19619644 {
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
	k = Fn4821(m, 16897411, 16897287)
	a = m.M
	if k != 0 {
		goto l
	}
	o = 0
d:
	m.G0 = d + 48
	return o
k:
	if c != 19619644 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < F {
		g = p
		goto b
	}
	r = -1
	G = F + r
	*(*int32)(unsafe.Add(a, _consts[7])) = G
	if G != 0 {
		g = r
		goto b
	}
	K = r
	L = 19619644
n:
	Fn2323(m, L)
	a = m.M
	g = K
	goto b
j:
	if b == 0 {
		c = b
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if x == 19897088 {
		goto o
	}
	T = Fn2866(m, x, 19897088)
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
	Fn2323(m, b)
	a = m.M
	c = 0
	goto a
p:
	Y = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = Z
	C = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn4454(m, aa, 17024634, e+16)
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
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = Fn4454(m, W, 16958723, e)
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
	f = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[215])))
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
	u = Fn909(m, k, 17019326, d)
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
	Fn2323(m, k)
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
func Fn7811(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, i, d, c, w, x, y, z, p, q, e, A, B, C, D, r int32
	var l, f, E, F, G, H, s, n, g, I, J, K, L, t, o, h int32
	var N, O, P, Q, u, j, R, S, T, U, v, b int32
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = Fn2882(m, k, 19902788, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	c = -1
	if d == 0 {
		b = c
		goto a
	}
	w = Fn2836(m, d)
	a = m.M
	if w != 0 {
		goto b
	}
	x = Fn2928(m, d)
	a = m.M
	if 0 <= x {
		goto b
	}
	p = -1
h:
	if p < 0 {
		b = c
		goto a
	}
	q = 0
	e = Fn2882(m, q, 19902808, q, l0, 19611248)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	if e == 0 {
		b = c
		goto a
	}
	A = Fn2836(m, e)
	a = m.M
	if A != 0 {
		goto c
	}
	B = Fn2928(m, e)
	a = m.M
	if 0 <= B {
		goto c
	}
	r = -1
i:
	if r < 0 {
		b = c
		goto a
	}
	l = 0
	f = Fn2882(m, l, 19902828, l, l0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = f
	if f == 0 {
		b = c
		goto a
	}
	E = Fn2836(m, f)
	a = m.M
	if E != 0 {
		goto d
	}
	F = Fn2928(m, f)
	a = m.M
	if 0 <= F {
		goto d
	}
	s = -1
j:
	if s < 0 {
		b = c
		goto a
	}
	n = 0
	g = Fn2882(m, n, 19902848, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = g
	if g == 0 {
		b = c
		goto a
	}
	I = Fn2836(m, g)
	a = m.M
	if I != 0 {
		goto e
	}
	J = Fn2928(m, g)
	a = m.M
	if 0 <= J {
		goto e
	}
	t = -1
k:
	if t < 0 {
		b = c
		goto a
	}
	o = 0
	h = Fn2882(m, o, 19902868, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h
	if h == 0 {
		b = c
		goto a
	}
	N = Fn2836(m, h)
	a = m.M
	if N != 0 {
		goto f
	}
	O = Fn2928(m, h)
	a = m.M
	if 0 <= O {
		goto f
	}
	u = -1
l:
	if u < 0 {
		b = c
		goto a
	}
	j = 19614920
	R = Fn2836(m, j)
	a = m.M
	if R != 0 {
		goto g
	}
	S = Fn2928(m, j)
	a = m.M
	if 0 <= S {
		goto g
	}
	v = -1
m:
	b = v >> 31
a:
	return b
b:
	y = Fn2857(m, d)
	a = m.M
	z = Fn5134(m, l0, y, d)
	a = m.M
	p = z
	goto h
c:
	C = Fn2857(m, e)
	a = m.M
	D = Fn5134(m, l0, C, e)
	a = m.M
	r = D
	goto i
d:
	G = Fn2857(m, f)
	a = m.M
	H = Fn5134(m, l0, G, f)
	a = m.M
	s = H
	goto j
e:
	K = Fn2857(m, g)
	a = m.M
	L = Fn5134(m, l0, K, g)
	a = m.M
	t = L
	goto k
f:
	P = Fn2857(m, h)
	a = m.M
	Q = Fn5134(m, l0, P, h)
	a = m.M
	u = Q
	goto l
g:
	T = Fn2857(m, j)
	a = m.M
	U = Fn5134(m, l0, T, j)
	a = m.M
	v = U
	goto m
}
func Fn7815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, K, L, N, r, s, g, k, c, t, u, v, w, x int32
	var O, P, Q, y, R, z, A, B, C, b, S, h, i, T, U, e int32
	var V, D, j, E, F, d, W, G, H, l, n, I, f, J int32
	_, _ = V, W
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < o {
		b = o
		goto b
	}
	q = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = 0
	s = p
	g = L
	k = N
e:
	c = *(*int32)(unsafe.Add(a, uint32(g+k<<2+4)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
f:
	u = Fn2344(m, c, l1, 2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	Fn2323(m, c)
	a = m.M
c:
	x = 0
	if u < x {
		J = x
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if K == O {
		goto g
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[35]))
	Fn4467(m, Q, 16860992)
	a = m.M
	return P
d:
	return J
b:
	if 1029 < uint32(b+5) {
		goto h
	}
	f = b<<4 + 19674560
a:
	J = f
	goto d
i:
	b = B
	goto b
g:
	y = k + 1
	if y != 64 {
		z = g
		A = y
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+260)))
	z = R
	A = 0
j:
	B = u + r
	C = s + -1
	if 0 < C {
		r = B
		s = C
		g = z
		k = A
		goto e
	}
	goto i
h:
	if 2147483646 < uint32(b+1073741823) {
		goto k
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[12]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	if i == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203]))) = U + -1
	Fn2386(m, i)
	a = m.M
	j = i
m:
	E = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ E - E
	F = 8
	*(*int32)(unsafe.Add(a, uint32(j+F))) = int32(uint32(b)>>30)&2 | F
	f = j
	goto a
k:
	d = Fn2589(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	W = Fn4493(m)
	a = m.M
	f = 0
	goto a
l:
	e = Fn2589(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4493(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 19610276
	D = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = D + 1
o:
	Fn2386(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto m
n:
	G = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 19610276
	H = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = H + 1
p:
	Fn2386(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	l = d + 12
	n = b ^ G - G
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	I = int32(uint32(n) >> 30)
	if I != 0 {
		l = l + 4
		n = I
		goto q
	}
	f = d
	goto a
}
func Fn7879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				t = *(*int32)(unsafe.Add(a, _consts[216]))
				Fn4467(m, t, 16906327)
				a = m.M
				b = s
			}
		} else {
			if l1 != 19619644 {
				n = *(*int32)(unsafe.Add(a, uint32(h+12)))
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = n
				o = 0
				p = *(*int32)(unsafe.Add(a, _consts[3]))
				q = Fn4454(m, p, 16799058, c)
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
func Fn7915(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 19904408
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = Fn4454(m, H, 16899538, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn920(m, 19720720, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 19571608 {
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
	Fn2323(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4467(m, K, 16996825)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 19571608 {
		b = 19571608
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[217]))
	if !(w <= 1073741823) {
		b = 19571608
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[217])) = x
	if x != 0 {
		b = 19571608
		goto a
	}
	y = 19571608
	Fn2323(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7916(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 19904408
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = Fn4454(m, H, 16899538, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn920(m, 19719576, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 19571608 {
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
	Fn2323(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4467(m, K, 16996857)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 19571608 {
		b = 19571608
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[217]))
	if !(w <= 1073741823) {
		b = 19571608
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[217])) = x
	if x != 0 {
		b = 19571608
		goto a
	}
	y = 19571608
	Fn2323(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7917(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = 19904408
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
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	I = Fn4454(m, H, 16899538, f)
	a = m.M
	k = G
c:
	m.G0 = f + 16
	t = 12
	J = *(*int32)(unsafe.Add(a, uint32(k+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	g = 0
	c = Fn920(m, 19724220, d+t, -2147483647, g)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	if c == 19571608 {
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
	Fn2323(m, c)
	a = m.M
e:
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	Fn4467(m, K, 16996793)
	a = m.M
	b = g
a:
	m.G0 = d + 16
	return b
h:
	if l1 != 19571608 {
		b = 19571608
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[217]))
	if !(w <= 1073741823) {
		b = 19571608
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[217])) = x
	if x != 0 {
		b = 19571608
		goto a
	}
	y = 19571608
	Fn2323(m, y)
	a = m.M
	b = y
	goto a
}
func Fn7984(m *base.Module, l0 int32, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, x, 16883995)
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
	Fn2323(m, g)
	a = m.M
	return 0
b:
	return -1
e:
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, D, 16905793)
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
	C = Fn816(m, i, b)
	a = m.M
	if C < 0 {
		goto b
	}
	goto c
h:
	if b == 0 {
		d = 19690960
		goto a
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4467(m, z, 16905618)
		a = m.M
		d = y
		goto a
	}
	c = Fn2589(m, b+17)
	a = m.M
	if c == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 19575216
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = n + 1
n:
	Fn2386(m, c)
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
	o = Fn4493(m)
	a = m.M
	if o != 0 {
		p = o
		goto o
	}
	q = 0
	goto p
}
func Fn8077(m *base.Module, l0 int32, l1 int32) int32 {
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
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, z, 16929108)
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
		D = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, D, 16900995)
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
	I = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, I, 16900702)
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
	q = 19619644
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
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == P {
		goto f
	}
	c = Fn2349(m, j, 19721116)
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
	K = Fn4600(m, l1, l1+16, J, 16788974, g+12, 0)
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
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4466(m, h, T, 16896653)
	a = m.M
	d = S
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	U = Fn2373(m, c)
	a = m.M
	if U != 0 {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Z = Fn4459(m, h, Y, 16904163, e)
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
	Fn2323(m, c)
	a = m.M
	d = i
	goto a
i:
	aa = Fn910(m, h, c, 17019424, b)
	a = m.M
	i = aa
	goto j
}
func Fn8088(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn2323(m, d)
	a = m.M
a:
	return 0
b:
	g = Fn9540(m, l1)
	a = m.M
	if -1 < g {
		goto e
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, u, 16876201)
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
	v = Fn3308(m, l1, g, 1, h, h)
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
func Fn8192(m *base.Module, l0 int32) int32 {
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
	j = Fn9547(m, i, 46)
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
	Fn3245(m, l)
	a = m.M
	Q = Fn3325(m, l, 17013643, b)
	a = m.M
	if -1 < Q {
		goto g
	}
	Fn3249(m, c+12)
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
	V = Fn1789(m, o, f+12)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if W == 0 {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, X, 16876685)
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
	x = Fn9547(m, w, 46)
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
	Fn3245(m, B)
	a = m.M
	ad = Fn3325(m, B, 17017859, A)
	a = m.M
	if -1 < ad {
		goto n
	}
	Fn3249(m, d+12)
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
	R = Fn3264(m, c+12)
	a = m.M
	n = R
	goto h
k:
	af = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(af+12)))
	E = Fn9547(m, D, 46)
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
	Fn3245(m, I)
	a = m.M
	ai = Fn3325(m, I, 17017689, H)
	a = m.M
	if -1 < ai {
		goto r
	}
	Fn3249(m, e+12)
	a = m.M
	J = 0
s:
	m.G0 = e + 48
	h = J
	goto c
j:
	p = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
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
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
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
	Fn2323(m, g)
	a = m.M
b:
	goto a
l:
	y = x + 1
	goto m
n:
	ae = Fn3264(m, d+12)
	a = m.M
	C = ae
	goto o
p:
	F = E + 1
	goto q
r:
	aj = Fn3264(m, e+12)
	a = m.M
	J = aj
	goto s
}
func Fn8203(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, F, b, d, G, H, p, I, q, i, J, K, j, r, s, t int32
	var u, L, v, N, w, k, x, e, f, y, z, c, A, g, O, P int32
	var Q, R, S, T, U, h, B, V, W, C, l, D, X, Y, E, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < o {
		c = o
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn592(m, F)
	a = m.M
	if b == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&33554432 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	q = d + 8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if I <= i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(J+i<<2))) = b
	j = 0
d:
	if j != 0 {
		goto j
	}
	return b
b:
	return n
a:
	A = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	O = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if O != 0 {
		goto k
	}
	return 0
g:
	u = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if v == u {
		w = u
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = N
l:
	if w == 0 {
		goto m
	}
	return 0
j:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		n = r
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		n = r
		goto b
	}
	Fn2323(m, b)
	a = m.M
	return 0
c:
	Fn4503(m, 16937432, 569)
	a = m.M
	j = -1
	goto d
i:
	K = Fn1700(m, d, b)
	a = m.M
	j = K
	goto d
m:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	x = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == k {
		c = k
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		c = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		c = f
		goto a
	}
	Fn2323(m, e)
	a = m.M
	c = f
	goto a
k:
	P = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&2 != 0 {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, S, 16785342)
	a = m.M
	l = R
e:
	D = c + 1
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if D < Y {
		goto o
	}
	E = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = E
	n = l
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(T) <= uint32(c) {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+12)))
	h = *(*int32)(unsafe.Add(a, uint32(U+c<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		C = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	l = h
	goto e
f:
	l = C
	goto e
q:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn4462(m, W, 19697728)
	a = m.M
	C = V
	goto f
o:
	E = D
	goto p
}
func Fn8211(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, b, e, q, c, h, i, f, j, k, d, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+112)))
d:
	b = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 19619644 {
		goto e
	}
	if e != 19571784 {
		goto f
	}
e:
	q = Fn2345(m, b)
	a = m.M
	d = q
b:
	if d != 0 {
		goto g
	}
	return b
a:
	return 0
f:
	c = Fn903(m, e, b)
	a = m.M
	if c != 0 {
		goto h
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
	Fn2323(m, b)
	a = m.M
	return 0
h:
	f = Fn2345(m, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = f
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = f
		goto b
	}
	Fn2323(m, c)
	a = m.M
	d = f
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto c
	}
	Fn2323(m, b)
	a = m.M
c:
	if -1 < d {
		goto d
	}
	goto a
	goto a
}
func Fn8259(m *base.Module, l0 int32) int32 {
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
	Fn2323(m, c)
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
	Fn2323(m, e)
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
	Fn2323(m, b)
	a = m.M
	if u != 0 {
		b = u
		goto f
	}
	goto c
	goto c
}
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
		t = Fn524(m, l0, l4, d)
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
				z = *(*int32)(unsafe.Add(a, _consts[8]))
				Fn4467(m, z, 16965260)
				a = m.M
				Fn519(m, l4)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(l4))) = l
				b = l
			}
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			v = *(*int32)(unsafe.Add(a, uint32(u+12)))
			*(*int32)(unsafe.Add(a, uint32(c))) = v
			w = *(*int32)(unsafe.Add(a, _consts[3]))
			x = Fn4454(m, w, 17024725, c)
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
func Fn8280(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, i, t, o, u, p, v, q, w, e, O, x, y, f, P, z int32
	var A, b, Q, B, r, s, C, c, R, D, E, S, j, k, T, U int32
	var g, V, F, l, G, d, W, H, I, J, h, X, K, L, N int32
	_, _ = Q, V
	n = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = Fn2882(m, n, 19915568, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == 0 {
		goto a
	}
	o = 0
	u = Fn2882(m, o, 19915588, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+4))) = u
	if u == 0 {
		goto a
	}
	p = 0
	v = Fn2882(m, p, 19915608, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = v
	if v == 0 {
		goto a
	}
	q = 0
	w = Fn2882(m, q, 19915628, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = w
	if w == 0 {
		goto a
	}
	e = Fn1784(m, 20230612)
	a = m.M
	O = Fn5134(m, l0, 16974187, e)
	a = m.M
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	Fn2323(m, e)
	a = m.M
b:
	if O < 0 {
		goto a
	}
	f = Fn1784(m, 4)
	a = m.M
	P = Fn5134(m, l0, 16969547, f)
	a = m.M
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	Fn2323(m, f)
	a = m.M
c:
	if P < 0 {
		goto a
	}
	b = Fn2589(m, 20)
	a = m.M
	if b != 0 {
		goto g
	}
	Q = Fn4493(m)
	a = m.M
	c = 0
h:
	R = Fn5134(m, l0, 16950052, c)
	a = m.M
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	Fn2323(m, c)
	a = m.M
d:
	if R < 0 {
		goto a
	}
	S = 0
	j = *(*int32)(unsafe.Add(a, _consts[12]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	if k == S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203]))) = U + -1
	Fn2386(m, k)
	a = m.M
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 268435455
	G = 8
	*(*int32)(unsafe.Add(a, uint32(l+G))) = G
	d = l
k:
	W = Fn5134(m, l0, 16955702, d)
	a = m.M
	if d == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	Fn2323(m, d)
	a = m.M
e:
	if W < 0 {
		goto a
	}
	J = 0
	h = Fn3310(m, 19016896)
	a = m.M
	X = Fn5134(m, l0, 16793350, h)
	a = m.M
	if h == J {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto f
	}
	Fn2323(m, h)
	a = m.M
f:
	if -1 < X {
		N = J
		goto l
	}
a:
	N = -1
l:
	return N
g:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 19610276
	B = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = B + 1
m:
	Fn2386(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	r = 2147483647
	s = b + 12
n:
	*(*int32)(unsafe.Add(a, uint32(s))) = r & 1073741823
	C = int32(uint32(r) >> 30)
	if C != 0 {
		r = C
		s = s + 4
		goto n
	}
	c = b
	goto h
i:
	g = Fn2589(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4493(m)
		a = m.M
		d = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 19610276
	F = *(*int32)(unsafe.Add(a, _consts[204]))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[204])) = F + 1
o:
	Fn2386(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto j
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	q = Fn4625(m, l2, l3, c, l4, 19916396, 2, 3, c, c, i+4)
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
	b = Fn509(m, L)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4503(m, 16937622, 714)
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
	Fn2323(m, b)
	a = m.M
g:
	if g != -1 {
		o = g
		goto d
	}
j:
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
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
	F = 16893528
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn4454(m, aa, F, h)
	a = m.M
	G = Z
p:
	m.G0 = h + 16
	ac = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = Fn8298(m, ac, l0, K, J, o, 0)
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
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, P, 16928100)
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
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 16800745)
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
	F = 16899772
	goto o
}
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	q = Fn4625(m, l2, l3, c, l4, 19916476, 2, 3, c, c, i+4)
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
	if r != 2 {
		goto j
	}
	o = 0
d:
	W = m.G0
	h = W - 16
	m.G0 = h
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if X&2 != 0 {
		goto k
	}
	F = 16893528
l:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = Fn4454(m, aa, F, h)
	a = m.M
	G = Z
m:
	m.G0 = h + 16
	ac = *(*int32)(unsafe.Add(a, uint32(G+12)))
	ad = Fn8298(m, ac, l0, K, J, o, 1)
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
j:
	L = *(*int32)(unsafe.Add(a, uint32(d+8)))
	b = Fn509(m, L)
	a = m.M
	if b == 0 {
		goto n
	}
	if b != 0 {
		goto o
	}
	Fn4503(m, 16937622, 714)
	a = m.M
e:
	z = -1
p:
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
	Fn2323(m, b)
	a = m.M
g:
	if g != -1 {
		o = g
		goto d
	}
n:
	n = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if C == n {
		D = n
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = V
q:
	if D != 0 {
		p = n
		goto c
	}
	o = -1
	goto d
o:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+87))))
	if O&1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4467(m, P, 16928100)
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
r:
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
		goto r
	}
	if f < 0 {
		goto s
	}
	g = f * (1 - u)
	goto f
a:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, T, 16800745)
	a = m.M
	goto e
s:
	if uint32(u) < 2 {
		goto a
	}
	y = -2147483648
	if f == y {
		z = y
		goto p
	}
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if E != 0 {
		G = E
		goto m
	}
	F = 16899772
	goto l
}
func Fn8321(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, y, j, k, z, A, B, l, C, D, n, c int32
	var o, p, q, d, r, s, t, e, u, v, E, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		j = y & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | j
		A = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = A
		B = *(*int32)(unsafe.Add(a, _consts[12]))
		l = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	}
	n = l0 + 12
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
	q = l0 + 16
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
	t = l0 + 20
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
	E = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		if x != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, aQ, aR, aS, Y, L, aT, aU, aV, s, aW, Z, aX, aY, t int32
	var N, aZ, c, aa, ab, ac, a0, ad, ae, af, u, v, ag, n, g, a1 int32
	var a2, a3, ah, a4, a5, w, a6, k, x, a7, a8, a9, ai, O, ba, bb int32
	var bc, y, bd, aj, be, bf, P, Q, R, bg, d, ak, al, am, bh, an int32
	var ao, ap, z, A, aq, o, h, bi, bj, bk, ar, bl, bm, B, bn, l int32
	var bo, bp, C, D, bq, br, as, at, S, p, au, av, aw, ax, ay, T int32
	var az, bs, aA, bt, f, aB, E, F, bu, bv, bw, aC, U, bx, by, bz int32
	var G, bA, aD, bB, bC, V, W, X, bD, e, aE, aF, aG, bE, aH, aI int32
	var aJ, H, I, aK, q, i, bF, bG, bH, aL, bI, bJ, J, bK, j, aM int32
	var aN, aO, aP, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch b {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if b != 0 {
		goto w
	}
	f = 19731580
h:
	if f != 0 {
		goto x
	}
	return 0
a:
	return r
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if x != 0 {
		goto y
	}
	Q = 0
z:
	if Q < 0 {
		r = 0
		goto a
	}
	R = 19619644
	bg = m.G0
	d = bg - 64
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak == R {
		goto A
	}
	al = l0 + Q<<3
	am = al + 40
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < bh {
		goto B
	}
A:
	an = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < an {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = an + 1
	l = R
b:
	m.G0 = d + 64
	return l
u:
	K = 19674560
	aQ = Fn575(m, K)
	a = m.M
	if aQ == 0 {
		goto C
	}
	aR = Fn507(m, K, 0)
	a = m.M
	s = aR
D:
	if s < 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if s < aW {
		t = s
		goto l
	}
e:
	Z = -1
	aX = Fn4469(m)
	a = m.M
	if aX != 0 {
		t = Z
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn4467(m, aY, 16849013)
	a = m.M
	t = Z
l:
	if t < 0 {
		r = 0
		goto a
	}
	N = 19619644
	aZ = m.G0
	c = aZ - 64
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa == N {
		goto E
	}
	ab = l0 + t<<3
	ac = ab + 40
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < a0 {
		goto F
	}
E:
	ad = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < ad {
		k = N
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = ad + 1
	k = N
c:
	m.G0 = c + 64
	return k
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if Y == 0 {
		goto e
	}
	L = Fn1956(m, Y, K)
	a = m.M
	if L == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&1 == 0 {
		goto e
	}
	aV = Fn1792(m, L)
	a = m.M
	s = aV
	goto D
F:
	ae = Fn8271(m, aa, c+60, c+56, c+52, c+8)
	a = m.M
	if ae == 0 {
		k = 0
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if af < u {
		goto G
	}
	v = u
H:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ag < u {
		goto I
	}
	n = u
J:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a1 == 0 {
		goto K
	}
	if n != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 19575216 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if v != a3 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		w = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	w = g
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 == 0 {
		k = w
		goto c
	}
	Fn519(m, c+8)
	a = m.M
	k = w
	goto c
G:
	v = af
	goto H
I:
	n = ag
	goto J
i:
	a5 = Fn770(m, ae+n, v-n)
	a = m.M
	w = a5
	goto m
K:
	a4 = Fn3456(m, g, n, v)
	a = m.M
	k = a4
	goto c
y:
	a7 = Fn575(m, x)
	a = m.M
	if a7 == 0 {
		goto L
	}
	a8 = Fn507(m, x, 0)
	a = m.M
	y = a8
M:
	if y < 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if y < bd {
		P = y
		goto n
	}
f:
	aj = -1
	be = Fn4469(m)
	a = m.M
	if be != 0 {
		P = aj
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn4467(m, bf, 16849013)
	a = m.M
	P = aj
n:
	Q = P
	goto z
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	if ai == 0 {
		goto f
	}
	O = Fn1956(m, ai, x)
	a = m.M
	if O == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&1 == 0 {
		goto f
	}
	bc = Fn1792(m, O)
	a = m.M
	y = bc
	goto M
B:
	ao = Fn8271(m, ak, d+60, d+56, d+52, d+8)
	a = m.M
	if ao == 0 {
		l = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(al+44)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ap < z {
		goto N
	}
	A = z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(am)))
	if aq < z {
		goto P
	}
	o = z
Q:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bi == 0 {
		goto R
	}
	if o != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 19575216 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if A != bk {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		B = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	B = h
o:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == 0 {
		l = B
		goto b
	}
	Fn519(m, d+8)
	a = m.M
	l = B
	goto b
N:
	A = ap
	goto O
P:
	o = aq
	goto Q
j:
	bm = Fn770(m, ao+o, A-o)
	a = m.M
	B = bm
	goto o
R:
	bl = Fn3456(m, h, o, A)
	a = m.M
	l = bl
	goto b
x:
	if b < 1 {
		goto p
	}
	aB = b
	E = 16
S:
	F = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	if F != 0 {
		goto T
	}
	W = 0
U:
	if W < 0 {
		goto V
	}
	X = 19619644
	bD = m.G0
	e = bD - 64
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE == X {
		goto W
	}
	aF = l0 + W<<3
	aG = aF + 40
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if -1 < bE {
		goto X
	}
W:
	aH = *(*int32)(unsafe.Add(a, _consts[7]))
	if 1073741823 < aH {
		j = X
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = aH + 1
	j = X
d:
	m.G0 = e + 64
	if j != 0 {
		goto Y
	}
V:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		r = aM
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		r = aM
		goto a
	}
	Fn2323(m, f)
	a = m.M
	return 0
w:
	if !(-1 < b) {
		Fn4503(m, 16937735, 40)
		a = m.M
		f = 0
		goto h
	}
	if 20 < uint32(b) {
		goto Z
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[12]))
	C = bp + b<<3
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202])))
	if D == bo {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[202]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = br + -1
	Fn2386(m, D)
	a = m.M
	S = D
aa:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	p = S
ab:
	au = b << 2
	if au == 0 {
		goto ac
	}
	base.MemoryFill(m, p+16, int32(0), au)
ac:
	av = *(*int32)(unsafe.Add(a, _consts[12]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	T = p + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	az = p + -4
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bs&3
	aA = av + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	f = p
	goto h
r:
	f = 0
	goto h
ad:
	at = Fn4493(m)
	a = m.M
	if at != 0 {
		p = at
		goto ab
	}
	goto r
q:
	as = Fn4590(m, 19637168, b)
	a = m.M
	if as != 0 {
		S = as
		goto aa
	}
	goto r
Z:
	if 536870907 < uint32(b) {
		goto ad
	}
	goto q
p:
	r = f
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(f+E))) = j
	aP = aB + -1
	if aP != 0 {
		aB = aP
		E = E + 4
		goto S
	}
	goto p
T:
	bu = Fn575(m, F)
	a = m.M
	if bu == 0 {
		goto ae
	}
	bv = Fn507(m, F, 0)
	a = m.M
	G = bv
af:
	if G < 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if G < bA {
		V = G
		goto s
	}
g:
	aD = -1
	bB = Fn4469(m)
	a = m.M
	if bB != 0 {
		V = aD
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, _consts[216]))
	Fn4467(m, bC, 16849013)
	a = m.M
	V = aD
s:
	W = V
	goto U
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	if aC == 0 {
		goto g
	}
	U = Fn1956(m, aC, F)
	a = m.M
	if U == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&1 == 0 {
		goto g
	}
	bz = Fn1792(m, U)
	a = m.M
	G = bz
	goto af
X:
	aI = Fn8271(m, aE, e+60, e+56, e+52, e+8)
	a = m.M
	if aI == 0 {
		j = 0
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF+44)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if aJ < H {
		goto ag
	}
	I = H
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aK < H {
		goto ai
	}
	q = H
aj:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bF == 0 {
		goto ak
	}
	if q != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bG != 19575216 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I != bH {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		J = i
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
	J = i
t:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bK == 0 {
		j = J
		goto d
	}
	Fn519(m, e+8)
	a = m.M
	j = J
	goto d
ag:
	I = aJ
	goto ah
ai:
	q = aK
	goto aj
k:
	bJ = Fn770(m, aI+q, I-q)
	a = m.M
	J = bJ
	goto t
ak:
	bI = Fn3456(m, i, q, I)
	a = m.M
	j = bI
	goto d
}
func Fn8355(m *base.Module, l0 int32) {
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
	e = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if e != 0 {
		goto f
	}
	i = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(i)
	if e == 0 {
		goto h
	}
	t = Fn5057(m, 19666088, -1, 0)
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
	d = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	v = base.B2i32(d == 1)
	if d == 1 {
		goto j
	}
	o = d
k:
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(o)
	if d == 1 {
		goto a
	}
	p = 19666088
	q = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	if q&1 == 0 {
		goto b
	}
	c = q
l:
	if c&2 == 0 {
		goto m
	}
	Fn5157(m, p, 1905, p)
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
	A = Fn9569(m, z)
	a = m.M
	if A == 0 {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, _consts[23]))
	C = Fn9501(m, 17035191, 39, 1, B)
	a = m.M
c:
	Fn2578(m, l0)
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
	Fn5245(m, 16871547, 16930547)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	goto b
m:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[194])))
	w = base.B2i32(b == c&255)
	if b == c&255 {
		goto o
	}
	r = b
p:
	*(*uint8)(unsafe.Add(a, _consts[194])) = uint8(r)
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
func Fn8389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, C, i, b, p, j, k, q, r, l, s, t, D, n, u int32
	var f, v, E, F, G, H, I, g, w, x, o, J, y, K, z, A int32
	var c int32
	var h, e, L, N, O int64
	B = m.G0
	d = B - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = C + l2
c:
	b = 0
	p = Fn4625(m, l1, l2, b, l3, 19918800, b, 2, b, b, d)
	a = m.M
	if p == b {
		c = b
		goto a
	}
	j = p
	k = i
h:
	if k != 0 {
		goto i
	}
	s = 1
j:
	n = 0
	u = s
k:
	f = d + 8
	v = -1
	h = Fn5432(m, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	E = Fn5435(m, f, n, 3)
	a = m.M
	if E < 0 {
		g = v
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, F, 16868781)
	a = m.M
d:
	g = -1
b:
	w = g
o:
	if 0 <= w {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = D
	u = t
	goto k
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		t = 1
		goto e
	}
	r = 0
	l = Fn2345(m, q)
	a = m.M
	if l < r {
		c = r
		goto a
	}
	if k != 1 {
		t = l
		goto e
	}
	s = l
	goto j
p:
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = Fn5057(m, l0+8, O, 11)
	a = m.M
	switch x {
	case 0:
		goto q
	default:
	case 2:
		c = 0
		goto a
	}
r:
	if x == 1 {
		goto s
	}
	A = 19571624
t:
	c = A
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	H = 0
	L = Fn5439(m, e, 3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, _consts[218]))
	if L <= N {
		g = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, I, 16905643)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, G, 16847716)
	a = m.M
	goto d
q:
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if y == o {
		z = o
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = K
u:
	if z != 0 {
		c = o
		goto a
	}
	goto r
s:
	A = 19571608
	goto t
}
func Fn8391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var B, d, C, i, b, p, j, k, q, r, l, s, t, D, n, u int32
	var f, v, E, F, G, H, I, g, w, x, o, J, y, K, z, A int32
	var c int32
	var h, e, L, N, O int64
	B = m.G0
	d = B - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = C + l2
c:
	b = 0
	p = Fn4625(m, l1, l2, b, l3, 19918876, b, 2, b, b, d)
	a = m.M
	if p == b {
		c = b
		goto a
	}
	j = p
	k = i
h:
	if k != 0 {
		goto i
	}
	s = 1
j:
	n = 0
	u = s
k:
	f = d + 8
	v = -1
	h = Fn5432(m, v)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	E = Fn5435(m, f, n, 3)
	a = m.M
	if E < 0 {
		g = v
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if u != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, F, 16868781)
	a = m.M
d:
	g = -1
b:
	w = g
o:
	if 0 <= w {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	D = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = D
	u = t
	goto k
i:
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if q == 0 {
		t = 1
		goto e
	}
	r = 0
	l = Fn2345(m, q)
	a = m.M
	if l < r {
		c = r
		goto a
	}
	if k != 1 {
		t = l
		goto e
	}
	s = l
	goto j
p:
	O = *(*int64)(unsafe.Add(a, uint32(d)+8))
	x = Fn5057(m, l0+8, O, 11)
	a = m.M
	switch x {
	case 0:
		goto q
	default:
	case 2:
		c = 0
		goto a
	}
r:
	if x == 1 {
		goto s
	}
	A = 19571624
t:
	c = A
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	H = 0
	L = Fn5439(m, e, 3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, _consts[218]))
	if L <= N {
		g = H
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, I, 16905643)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	w = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, G, 16847716)
	a = m.M
	goto d
q:
	o = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if y == o {
		z = o
		goto u
	}
	K = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = K
u:
	if z != 0 {
		c = o
		goto a
	}
	goto r
s:
	A = 19571608
	goto t
}
func Fn8401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, d, H, i, b, q, j, k, r, s, l, t, u, I, n, v int32
	var f, w, J, K, L, N, O, g, x, y, P, z, A, B, o, p int32
	var Q, C, R, D, E, c int32
	var h, e, S, T, U, F, V int64
	G = m.G0
	d = G - 16
	m.G0 = d
	if l3 == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	i = H + l2
c:
	b = 0
	q = Fn4625(m, l1, l2, b, l3, 19919184, b, 2, b, b, d)
	a = m.M
	if q == b {
		c = b
		goto a
	}
	j = q
	k = i
h:
	if k != 0 {
		goto i
	}
	t = 1
j:
	n = 0
	v = t
k:
	f = d + 8
	w = -1
	h = Fn5432(m, w)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if n == 0 {
		goto l
	}
	J = Fn5435(m, f, n, 3)
	a = m.M
	if J < 0 {
		g = w
		goto b
	}
l:
	e = *(*int64)(unsafe.Add(a, uint32(f)))
	if v != 0 {
		goto m
	}
	if e == h {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, K, 16868781)
	a = m.M
d:
	g = -1
b:
	x = g
o:
	if 0 <= x {
		goto p
	}
	c = 0
a:
	m.G0 = d + 16
	return c
g:
	if l1 == 0 {
		i = l2
		goto c
	}
	if 3 <= uint32(l2) {
		i = l2
		goto c
	}
	j = l1
	k = l2
	goto h
e:
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	n = I
	v = u
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r == 0 {
		u = 1
		goto e
	}
	s = 0
	l = Fn2345(m, r)
	a = m.M
	if l < s {
		c = s
		goto a
	}
	if k != 1 {
		u = l
		goto e
	}
	t = l
	goto j
p:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	F = Fn5697(m)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if F != V {
		goto q
	}
	y = l0 + 24
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	z = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = P + z
	o = z
r:
	switch o {
	case 0:
		goto s
	default:
	case 2:
		c = 0
		goto a
	}
t:
	if o == 1 {
		goto u
	}
	E = 19571624
v:
	c = E
	goto a
f:
	if e == h {
		g = 0
		goto b
	}
	N = 0
	S = Fn5439(m, e, 3)
	a = m.M
	T = *(*int64)(unsafe.Add(a, _consts[218]))
	if S <= T {
		g = N
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, O, 16905643)
	a = m.M
	goto d
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	x = 0
	goto o
m:
	if -1 < e {
		goto f
	}
	if e == h {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, L, 16847716)
	a = m.M
	goto d
s:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if C == p {
		D = p
		goto w
	}
	R = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = R
w:
	if D != 0 {
		c = p
		goto a
	}
	goto t
q:
	A = Fn5057(m, l0+8, U, 11)
	a = m.M
	if A != 1 {
		B = A
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = F
	B = 1
x:
	o = B
	goto r
u:
	E = 19571608
	goto v
}
func Fn8430(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
	ae = Fn5582(m, ad, 16850225, 16963679, c)
	a = m.M
	m.G0 = n + x
	if ae < 0 {
		d = aa
		goto a
	}
	af = Fn5436(m, c+16, l1, 3, 1000000000)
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
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4467(m, ah, 16884762)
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
	aj = Fn9177(m, 19551284, f)
	a = m.M
	if aj == h {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, _consts[32]))
	al = Fn4497(m, ak)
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
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn5281(m, q)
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
	ap = *(*int32)(unsafe.Add(a, _consts[219]))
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
	Fn9587(m, b, P, k, 1000000000, k, b+20)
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
	ar = Fn9224(m, b+64, b+24, 1, b+60)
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
	Fn5245(m, 16932635, 17018182)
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
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4467(m, am, 16800950)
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
	d = 19619644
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
	*(*int32)(unsafe.Add(a, _consts[188])) = i
	at = *(*int32)(unsafe.Add(a, _consts[32]))
	au = Fn4495(m, at, D, D)
	a = m.M
	d = h
	goto a
u:
	Fn5299(m, q)
	a = m.M
	goto z
A:
	av = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	r = g + 12
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if E&16 == av {
		goto B
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = aw & -17
	Fn4587(m, g)
	a = m.M
B:
	if E&8 == 0 {
		goto f
	}
	ax = Fn4669(m, g)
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
	az = Fn5362(m)
	a = m.M
	if az == 0 {
		goto h
	}
	aA = Fn5336(m)
	a = m.M
	if ay != aA {
		goto h
	}
	aB = Fn7546(m, g)
	a = m.M
	if !(0 <= aB) {
		s = -1
		goto g
	}
h:
	s = 0
	goto g
}
func Fn8479(m *base.Module, l0 int32) {
	a := m.M
	var h, f, i, g, y, j, k, z, A, B, l, C, D, b, n, c int32
	var o, p, q, d, r, s, t, e, u, v, E, w, x int32
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		j = y & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | j
		A = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = A
		B = *(*int32)(unsafe.Add(a, _consts[12]))
		l = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l0 + 8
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
	q = l0 + 12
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
	t = l0 + 16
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
	E = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		if x != 0 {
		} else {
			Fn2323(m, b)
			a = m.M
		}
	}
	return
}
func Fn8538(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, d, W, t, u, e, X, v, w, f, Y, x, y, g, Z int32
	var z, A, h, aa, B, C, i, ab, D, E, j, ac, F, G, k, ad int32
	var H, I, J, ae, af, ag, K, L, q, ah, o, N, ai, aj, O, ak int32
	var al, P, am, an, ao, ap, l, p, aq, ar, n, as, Q, R, S, r int32
	var at, T, au, U, V, b int32
	_, _ = af, ao
	s = 0
	c = -1
	d = Fn1784(m, s)
	a = m.M
	W = Fn5134(m, l0, 16970470, d)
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
	Fn2323(m, d)
	a = m.M
c:
	if W < 0 {
		b = c
		goto a
	}
	e = Fn1784(m, 2)
	a = m.M
	X = Fn5134(m, l0, 16970787, e)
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
	Fn2323(m, e)
	a = m.M
d:
	if X < 0 {
		b = c
		goto a
	}
	f = Fn1784(m, 3)
	a = m.M
	Y = Fn5134(m, l0, 16970104, f)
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
	Fn2323(m, f)
	a = m.M
e:
	if Y < 0 {
		b = c
		goto a
	}
	g = Fn1784(m, 4)
	a = m.M
	Z = Fn5134(m, l0, 16944602, g)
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
	Fn2323(m, g)
	a = m.M
f:
	if Z < 0 {
		b = c
		goto a
	}
	h = Fn1784(m, 5)
	a = m.M
	aa = Fn5134(m, l0, 16956526, h)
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
	Fn2323(m, h)
	a = m.M
g:
	if aa < 0 {
		b = c
		goto a
	}
	i = Fn1784(m, 1)
	a = m.M
	ab = Fn5134(m, l0, 16974143, i)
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
	Fn2323(m, i)
	a = m.M
h:
	if ab < 0 {
		b = c
		goto a
	}
	j = Fn1784(m, 6)
	a = m.M
	ac = Fn5134(m, l0, 16965623, j)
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
	Fn2323(m, j)
	a = m.M
i:
	if ac < 0 {
		b = c
		goto a
	}
	k = Fn1784(m, 127)
	a = m.M
	ad = Fn5134(m, l0, 16945408, k)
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
	Fn2323(m, k)
	a = m.M
j:
	if ad < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if J == 19619052 {
		goto l
	}
	ae = Fn2866(m, J, 19619052)
	a = m.M
	if ae != 0 {
		goto l
	}
	af = Fn4492(m)
	a = m.M
	K = 0
n:
	L = 0
	q = Fn4508(m, 16839804, L, L)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = q
	ah = m.G0
	o = ah - 16
	m.G0 = o
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N == 19619052 {
		goto m
	}
	ai = Fn2866(m, N, 19619052)
	a = m.M
	if ai != 0 {
		goto m
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4467(m, aj, 16899825)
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
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[221])))
	n = Fn1784(m, ar)
	a = m.M
	as = Fn5134(m, l0, aq, n)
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
	Fn2323(m, n)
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
	at = *(*int32)(unsafe.Add(a, _consts[1]))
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
	ak = Fn4469(m)
	a = m.M
	if ak != 0 {
		l = O
		goto b
	}
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, al, 16965334)
	a = m.M
	l = O
	goto b
s:
	P = Fn2277(m, l0)
	a = m.M
	if P == 0 {
		am = *(*int32)(unsafe.Add(a, _consts[4]))
		an = Fn2281(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = an
		ao = Fn4454(m, am, 16940840, o)
		a = m.M
		l = -1
		goto b
	}
	ap = Fn2031(m, P, 16839811, q)
	a = m.M
	l = ap
	goto b
q:
	V = -1
	goto r
}
func Fn8673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, e, r, G, H, I, J, K, L, s, N, i, O, f int32
	var t, u, v, j, g, w, k, l, n, h, x, c, d, y, z, A int32
	var B, o, C, p, D, q int32
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	r = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&r != 0 {
		goto e
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4467(m, J, 16900702)
	a = m.M
	s = I
f:
	m.G0 = e + 16
	if s != 0 {
		goto g
	}
	q = 0
b:
	m.G0 = b + 32
	return q
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn3334(m, N, b+20)
	a = m.M
	if i != 0 {
		goto h
	}
	q = 0
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4600(m, l1, l1+16, K, 16946353, e+12, 0)
	a = m.M
	s = L
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn3334(m, O, b+16)
	a = m.M
	if f != 0 {
		goto i
	}
	D = 0
j:
	Fn2582(m, i)
	a = m.M
	q = D
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t < u {
		goto k
	}
	v = i + (t-u)<<2
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		c = j
		d = g
		goto a
	}
	if g != j {
		c = j
		d = g
		goto a
	}
	w = 4
	k = v + w
	l = f + w
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		c = n
		d = h
		goto a
	}
	x = 4
	if h == n {
		k = k + x
		l = l + x
		goto l
	}
	c = n
	d = h
a:
	if base.B2i32(c < d)-base.B2i32(d < c) == 0 {
		goto m
	}
k:
	y = 19571624
	z = *(*int32)(unsafe.Add(a, _consts[222]))
	if z < 1073741824 {
		o = y
		C = z
		goto c
	}
	p = y
d:
	Fn2582(m, f)
	a = m.M
	D = p
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	p = o
	goto d
m:
	A = 19571608
	B = *(*int32)(unsafe.Add(a, _consts[217]))
	if 1073741823 < B {
		p = A
		goto d
	}
	o = A
	C = B
	goto c
}
func Fn8708(m *base.Module, l0 int32) int32 {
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
	t = Fn8702(m, h, h, h)
	a = m.M
	n = t
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[92]))) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+uint32(_consts[91]))) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+2872)) = 19540680
	*(*int32)(unsafe.Add(a, uint32(b)+2860)) = 19540660
	*(*int32)(unsafe.Add(a, uint32(b)+2848)) = 19540640
	*(*int32)(unsafe.Add(a, uint32(b)+2864)) = b + 2684
	*(*int32)(unsafe.Add(a, uint32(b)+2852)) = b + 2440
	*(*int32)(unsafe.Add(a, uint32(b)+2840)) = b + 148
	Fn8728(m, b)
	a = m.M
	c = 0
a:
	return c
d:
	l = 57
	goto e
f:
	i = 0
	u = Fn8699(m, i, i, i)
	a = m.M
	n = u
	goto g
}
func Fn8743(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	ir = *(*int64)(unsafe.Add(a, _consts[223]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ir
	is = *(*int64)(unsafe.Add(a, _consts[224]))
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
func Fn8746(m *base.Module, l0 int32, l1 int32) {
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
func Fn8763(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, f, g, c, h, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(b, uint32(l0+4)))
	a = 8
	f = *(*int32)(unsafe.Add(b, uint32(l0+a)))
	g = *(*int32)(unsafe.Add(b, uint32(l0+12)))
	c = 16
	h = *(*int32)(unsafe.Add(b, uint32(l0+c)))
	i = *(*int32)(unsafe.Add(b, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(b, uint32(l0+24)))
	k = *(*int32)(unsafe.Add(b, uint32(l0+28)))
	l = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = -16711936
	*(*int32)(unsafe.Add(b, uint32(l1))) = int32(uint32((l^base.I32_rotr(l, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(l, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+28)) = int32(uint32((k^base.I32_rotr(k, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(k, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+24)) = int32(uint32((j^base.I32_rotr(j, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(j, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+20)) = int32(uint32((i^base.I32_rotr(i, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(i, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+16)) = int32(uint32((h^base.I32_rotr(h, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(h, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+12)) = int32(uint32((g^base.I32_rotr(g, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(g, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+8)) = int32(uint32((f^base.I32_rotr(f, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(f, a)
	*(*int32)(unsafe.Add(b, uint32(l1)+4)) = int32(uint32((e^base.I32_rotr(e, c))&d)>>(uint(a)%32)) ^ base.I32_rotr(e, a)
	return
}
func Fn8865(m *base.Module, l0 int32, l1 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17019268
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 681
	*(*int32)(unsafe.Add(a, uint32(b))) = 16938287
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	s = m.G0
	d = 16
	c = s - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	t = Fn9572(m, r, 17033876, b)
	a = m.M
	m.G0 = c + d
	Fn9313(m)
	a = m.M
	Fn9476(m)
	a = m.M
	Fn9169(m, 255)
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
func Fn8885(m *base.Module, l0 int32, l1 int32) {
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
					D = *(*int32)(unsafe.Add(a, _consts[23]))
					E = Fn9489(m, D, 17037889, b)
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
				L = *(*int32)(unsafe.Add(a, _consts[23]))
				N = Fn9489(m, L, 17037889, c)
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
func Fn8923(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = 16967737
	Fn9261(m)
	a = m.M
	u = Fn9533(m, i, 61)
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
	*(*int32)(unsafe.Add(a, _consts[188])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	y = b + 28
	H = m.G0
	c = H - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn9520(m, c, 0)
	a = m.M
	S = Fn9522(m, c, 10, 1, 4294967295)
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
	L = *(*int32)(unsafe.Add(a, _consts[188]))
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
	*(*int32)(unsafe.Add(a, _consts[188])) = O
	d = g
	goto a
f:
	j = 0
	l = u - i
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[225]))))
	if D != 0 {
		h = j
		goto b
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[226]))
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
	F = Fn9542(m, i, o, l)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17018730
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	Q = m.G0
	s = Q - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	R = Fn9572(m, P, 17037585, b)
	a = m.M
	m.G0 = s + r
	d = g
	goto a
}
func Fn8924(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = 16967737
	Fn9261(m)
	a = m.M
	u = Fn9533(m, j, 61)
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
	*(*int32)(unsafe.Add(a, _consts[188])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	y = b + 28
	I = m.G0
	c = I - 128
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = -1
	Fn9520(m, c, 0)
	a = m.M
	T = Fn9522(m, c, 10, 1, 4294967295)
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
	N = *(*int32)(unsafe.Add(a, _consts[188]))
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
	*(*int32)(unsafe.Add(a, _consts[188])) = P
	d = g
a:
	m.G0 = b + 32
	return d
e:
	k = 0
	l = u - j
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[225]))))
	if E != 0 {
		h = k
		goto b
	}
	F = 0
	n = *(*int32)(unsafe.Add(a, _consts[226]))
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
	G = Fn9542(m, j, o, l)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = 17018675
	Q = *(*int32)(unsafe.Add(a, _consts[23]))
	R = m.G0
	s = R - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	S = Fn9572(m, Q, 17037585, b)
	a = m.M
	m.G0 = s + r
	d = g
	goto a
}
func Fn8955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
						*(*int32)(unsafe.Add(a, uint32(c+32))) = 17038680
						*(*float64)(unsafe.Add(a, uint32(c+24))) = base.F64_promote_f32(C)
						*(*int64)(unsafe.Add(a, uint32(c+16))) = i
						*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
						*(*int32)(unsafe.Add(a, uint32(c))) = d
						G = *(*int32)(unsafe.Add(a, _consts[23]))
						H = Fn9489(m, G, 16832426, c)
						a = m.M
					}
					m.G0 = c + 48
					Fn8973(m, b, n, l2, l3, s, l4, l5)
					a = m.M
					e = g
				}
			}
		}
	}
	return e
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, o, p, q, h, i, j, b, f, r, d, s, k, l, n int32
	var c int32
	g = -1
	if l2-l1 < 1 {
		c = g
		goto a
	}
	e = l0 + 72
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	switch p + -20 {
	case 0:
		goto d
	default:
	case 2, 4:
		goto e
	case 7:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
g:
	c = 0
a:
	return c
e:
	h = 1
	i = l1 + h
	j = l2 - i
	if j < h {
		c = g
		goto a
	}
	b = i
	f = j
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	if 30 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&20971520 != 0 {
		goto i
	}
	if int32(1)<<(uint(d)%32)&2098688 != 0 {
		goto c
	}
	if d != 30 {
		goto b
	}
	if f == 1 {
		c = -1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	if 30 < uint32(k) {
		goto c
	}
	if int32(1)<<(uint(k)%32)&1075840512 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 16
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 33
f:
	q = Fn9077(m, l0, l1+1, l2, l3)
	a = m.M
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto g
i:
	l = -1
	n = f + l
	if 0 < n {
		b = b + 1
		f = n
		goto h
	}
	c = l
	goto a
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn9079(m, l0, l1+1, l2, l3)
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
func Fn9084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var g, a, l, n, o, h, i, j, e, p, q, k, d, f, c int32
	if !(uint32(l1) < uint32(l2)) {
		return -4
	}
	if !(1 <= l2-l1) {
		return -1
	}
	g = l0 + 72
	a = l1
c:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	n = int32(*(*uint8)(unsafe.Add(b, uint32(g+l))))
	switch n + -3 {
	case 0:
		goto d
	default:
	case 2:
		d = 2
		goto b
	case 3:
		goto e
	case 4:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 27:
		goto i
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
g:
	if a != l1 {
		c = a
		goto a
	}
	j = 1
	e = l1 + j
	if j <= l2-e {
		goto j
	}
	return -3
h:
	if a != l1 {
		c = a
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l3))) = l1 + 1
	return 7
i:
	if a != l1 {
		c = a
		goto a
	}
	h = Fn9074(m, l0, l1+1, l2, l3)
	b = m.M
	if h == 22 {
		goto k
	}
	i = h
l:
	return i
d:
	if a != l1 {
		c = a
		goto a
	}
	o = Fn9079(m, l0, l1+1, l2, l3)
	b = m.M
	return o
f:
	d = 4
	goto b
e:
	d = 3
	goto b
k:
	i = 0
	goto l
j:
	p = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	q = int32(*(*uint8)(unsafe.Add(b, uint32(g+p))))
	if q == 10 {
		goto m
	}
	k = e
n:
	*(*int32)(unsafe.Add(b, uint32(l3))) = k
	return 7
m:
	k = l1 + 2
	goto n
}
func Fn9096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, o, p, e, q, r, f, s, t, g, u, v, h, w, x, i int32
	var y, j, z, k, l, b, c, n int32
	_ = z
	if l1-l0 < 12 {
		n = -1
	} else {
		d = 0
		o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
		if o != 0 {
			b = l0
			c = d
		} else {
			p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if p != 67 {
				b = l0
				c = d
			} else {
				e = l0 + 2
				q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
				if q == 0 {
					r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
					if r == 68 {
						f = l0 + 4
						s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
						if s == 0 {
							t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
							if t == 65 {
								g = l0 + 6
								u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+7))))
								if u == 0 {
									v = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
									if v == 84 {
										h = l0 + 8
										w = int32(*(*uint8)(unsafe.Add(a, uint32(l0+9))))
										if w == 0 {
											x = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
											if x == 65 {
												i = l0 + 10
												y = int32(*(*uint8)(unsafe.Add(a, uint32(l0+11))))
												if y == 0 {
													j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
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
func Fn9161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, _consts[188])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
f:
	*(*int32)(unsafe.Add(a, _consts[188])) = 58
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn9200(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto g
	}
	b = 0
	goto a
d:
	e = Fn9199(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[188])) = e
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
	*(*int32)(unsafe.Add(a, _consts[188])) = f
	goto b
}
