//go:build !arm64 && !amd64

package p164

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p163"
	"unsafe"
)

func Fn223(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 912112+a, int32(0), int32(112448))
	return
}
func Fn309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, l, d, e, n, o, p, q, r, s, t, u, v, f int32
	var w, g, h, x int32
	var y, z, i, j int64
	var A float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G36
	if c != k {
		s = m.G35
		if c != s {
			u = m.G39
			v = m.G40
			if l3 != 0 {
				f = v
			} else {
				f = u
			}
			w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return w
		}
		A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		t = m.Env.PyFloat_FromDouble(m, base.F64_sub(A, base.F64_convert_i32_u(l2)))
		a = m.M
		return t
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				h = 0 - g
			} else {
				h = g
			}
			x = m.Env.PyLong_FromLong(m, h-l2)
			a = m.M
			return x
		}
		if e != 2 {
			o = m.G36
			p = *(*int32)(unsafe.Add(a, uint32(o)+48))
			q = *(*int32)(unsafe.Add(a, uint32(p)+4))
			r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return r
		}
		y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		z = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		i = y<<30 | z
		if d != 0 {
			j = 0 - i
		} else {
			j = i
		}
		n = m.Env.PyLong_FromLongLong(m, j-base.I64_extend_i32_u(l2))
		a = m.M
		return n
	}
	l = m.Env.PyLong_FromLong(m, 0-l2)
	a = m.M
	return l
}
func Fn412(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G36
	if o != p {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	return l0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
	h = g
f:
	i = base.I32_rem_s(h, l2)
	w = m.Env.PyLong_FromLong(m, i>>31&l2+i)
	a = m.M
	return w
a:
	return f
b:
	v = m.Env.PyNumber_Remainder(m, l0, l1)
	a = m.M
	f = v
	goto a
c:
	d = b & 2
	e = int32(uint32(b) >> 3)
	if e == 1 {
		goto d
	}
	if e != 2 {
		goto g
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = x<<30 | y
	if d != 0 {
		goto h
	}
	k = j
i:
	l = base.I64_extend_i32_u(l2)
	n = base.I64_rem_s(k, l)
	q = m.Env.PyLong_FromLongLong(m, n>>63&l+n)
	a = m.M
	return q
g:
	r = m.G36
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
h:
	k = 0 - j
	goto i
e:
	h = 0 - g
	goto f
}
func Fn571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G36
	if c != l {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return l0
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != 0 {
		goto e
	}
	i = 0 - h
f:
	v = m.Env.PyLong_FromLong(m, i+l2)
	a = m.M
	return v
a:
	return g
b:
	s = m.G35
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_sub(base.F64_convert_i32_s(l2), y))
	a = m.M
	return t
c:
	e = b & 2
	f = int32(uint32(b) >> 3)
	if f == 1 {
		goto d
	}
	if f != 2 {
		goto h
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+16)))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+12)))
	j = w<<30 | x
	if e != 0 {
		goto i
	}
	k = 0 - j
j:
	n = m.Env.PyLong_FromLongLong(m, k+base.I64_extend_i32_s(l2))
	a = m.M
	return n
h:
	o = m.G36
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return r
i:
	k = j
	goto j
g:
	u = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	g = u
	goto a
