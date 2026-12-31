//go:build !arm64 && !amd64

package p179

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn278(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn276(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn281(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn276(m, h, l)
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
func Fn284(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn303(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn300(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn610(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn622(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn622(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn642(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn734(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn642(m, h, l)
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
func Fn741(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn764(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 720200
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = d
	f = Fn782(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn765(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 720412
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = d
	f = Fn782(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn769(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn783(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn783(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn804(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn959(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn963(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn1035(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn804(m, h, l)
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
func Fn1190(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1199(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1199(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1252(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn1258(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1272(m, h, l)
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
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G27
		if b != d {
			f = m.G25
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn1252(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_s(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 10 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == 1)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn1272(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1325(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1334(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1334(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1353(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1417(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1353(m, h, l)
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
func Fn1461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1469(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1469(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1536(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1543(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1543(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1607(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1608(m, h, l)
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
func Fn1608(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1657(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1665(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1665(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1726(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1738(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1726(m, h, l)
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
func Fn1814(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1838(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1844(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1844(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, h, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
			}
		}
	}
	return b
}
func Fn1905(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1917(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1917(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1937(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2011(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[22])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2012(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1906(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2026(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2074(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2074(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2093(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2165(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2093(m, h, l)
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
func Fn2173(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn2218(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2219(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2063(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2263(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2273(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2273(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2288(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2359(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2288(m, h, l)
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
func Fn2477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2478(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2553(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn2579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, h, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
			}
		}
	}
	return b
}
func Fn2582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2594(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2594(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2615(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2695(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2701(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2583(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2717(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn2729(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2615(m, h, l)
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
func Fn2799(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn2836(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2847(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2847(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2917(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2928(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2928(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2947(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3026(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2947(m, h, l)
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
func Fn3032(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3064(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3064(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3083(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3163(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3083(m, h, l)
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
func Fn3167(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn3224(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3233(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3233(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3267(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3344(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn3355(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3267(m, h, l)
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
func Fn3392(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3399(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3399(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3420(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3542(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3555(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3555(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3576(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3680(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3576(m, h, l)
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
func Fn3717(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3725(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3725(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3814(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3814(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3981(m *base.Module) int32 {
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
	k = m.G15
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
func Fn4044(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4054(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4054(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4083(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4162(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4170(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4170(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4201(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4346(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4346(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4376(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4490(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4500(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4491(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn4500(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4521(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4622(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 776796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4623(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4624(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4625(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777432
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4626(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777644
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4627(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4628(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 778068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4629(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 778280
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4630(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 778492
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4631(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 778704
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4632(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 778916
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4633(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 779128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4634(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 779340
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4635(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 779552
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4636(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 779764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4637(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 779976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4638(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 780188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4639(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 780400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4640(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 780612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4641(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 780824
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4642(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 781036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4643(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 781248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4644(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 781460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4645(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 781672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4646(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 781884
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4647(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4648(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4649(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = d
	f = Fn4661(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4654(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4666(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4666(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4694(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn4931(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4694(m, h, l)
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
func Fn5077(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5086(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5086(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5120(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5129(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn5144(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5120(m, h, l)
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
func Fn5204(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5214(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5254(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5298(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5309(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5309(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5359(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5360(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5369(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5371(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5371(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5422(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5432(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5565(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5572(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5576(m, h, l)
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
func Fn5576(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5603(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5615(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5615(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5632(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5723(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5723(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5742(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5744(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5822(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5742(m, h, l)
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
func Fn5874(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5889(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5889(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn5963(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5984(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5984(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6052(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6057(m, h, l)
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
func Fn6055(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn6057(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6095(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6108(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6108(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6114(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6166(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = d
	f = Fn6257(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6167(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = d
	f = Fn6257(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6168(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6169(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805408
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6170(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805620
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6171(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805832
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6172(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6173(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6174(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806468
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6175(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6176(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6177(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807104
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6178(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6179(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6180(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807740
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6181(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6182(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6183(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808376
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6184(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808588
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6185(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 808800
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6186(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809012
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6187(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809224
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6188(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6189(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6190(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 809860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6191(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6192(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = d
	f = Fn6257(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6193(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6194(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6195(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6196(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6197(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6198(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6199(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6200(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6201(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812192
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6202(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6203(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812616
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6204(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812828
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6205(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813040
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6206(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813252
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6207(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813464
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6208(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6209(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6210(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814100
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6211(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814312
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6212(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814524
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6213(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814736
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6214(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 814948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6215(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6216(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815372
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6217(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6218(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6219(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6220(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6221(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816432
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6222(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816644
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6223(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6224(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 817068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = d
	f = Fn6257(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6228(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6258(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6258(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6292(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6297(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn6738(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6292(m, h, l)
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
func Fn6765(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn6867(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7001(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[166])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7011(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7011(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7041(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7042(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7149(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7158(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7158(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7188(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7189(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7272(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7188(m, h, l)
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
func Fn7306(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[170])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7319(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7319(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7344(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7435(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7344(m, h, l)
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
func Fn7451(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7459(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7459(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7489(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7602(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7605(m, h, l)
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
func Fn7605(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7618(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7627(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7627(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7676(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7677(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7696(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7705(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7705(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7726(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7789(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn7822(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7833(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7833(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7866(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7869(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn7968(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn7979(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7866(m, h, l)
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
func Fn8018(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8022(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8022(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8039(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8044(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8044(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8097(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8105(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G23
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
	T = m.G23
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8111(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8105(m, h, l)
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
func Fn8140(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841668
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[184]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8141(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841880
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8142(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842092
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8143(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842304
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8144(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842516
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8145(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842728
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8146(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8147(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843152
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8148(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843364
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8149(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843576
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8150(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843788
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8151(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 844000
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = d
	f = Fn8165(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8155(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8166(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8166(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8197(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8333(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8359(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn8385(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8197(m, h, l)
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
func Fn8465(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8473(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8473(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8488(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8554(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8488(m, h, l)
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
func Fn8561(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn8590(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8602(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8602(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8605(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8613(m, h, l)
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
func Fn8613(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8629(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn8714(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn8858(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854112
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))) = d
	f = Fn8884(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8859(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854324
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[203]))) = d
	f = Fn8884(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8860(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854536
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[204]))) = d
	f = Fn8884(m, d)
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
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8861(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854748
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))) = d
	f = Fn8884(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8867(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8880(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8880(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8906(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9078(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8906(m, h, l)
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
func Fn9107(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn9212(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208]))) = d
	f = Fn9228(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9213(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))) = d
	f = Fn9228(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9218(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9233(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9233(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9250(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9393(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9250(m, h, l)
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
func Fn9395(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn9401(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9440(m *base.Module, l0 int32) int32 {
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
	i = Fn9441(m)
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
	l = Fn9219(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9470(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9485(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9480(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9485(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9536(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9563(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9575(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9575(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9592(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9593(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9659(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[217])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9660(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9565(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9670(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9696(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9592(m, h, l)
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
func Fn9699(m *base.Module, l0 int32) {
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
	i = m.G16
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+107106, b)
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
func Fn9720(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9734(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9734(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9758(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9760(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9833(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9862(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, h, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
			}
		}
	}
	return b
}
func Fn9864(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9872(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9872(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn9913(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn9929(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9933(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9933(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9934(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9938(m, h, l)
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
func Fn9939(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9957(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9965(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9965(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10031(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10053(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10053(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10054(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10078(m, h, l)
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
func Fn10078(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10079(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10131(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10170(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn10321(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10324(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10324(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10325(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10436(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn10443(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10325(m, h, l)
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
func Fn10498(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10508(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10554(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn10579(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10584(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10584(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10642(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[234])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10657(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10656(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10657(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10756(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10769(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10769(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10785(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10787(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn10959(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10785(m, h, l)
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
	var h, b, i, c, d, j, k, l, e, f, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[238])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = Fn10978(m)
	a = m.M
	if j < d {
		g = d
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	e = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = Fn10754(m, e, b+12, -2147483647, f)
	a = m.M
	g = n
b:
	m.G0 = b + 16
	return g
}
func Fn10983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11120(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11132(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11132(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11191(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11188(m, h, l)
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
func Fn11192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11214(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[241])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11224(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11224(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11304(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11331(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11384(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11393(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11393(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11428(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11500(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11501(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11554(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11612(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11621(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11621(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11693(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11703(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11703(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11718(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn11738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11773(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11775(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11775(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11814(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11826(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11826(m *base.Module, l0 int32) int32 {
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11842(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G23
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
	S = m.G23
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12034(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn12080(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11842(m, h, l)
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
func Fn12114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn12284(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12289(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12289(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12337(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12339(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12331(m, h, l)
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
func Fn12370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, h, l0, c)
			}
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
			}
			if l1 == 1 {
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
				}
			}
		}
	}
	return b
}
func Fn12371(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12389(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12388(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12389(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12457(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12443(m, h, l)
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
func Fn12459(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn12493(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12500(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12499(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12500(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn12525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn12557(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G26
	if l0 == e {
		goto a
	}
	f = m.G14
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G26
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
func Fn12564(m *base.Module) int32 {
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
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12544(m, h, l)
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
func Fn12575(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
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
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12576(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12576(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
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
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77837, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
