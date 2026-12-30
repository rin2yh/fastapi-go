//go:build !arm64 && !amd64

package p171

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p170"
	"unsafe"
)

func Fn240(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn308(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn357(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn299(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn410(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn423(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn553(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn440(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn943(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1147(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1224(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1329(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn1373(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1520(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1392(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1525(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn1636(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1668(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1841(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1668(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1881(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2015(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn2025(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2175(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn2184(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2271(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+123609, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn2284(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 680316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2285(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 680528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2286(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 680740
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2287(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 680952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2288(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 681164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2289(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 681376
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2290(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 681588
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2291(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 681800
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2292(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682012
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2293(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682224
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2294(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2295(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2296(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2297(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2298(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2299(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2300(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2301(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2302(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 684132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2303(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 684344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2304(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 684556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2305(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 684768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2306(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 684980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2307(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685192
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2308(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2309(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685616
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2310(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685828
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2311(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686040
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2312(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686252
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2313(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686464
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2314(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2315(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2316(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 687100
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2317(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 687312
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2318(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 687524
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2319(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 687736
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2320(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 687948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2321(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 688160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2322(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 688372
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2323(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 688584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2324(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 688796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2325(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 689008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2326(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 689220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2327(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 689432
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2328(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 689644
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2329(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 689856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2330(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 690068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2331(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 690280
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2332(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 690492
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2333(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 690704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2334(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 690916
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2335(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2336(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691340
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2337(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691552
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2338(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2339(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2340(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 692188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2341(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 692400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2342(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 692612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2343(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 692824
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2344(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 693036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2345(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 693248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2346(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 693460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2347(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 693672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2348(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 693884
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2349(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 694096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2350(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 694308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2351(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 694520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2352(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 694732
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2353(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 694944
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2354(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 695156
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2355(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 695368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2356(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 695580
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2357(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 695792
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2358(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 696004
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = d
	f = Fn2375(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2363(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn2376(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3073(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2409(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3110(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3233(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+123609, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn3277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3286(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3390(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3405(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 705272
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3406(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 705484
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3407(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 705696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3408(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 705908
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3409(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 706120
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3410(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 706332
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3411(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 706544
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3412(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 706756
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3413(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 706968
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3414(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 707180
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3415(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 707392
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3416(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 707604
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3417(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 707816
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3418(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 708028
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = d
	f = Fn3439(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3423(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3440(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3657(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3473(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3735(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3784(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3811(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3936(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3946(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3845(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3958(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 715440
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3959(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 715652
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3960(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 715864
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3961(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 716076
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3962(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 716288
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3963(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 716500
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3964(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 716712
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3965(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 716924
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3966(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 717136
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3967(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 717348
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3968(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 717560
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3969(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 717772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3970(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 717984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3971(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 718196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3972(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 718408
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3973(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 718620
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3974(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 718832
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3975(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 719044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3976(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 719256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3977(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 719468
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3978(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 719680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3979(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 719892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3980(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 720104
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3981(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 720316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = d
	f = Fn3997(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3986(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3998(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4029(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4360(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4361(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4362(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4363(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4364(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723824
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4365(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4366(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4367(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4368(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4369(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724884
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4370(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4371(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4372(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4373(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725732
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4374(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725944
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4375(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726156
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4376(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4377(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726580
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4378(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726792
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4379(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 727004
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4380(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 727216
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4381(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 727428
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4382(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 727640
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4383(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 727852
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4384(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 728064
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4385(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 728276
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4386(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 728488
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4387(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 728700
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4388(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 728912
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4389(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 729124
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4390(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 729336
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4391(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 729548
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4392(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 729760
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4393(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 729972
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = d
	f = Fn4409(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4410(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4687(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn4769(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, j, k, l, e, f int32
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	e = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn4809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4818(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4897(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn4907(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4987(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 735900
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4988(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 736112
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4989(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 736324
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4990(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 736536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4991(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 736748
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4992(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 736960
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4993(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 737172
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4994(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 737384
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4995(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 737596
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[183]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4996(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 737808
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4997(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 738020
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4998(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 738232
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4999(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 738444
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5000(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 738656
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5001(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 738868
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5002(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739080
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5003(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739292
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5004(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739504
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5005(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739716
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5006(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5007(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 740140
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5008(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 740352
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5009(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 740564
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5010(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 740776
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))) = d
	f = Fn5026(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5015(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn5027(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5058(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5340(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn5348(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5477(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 747512
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201]))) = d
	f = Fn5497(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5478(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 747724
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))) = d
	f = Fn5497(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5479(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 747936
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))) = d
	f = Fn5497(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5480(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 748148
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = d
	f = Fn5497(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5498(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5756(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5951(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6066(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6077(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6231(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6238(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6311(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6322(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6355(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6553(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6355(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn6588(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6739(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6745(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn6762(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn6577(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn6751(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6621(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn6793(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 770768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6794(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 770980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[214]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6795(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771192
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[215]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6796(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6797(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771616
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6798(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771828
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6799(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772040
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6800(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772252
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6801(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772464
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6802(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6803(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6804(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 773100
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6805(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 773312
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6806(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 773524
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6807(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 773736
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6808(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 773948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6809(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 774160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6810(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 774372
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6811(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 774584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6812(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 774796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6813(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 775008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6814(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 775220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6815(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 775432
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6816(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 775644
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6817(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 775856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6818(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 776068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = d
	f = Fn6834(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6823(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6835(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7211(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7367(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7378(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_ = o
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(d)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, k+123706, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn7558(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7676(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7590(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn7690(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7742(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7884(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7940(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 792696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = d
	f = Fn7959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7941(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 792908
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = d
	f = Fn7959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7942(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 793120
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = d
	f = Fn7959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7943(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 793332
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = d
	f = Fn7959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7948(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7960(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8190(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8199(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8299(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8231(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8330(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[250])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn8331(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn8195(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn8348(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8355(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8463(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8386(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8486(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[252])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn8487(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn8349(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn8504(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8509(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8635(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8650(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8748(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8751(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8650(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8853(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8905(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[256]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8906(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8907(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8908(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[259]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8909(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808192
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[260]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8910(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8911(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808616
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8912(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808828
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8913(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809040
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8914(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809252
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8915(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809464
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8916(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8917(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8918(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810100
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[269]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8919(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810312
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[270]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8920(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810524
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8921(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810736
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8922(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8923(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8924(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811372
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8925(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8926(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8927(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8928(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8929(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812432
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8930(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812644
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[281]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[281])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8931(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[282]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8932(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[283]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[283])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8933(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813280
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[284]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8934(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813492
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8935(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8936(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813916
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8937(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8938(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814340
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8939(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814552
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8940(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[291]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[291])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8941(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[292]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8942(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[293]))) = d
	f = Fn8964(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[293])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8967(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9258(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9329(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8997(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9495(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9536(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9578(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9709(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9610(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9781(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9826(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9842(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[298])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9862(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9932(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9938(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9938(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10003(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 828500
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10004(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 828712
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10005(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 828924
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10006(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829136
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[305]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[305])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10007(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829348
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[306]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10008(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829560
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10009(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10010(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309]))) = d
	f = Fn10024(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10017(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10029(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10029(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[311])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10237(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn10293(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10295(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10295(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10305(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10311(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10311(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[315])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10364(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, j, k, l, e, f int32
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	e = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn10370(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[322])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10379(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10379(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10453(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[324])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10462(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10462(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[325])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10589(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn10618(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[326])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn10619(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn10456(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn10632(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10640(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10640(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn10748(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == 1)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn10748(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn10785(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10802(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10802(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10832(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10962(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10832(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn10977(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11110(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11122(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11122(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11186(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11294(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11174(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn11323(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[333])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11336(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11336(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11367(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11471(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn11471(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == l2)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn11501(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11367(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn11560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11569(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11641(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[336])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11569(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11653(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11678(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 856956
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337]))) = d
	f = Fn11700(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11679(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 857168
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338]))) = d
	f = Fn11700(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11680(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 857380
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[339]))) = d
	f = Fn11700(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[339])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11681(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 857592
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[340]))) = d
	f = Fn11700(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11685(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11701(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11701(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[342])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11885(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11930(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11733(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12015(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn12024(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[343])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12088(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12098(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12098(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[345])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn12232(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12242(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12242(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[347])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12321(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn12354(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[348])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12398(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn12432(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[349])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12448(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[350])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn12562(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn12603(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12478(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12707(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[351])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12720(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12720(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[352])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn12792(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn12811(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12773(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12829(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[353])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12838(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12838(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[354])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12886(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn12907(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[355])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12913(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn12913(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[356])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12963(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn13036(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_ = o
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(d)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, k+123706, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn13039(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn13060(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[357])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn13039(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == l2)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn13078(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[358])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13088(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13088(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[359])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13156(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn13192(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[360])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13206(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13206(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[361])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn13357(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn13384(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+123609, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn13388(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn13226(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn13436(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[362])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13448(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[363])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn13510(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn13506(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn13557(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[364])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13568(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13568(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[365])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13569(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn13617(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn13617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn13645(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[366])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13659(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13659(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[367])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13711(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn13712(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn13712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G14
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn13727(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn13767(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886604
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[368]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[368])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13768(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886816
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[369]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[369])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13769(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887028
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[370]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[370])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13770(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887240
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[371]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[371])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13771(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887452
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[372]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[372])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13772(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887664
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[373]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[373])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13773(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887876
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[374]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[374])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13774(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888088
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[375]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[375])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13775(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888300
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[376]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[376])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13776(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888512
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[377]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[377])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13777(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888724
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[378]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[378])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13778(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888936
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[379]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13779(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 889148
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[380]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13780(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 889360
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[381]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[381])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13781(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 889572
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[382]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13782(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 889784
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[383]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13783(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 889996
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[384]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[384])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13784(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 890208
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[385]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[385])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13785(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 890420
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[386]))) = d
	f = Fn13808(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[386])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn13798(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[387])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn13809(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn13809(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[388])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn13840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G14
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn14134(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[389])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn14135(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[389])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn13804(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn14141(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn13840(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn14188(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[390])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn14189(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn14189(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[391])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn14206(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[392])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn14217(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn14217(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[393])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn14284(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn14278(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn14307(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[394])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn14315(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn14315(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[395])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+89092, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn14366(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