e:
	i = h
	goto f
}
func Fn757(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn1085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1582(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, c, i, e, j, k, l, n, f, o, p, q, r, s, t int32
	var u, v, g, w, x, y, z, d int32
	_, _ = v, z
	h = m.G0
	b = h - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if i&8 == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e != 1 {
		g = e
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = j
b:
	m.G0 = b + 32
	return d
c:
	d = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	w = m.G1
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+85972, b)
	a = m.M
	goto c
d:
	k = m.G38
	if c == k {
		goto e
	}
	l = m.G38
	n = m.Env.PyType_IsSubtype(m, c, l)
	a = m.M
	if n == 0 {
		goto f
	}
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		g = f
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d = p
	goto b
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	s = m.G1
	t = m.G10
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = m.Env.PyErr_Format(m, u, s+85920, b+16)
	a = m.M
	goto c
}
func Fn1616(m *base.Module) int32 {
	a := m.M
	var j, c, f, k, g, l, h, i, n, o, p, q, r, b, d, e int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, g, c+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6]))) = b + 930184
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7]))) = b + 930128
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8]))) = b + 930112
		e = 0
	} else {
		i = -1
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
			e = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			o = m.G1
			p = m.G15
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+90162, c)
			a = m.M
			e = i
		}
	}
	m.G0 = c + 16
	return e
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn1658(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn1701(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+929412+e<<2+1676)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1727(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929412+g<<2)+1068))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1727(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929412+g<<2)+1212))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn1905(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1945(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931444+g<<2)+652))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn2050(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2276(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn2404(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn2445(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[17])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+933860+e<<2)+uint32(_consts[19])))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[18])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2472(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933860+g<<2)+4072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2472(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933860+g<<2)+uint32(_consts[24])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2472(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933860+g<<2)+uint32(_consts[27])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2472(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933860+g<<2)+uint32(_consts[30])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3138(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3274(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3396(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3470(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+1952))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+1988))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+2312))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3513(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942068+g<<2)+2456))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn3840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3842(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4028(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4287(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4393(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, c, r, d, s, t, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	p = m.G30
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	r = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d {
		goto c
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	return c
a:
	g = m.G1
	Fn4395(m, g+105334, 55, g+1687)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4416(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+948964+g<<2)+1232))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn4469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+948964+g<<2)+1268))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn4474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4459(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+948964+g<<2)+1304))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn4558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4654(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4722(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2842 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[48])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+950436+c<<2+1796))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4742(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2850 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[49])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+950436+c<<2+1940))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4747(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2852 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[50])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[50]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+950436+c<<2+1976))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4767(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2860 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[51])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+950436+c<<2+2120))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5022(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[53])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5203(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5250(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, c, r, d, s, t, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	p = m.G30
	q = m.Env.PyDict_SetItem(m, b, o, p)
	a = m.M
	if q < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	r = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d {
		goto c
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	return c
a:
	g = m.G1
	Fn5252(m, g+105541, 150, g+2253)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn5271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5273(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5315(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3256 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+954404+c<<2+1828))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5320(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3258 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[58])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+954404+c<<2+1864))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5430(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3302 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[59])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+954404+c<<2+2656))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[60])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5593(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5626(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3510 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+957140+c<<2+404))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5638(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3514 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+957140+c<<2+476))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5746(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5820(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3604 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[64])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+957700+c<<2+1436))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn5901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5959(m *base.Module) int32 {
	a := m.M
	var k, b, c, l, d, e, n, f, g, o, h, p, q, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	f = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = h
	if h == 0 {
		goto a
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = m.G1
	i = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[72]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn6003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6005(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6046(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3762 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+959476+c<<2+816))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6056(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3766 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[74]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+959476+c<<2+888))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6076(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3774 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[75])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[75]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+959476+c<<2+1032))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6086(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3778 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[76])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[76]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+959476+c<<2+1104))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6091(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3780 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[77])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+959476+c<<2+1140))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6199(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6231(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3897 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[79])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+960692+c<<2+452))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[80])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6328(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6379(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+3975 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+961236+c<<2+920))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6574(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6617(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962772+g<<2)+1752))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6618(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4111 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[86])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962772+c<<2+1788))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6628(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4115 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962772+c<<2+1860))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6663(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4129 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962772+c<<2+2112))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6617(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962772+g<<2)+2148))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6617(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962772+g<<2)+2184))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6841(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[94])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn6990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G36
	if c != l {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	i = h
f:
	v = m.Env.PyLong_FromLong(m, i+1)
	a = m.M
	return v
a:
	return g
b:
	s = m.G35
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_add(y, float64(1)))
	a = m.M
	return t
c:
	e = b & 2
	f = int32(uint32(b) >> 3)
	if f == 1 {
		goto d
	}
	if f != 2 {
		goto h
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = w<<30 | x
	if e != 0 {
		goto i
	}
	k = j
j:
	n = m.Env.PyLong_FromLongLong(m, k+1)
	a = m.M
	return n
h:
	o = m.G36
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return r
i:
	k = 0 - j
	goto j
g:
	u = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	g = u
	goto a
e:
	i = 0 - h
	goto f
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7026(m *base.Module) int32 {
	a := m.M
	var j, c, f, k, g, l, h, i, n, o, p, q, r, b, d, e int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, g, c+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[97]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[98]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[99]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))) = b + 967892
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))) = b + 967732
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))) = b + 967620
		e = 0
	} else {
		i = -1
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
			e = i
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			o = m.G1
			p = m.G15
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+90162, c)
			a = m.M
			e = i
		}
	}
	m.G0 = c + 16
	return e
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7090(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn7133(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+966500+e<<2+2812)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn7170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+1596))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+1704))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+2136))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+2208))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7160(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966500+g<<2)+2280))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7419(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7466(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[117])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7632(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7666(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4786 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[118])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[118]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+970644+c<<2+804))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[120])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+970644+g<<2)+876))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7672(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+970644+g<<2)+912))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7688(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4794 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[123])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+970644+c<<2+948))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7729(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[124])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, g, e, n, o, p, h, q, r, i, s, b, t, f, j int32
	var k, u, v, w, x, y, d int32
	_ = y
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto b
	}
	o = m.G5
	if l1 == 0 {
		h = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = p
d:
	q = m.G5
	if l2 == 0 {
		i = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = r
e:
	s = m.G5
	b = m.Env.PySlice_New(m, h, i, s)
	a = m.M
	if b == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = f
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = f
a:
	m.G0 = c + 16
	return d
c:
	d = 0
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = m.G1
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+82676, c)
	a = m.M
	goto c
}
func Fn7760(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7815(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7855(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971748+g<<2)+1072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7856(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4900 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+971748+c<<2+1108))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7855(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971748+g<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7866(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+4904 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+971748+c<<2+1180))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn7927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7998(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8000(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8047(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5006 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[132])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+973012+c<<2+880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8052(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5008 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+973012+c<<2+916))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8057(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5010 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+973012+c<<2+952))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8067(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5014 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[135])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+973012+c<<2+1024))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8072(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5016 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+973012+c<<2+1060))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[137])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn8148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8219(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8261(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974228+g<<2)+1412))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8272(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5142 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[140]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+974228+c<<2+1520))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8297(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5152 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+974228+c<<2+1700))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8261(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974228+g<<2)+1808))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8318(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5160 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[144])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[144]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+974228+c<<2+1844))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8323(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5162 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[145]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+974228+c<<2+1880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn8381(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8459(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8594(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn8612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8614(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn8713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[149])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn8872(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn8934(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5530 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+978756+c<<2+1944))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8922(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+978756+g<<2)+2016))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn9034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, g, e, n, o, p, h, q, r, i, s, b, t, f, j int32
	var k, u, v, w, x, y, d int32
	_ = y
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+56))
	if e == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if n == 0 {
		goto b
	}
	o = m.G5
	if l1 == 0 {
		h = o
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = p
d:
	q = m.G5
	if l2 == 0 {
		i = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	i = r
e:
	s = m.G5
	b = m.Env.PySlice_New(m, h, i, s)
	a = m.M
	if b == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = f
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = f
a:
	m.G0 = c + 16
	return d
c:
	d = 0
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	v = m.G1
	w = m.G10
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+82676, c)
	a = m.M
	goto c
}
func Fn9096(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[154])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn9211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9296(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5697 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[155])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[155]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+981428+c<<2)+uint32(_consts[156]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9306(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5701 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+981428+c<<2)+uint32(_consts[158]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[161])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[164])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[167])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[170])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[171])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[172])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[173])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[176])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9273(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+981428+g<<2)+uint32(_consts[179])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[180])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn9570(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn9714(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[181])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn9782(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn9819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn9928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[182])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn9951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10058(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[183])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[184])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[185])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10325(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6356 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[186]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+990932+c<<2+1356))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10372(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6374 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[187]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+990932+c<<2+1680))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10331(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+990932+g<<2)+1752))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10387(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6380 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[190])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+990932+c<<2+1788))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10392(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6382 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[191])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[191]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+990932+c<<2+1824))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10397(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6384 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[192])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[192]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+990932+c<<2+1860))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10331(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[194])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+990932+g<<2)+1896))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10331(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[196])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+990932+g<<2)+1932))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[197])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[198])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[199])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10689(m *base.Module) int32 {
	a := m.M
	var i, b, c, j, k, l, n, o, p, d, e, q, f, r, s, g int32
	var h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	c = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	d = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208]))) = f
	if f == 0 {
		goto a
	}
	r = m.G30
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = m.G1
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209]))) = g
	if g != 0 {
		h = 0
		goto b
	}
a:
	h = -1
b:
	m.G0 = b + 32
	return h
}
func Fn10779(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6652 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[210]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+993876+c<<2+1008))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[211])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10850(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10941(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6754 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[212]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+994980+c<<2+780))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn10998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn11321(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn11372(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11389(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7053 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[215])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[215]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+999092+c<<2+2116))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[216])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn11525(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, b, p, g, h, i, e, j, q, r, s, t, u, f, k int32
	var l, n, d int32
	_ = u
	o = m.G0
	c = o - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = m.Env.PyNumber_Check(m, b)
	a = m.M
	if p == 0 {
		goto d
	}
	g = m.Env.PyNumber_Long(m, b)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h <= 1073741823 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
c:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = n
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	f = -1
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = f
		goto a
	}
	n = f
	goto c
d:
	j = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 10864
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G10
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+30535, c)
	a = m.M
	goto b
e:
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	e = 0
	if i == e {
		n = e
		goto c
	}
	d = e
	goto a
}
func Fn11647(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7166 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[217])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1001300+c<<2+1044))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11657(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7170 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[218])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[218]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1001300+c<<2+1116))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[219])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11646(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[220])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1001300+g<<2)+1224))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[221])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11646(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[222])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1001300+g<<2)+1260))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[223])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn11757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn11834(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7293 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[224])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[224]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1002644+c<<2+700))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11840(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[226])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1002644+g<<2)+772))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[227])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn11951(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, c, r, d, s, t, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[228])))
	j = m.G5
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[229])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = m.Env.PyDict_SetItem(m, b, n, p)
	a = m.M
	if q < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	r = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < d {
		goto c
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	return c
a:
	g = m.G1
	Fn11952(m, g+105366, 414, g+1743)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn11960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12016(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[231])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1003508+g<<2)+2204))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12016(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1003508+g<<2)+2240))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12042(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7392 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[234])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[234]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1003508+c<<2+2312))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn12061(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7400 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[235])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[235]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1003508+c<<2+2456))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn12084(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7408 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[236]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1003508+c<<2+2600))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn12116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[237])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn12322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[238])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[239])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[240])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12638(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[241])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12690(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn12773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[242])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12763(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[243])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[243]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1008980+g<<2)+2560))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12763(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1008980+g<<2)+2632))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn12829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50853
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+125306, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn12888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, f, c, d, g, h, q, i, j, r, s int32
	var e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G83
	if b == k {
		goto a
	}
	l = m.G85
	if b == l {
		goto a
	}
	n = m.G81
	if b == n {
		goto a
	}
	o = m.G77
	if b == o {
		goto a
	}
	p = m.G84
	if b != p {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
b:
	return e
c:
	q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l1)
		a = m.M
		return r
	}
	s = m.Env.PyObject_SetAttr(m, l0, i, l1)
	a = m.M
	e = s
	goto b
}
func Fn12968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, e, f, g, q, r, s, t, u, v, h, i, c, j int32
	var w int32
	var x, y, k, d, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G36
	if o != p {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	c = i
f:
	j = base.I32_div_s(c, l2)
	w = m.Env.PyLong_FromLong(m, j-base.B2i32(c < j*l2))
	a = m.M
	return w
a:
	return h
b:
	v = m.Env.PyNumber_FloorDivide(m, l0, l1)
	a = m.M
	h = v
	goto a
c:
	f = b & 2
	g = int32(uint32(b) >> 3)
	if g == 1 {
		goto d
	}
	if g != 2 {
		goto g
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	k = x<<30 | y
	if f != 0 {
		goto h
	}
	d = k
i:
	l = base.I64_extend_i32_u(l2)
	n = base.I64_div_s(d, l)
	q = m.Env.PyLong_FromLongLong(m, n-base.I64_extend_i32_u(base.B2i32(d < n*l)))
	a = m.M
	return q
g:
	r = m.G36
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+116))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
h:
	d = 0 - k
	goto i
e:
	c = 0 - i
	goto f
}
func Fn12970(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 1
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G35
	if c == i {
		goto a
	}
	j = m.G36
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G17
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 1
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l != 0)
e:
	n = m.G31
	if a == n {
		goto b
	}
	o = m.G30
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G31
	d = base.B2i32(a == q)
h:
	e = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
c:
	return d
g:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = r
	goto h
}
func Fn13013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[248])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[249])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13281(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1015044+g<<2)+1696))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn13578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[255])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13704(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, r, c, s, d, t, u int32
	var e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[256])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[257])))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.Env.PyDict_SetItem(m, b, o, q)
	a = m.M
	if r < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	s = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < d {
		goto c
	}
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(t))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = u
	return c
a:
	g = m.G1
	Fn13705(m, g+105197, 160, g+2899)
	a = m.M
	return 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn13746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[258])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[259])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn13897(m *base.Module) int32 {
	a := m.M
	var k, b, c, l, d, e, f, g, n, h, o, p, i, j int32
	var q int64
	k = m.G0
	b = k - 16
	m.G0 = b
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	d = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	q = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	h = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[265]))) = h
	if h == 0 {
		goto a
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = m.G1
	i = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[266]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn13957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[267])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn14130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn14127(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[268])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+1019348+e<<2+3248)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[269])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn14147(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8545 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[270])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+1924))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14179(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn14153(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019348+g<<2)+2104))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn14195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[273])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn14153(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[274])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[274]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019348+g<<2)+2212))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn14205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[275])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn14153(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[276])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019348+g<<2)+2284))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn14216(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8571 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[277])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2392))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14222(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8573 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[278])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2428))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14228(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8575 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[279])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[279]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2464))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14244(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8581 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[280])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[280]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2572))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14266(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8589 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[281])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[281]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2716))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14271(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8591 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[282])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[282]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2752))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14281(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, p, f, c, q, g, r int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8595 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[283])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[283]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019348+c<<2+2824))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn14317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[284])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn14368(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn14370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, f, c, d, g, h, q, i, j, r, s int32
	var e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G75
	if b == k {
		goto a
	}
	l = m.G76
	if b == l {
		goto a
	}
	n = m.G29
	if b == n {
		goto a
	}
	o = m.G70
	if b == o {
		goto a
	}
	p = m.G11
	if b != p {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
b:
	return e
c:
	q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[285])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l1)
		a = m.M
		return r
	}
	s = m.Env.PyObject_SetAttr(m, l0, i, l1)
	a = m.M
	e = s
	goto b
}
func Fn14517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[286])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
func Fn14604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, n, o, p, q, r, g, f, b, h, i, c, j, k, s int32
	var t, u, v, d int32
	e = 0
	if l1 == e {
		f = e
		goto a
	}
	l = m.G5
	if l1 == l {
		f = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&32 != 0 {
		goto d
	}
	p = m.G1
	q = m.G10
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+19486)
	a = m.M
e:
	d = -1
b:
	return d
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f
	if b == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	c = 0
	j = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if j == c {
		d = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		d = c
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[287])))
	u = m.G5
	v = m.Env.PyDict_SetItem(m, k, t, u)
	a = m.M
	if -1 < v {
		d = c
		goto b
	}
	goto e
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	f = l1
	goto a
}
