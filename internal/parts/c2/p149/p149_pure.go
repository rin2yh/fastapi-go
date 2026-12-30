//go:build !arm64 && !amd64

package p149

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p148"
	"unsafe"
)

func Fn238(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn239(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 0
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G25
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 0
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l == 0)
e:
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn242(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3608))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3644))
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
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3716))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+783188+g<<2)+3752))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8607)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15276, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8356)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15179, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn563(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn578(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8607)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15276, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8356)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15179, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn671(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn718(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn748(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+787972+g<<2)+1504))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn753(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn748(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+787972+g<<2)+1540))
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
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8607)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15276, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8356)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15179, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn836(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn855(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, d, o, f, p, e, q, r, s, t, u, v, w, x int32
	var c, y, g, h, z, A, B, i, j, C, k int32
	l = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	if b == 0 {
		goto a
	}
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[14])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	x = m.G0
	c = x - 16
	m.G0 = c
	y = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	z = Fn857(m)
	a = m.M
	if z < h {
		k = h
		goto h
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	i = B
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	C = Fn701(m, i, c+12, -2147483647, j)
	a = m.M
	k = C
h:
	m.G0 = c + 16
	return k
e:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	w = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	return w
f:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	t = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, s, 0)
	a = m.M
	return t
d:
	e = 0
	q = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return q
c:
	f = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return p
b:
	o = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return o
}
func Fn881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn897(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn900(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn918(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn946(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+789620+f<<2)+uint32(_consts[18])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8607)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15276, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8356)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15179, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G24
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
	s = m.G23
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
	o = m.G24
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return r
i:
	k = 0 - j
	goto j
g:
	u = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	g = u
	goto a
e:
	i = 0 - h
	goto f
}
func Fn1098(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn1101(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn895(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+8607)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G30
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+15276, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn1298(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1328(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+795252+f<<2)+1336))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn1380(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1401(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[26])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn1405(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[26])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn1281(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[28])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, f, c, d, g, h, q, i, j, r, s int32
	var e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G58
	if b == k {
		goto a
	}
	l = m.G59
	if b == l {
		goto a
	}
	n = m.G28
	if b == n {
		goto a
	}
	o = m.G53
	if b == o {
		goto a
	}
	p = m.G17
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
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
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
func Fn1495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn1670(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn1800(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1830(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+799444+g<<2)+1892))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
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
func Fn1847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn1830(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+799444+g<<2)+2000))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1891(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1928(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2018(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[36])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn2036(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn1963(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn2022(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 0
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G25
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 0
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l == 0)
e:
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2138(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn2187(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn2219(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+803396+f<<2)+1964))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2219(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2000))
		c = 0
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
func Fn2235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2219(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2036))
		c = 0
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
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn2219(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+803396+g<<2)+2108))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2318(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 0
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G25
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 0
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l == 0)
e:
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2329(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2445(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn2456(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, d, e, l, n, f, o, g, p, q, c, r, h, s, t int32
	var i, j int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g {
		goto c
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 1
c:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	r = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto d
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 1
d:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	return c
a:
	Fn2410(m, b)
	a = m.M
	i = 0
	Fn2410(m, i)
	a = m.M
	j = m.G1
	Fn2460(m, j+77910, 1711, j+2690)
	a = m.M
	return i
}
func Fn2458(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, d, e, l, n, f, o, g, p, q, c, r, h, s, t int32
	var i, j int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = m.G12
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g {
		goto c
	}
	p = m.G12
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 1
c:
	q = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	r = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto d
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 1
d:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	return c
a:
	Fn2410(m, b)
	a = m.M
	i = 0
	Fn2410(m, i)
	a = m.M
	j = m.G1
	Fn2460(m, j+77910, 2343, j+2690)
	a = m.M
	return i
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn2478(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+805924+f<<2)+uint32(_consts[51])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[54])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[57])))
		c = 0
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
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[60])))
		c = 0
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
func Fn2588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[63])))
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
func Fn2604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+805924+f<<2)+uint32(_consts[66])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn2610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2510(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[68])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+805924+g<<2)+uint32(_consts[69])))
		c = 0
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
func Fn2674(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2769(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn2822(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, h, c, i, j, k, l, a, n, o, p, q, r, d, e, f int32
	g = m.G5
	if l1 != g {
		goto d
	}
	h = m.G5
	if l0 == h {
		return 0
	}
a:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	b = m.M
	if a != 0 {
		goto e
	}
	return -1
d:
	c = *(*int32)(unsafe.Add(b, uint32(l0)+4))
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G25
	if c != k {
		goto a
	}
	if l0 == l1 {
		return 0
	}
	l = m.Env.PyUnicode_Equal(m, l0, l1)
	b = m.M
	return base.B2i32(l == 0)
e:
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn2976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[70])))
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
func Fn2998(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn3025(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3054(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+814244+g<<2)+1312))
		c = 0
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
func Fn3060(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3054(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+814244+g<<2)+1348))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn3116(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn3318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn3320(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3351(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3352(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[76])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+816980+f<<2)+2236))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3352(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+816980+f<<2)+2272))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3352(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+816980+g<<2)+2308))
		c = 0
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
func Fn3471(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn3524(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn3611(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[82])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn3616(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[82])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn3506(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[84])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn3658(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn3660(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3691(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+792))
		c = 0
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
func Fn3701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3691(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[88])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+828))
		c = 0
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
func Fn3703(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn3706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3691(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+864))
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
func Fn3711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3691(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+820276+g<<2)+900))
		c = 0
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
func Fn3774(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3983(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn4078(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4175(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn4258(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4289(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4290(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+824964+f<<2)+1468))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4290(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+824964+g<<2)+1540))
		c = 0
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
func Fn4339(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn4559(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn4696(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[98])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+829108+f<<2)+3232))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[100])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3268))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[102])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3304))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3340))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3376))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4726(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+829108+g<<2)+3412))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn4817(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G24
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
	r = m.G24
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
func Fn4947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, b, f, d, l, n, o, e, g, p, q, r, h, i, j, c int32
	_ = o
	k = m.G0
	b = k - 32
	m.G0 = b
	if l2 < 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 44545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 21106
	l = m.G13
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, d+104387, b)
	a = m.M
	c = f
a:
	m.G0 = b + 32
	return c
c:
	if l3 == 0 {
		goto b
	}
	e = 0
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g < e {
		c = e
		goto a
	}
	if g == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if q&4 != 0 {
		goto b
	}
	r = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if r == 0 {
		c = e
		goto a
	}
b:
	h = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
		c = h
		goto a
	}
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(j))) = i + 1
	c = j
	goto a
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn5094(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5126(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+834452+g<<2)+2436))
		c = 0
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
func Fn5171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5126(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+834452+g<<2)+2544))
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
func Fn5220(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn5230(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5253(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn5341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn5343(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5374(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837092+g<<2)+1700))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5386(m *base.Module, l0 int32) {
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
	if n != k+2836 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+837092+c<<2+1772))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5392(m *base.Module, l0 int32) {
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
	if n != k+2838 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+837092+c<<2+1808))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn5438(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn5534(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5567(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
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
	if n != k+2952 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn5573(m *base.Module, l0 int32) {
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
	if n != k+2954 {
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
	*(*int32)(unsafe.Add(a, uint32(g+838996+c<<2)+uint32(_consts[119]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[122])))
		c = 0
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
func Fn5589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[125])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+838996+f<<2)+uint32(_consts[128])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[131])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+838996+f<<2)+uint32(_consts[134])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5566(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+838996+g<<2)+uint32(_consts[137])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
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
func Fn5679(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn5690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn5692(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, l, d, e, n, o, p, q, r, s, t, u, v, f int32
	var w, g, h, x int32
	var y, z, i, j int64
	var A float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G24
	if c != k {
		s = m.G23
		if c != s {
			u = m.G65
			v = m.G66
			if l2 != 0 {
				f = v
			} else {
				f = u
			}
			w = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return w
		}
		A = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		t = m.Env.PyFloat_FromDouble(m, base.F64_add(A, float64(-1)))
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
			x = m.Env.PyLong_FromLong(m, h+-1)
			a = m.M
			return x
		}
		if e != 2 {
			o = m.G24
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
		n = m.Env.PyLong_FromLongLong(m, j+-1)
		a = m.M
		return n
	}
	l = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	return l
}
func Fn5847(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 5554
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G13
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21043, c)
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
func Fn5895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn5917(m *base.Module, l0 int32) {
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
	if n != k+3206 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[139]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+844980+c<<2+2644))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5925(m *base.Module, l0 int32) {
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
	if n != k+3208 {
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
	*(*int32)(unsafe.Add(a, uint32(g+844980+c<<2+2680))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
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
func Fn6056(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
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
func Fn6209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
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
func Fn6222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn6266(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6297(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+832))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6297(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+868))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6297(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+904))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6297(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+940))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6297(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[153])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+848724+g<<2)+976))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn6360(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn6428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn6430(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6454(m *base.Module, l0 int32) {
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
	if n != k+3488 {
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
	*(*int32)(unsafe.Add(a, uint32(g+849780+c<<2)+uint32(_consts[156]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6461(m *base.Module, l0 int32) {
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
	if n != k+3490 {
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
	*(*int32)(unsafe.Add(a, uint32(g+849780+c<<2)+uint32(_consts[158]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[159])))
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
func Fn6532(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn6589(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 5554
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G13
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21043, c)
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
func Fn6593(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G24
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
	r = m.G24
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
func Fn6604(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&126 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn6702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn6704(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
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
func Fn6775(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn6805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&2147483646 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn6825(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn6855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6856(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[162])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+855252+g<<2)+1348))
		c = 0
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
func Fn6867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6856(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[164])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855252+f<<2)+1420))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6868(m *base.Module, l0 int32) {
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
	if n != k+3732 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+855252+c<<2+1456))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6856(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+855252+g<<2)+1492))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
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
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn6856(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+855252+g<<2)+1528))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6884(m *base.Module, l0 int32) {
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
	if n != k+3738 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+855252+c<<2+1564))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6890(m *base.Module, l0 int32) {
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
	if n != k+3740 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+855252+c<<2+1600))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[172])))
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
func Fn6965(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G23
	if c == i {
		goto a
	}
	j = m.G24
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G25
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
	n = m.G12
	if a == n {
		goto b
	}
	o = m.G11
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G12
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
func Fn7047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn7049(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+856948+f<<2)+3100))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+856948+g<<2)+3136))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7100(m *base.Module, l0 int32) {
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
	if n != k+3868 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[177]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+856948+c<<2+3172))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+856948+g<<2)+3208))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+856948+g<<2)+3244))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+856948+g<<2)+3280))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7079(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+856948+g<<2)+3316))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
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
func Fn7174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7175(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G24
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
	r = m.G24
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
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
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
func Fn7314(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn7345(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, d, e, l, n, f, o, g, p, q, c, r, h, s, t int32
	var i, j int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(k)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	f = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	o = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < g {
		goto c
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = g + 1
c:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	r = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto d
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 1
d:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	return c
a:
	Fn7317(m, b)
	a = m.M
	i = 0
	Fn7317(m, i)
	a = m.M
	j = m.G1
	Fn7346(m, j+77677, 383, j+1454)
	a = m.M
	return i
}
func Fn7349(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn7367(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn7398(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+861268+f<<2)+1528))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7398(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+861268+g<<2)+1564))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7416(m *base.Module, l0 int32) {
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
	if n != k+4035 {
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
	*(*int32)(unsafe.Add(a, uint32(g+861268+c<<2+1600))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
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
func Fn7508(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn7572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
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
func Fn7585(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7617(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 5554
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G13
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+21043, c)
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
func Fn7661(m *base.Module, l0 int32) {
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
	if n != k+4179 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+863700+c<<2+1072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7668(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+863700+f<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn7749(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7756(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn7785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn7811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn7813(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7844(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[200])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+864932+g<<2)+1360))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7855(m *base.Module, l0 int32) {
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
	if n != k+4251 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+864932+c<<2+1432))) = l0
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
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7844(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+864932+f<<2)+1468))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7892(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[204])))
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
func Fn7930(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn7997(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8029(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[206])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+866500+f<<2)+1036))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[207])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8029(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+866500+g<<2)+1072))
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
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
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
func Fn8091(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn8151(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210])))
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
func Fn8303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn8305(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8338(m *base.Module, l0 int32) {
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
	if n != k+4521 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[211]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+869588+c<<2+2464))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8337(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+869588+g<<2)+2500))
		c = 0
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
func Fn8358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8337(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+869588+g<<2)+2572))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8337(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[217])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+869588+g<<2)+2608))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[218])))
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
func Fn8443(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8447(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn8473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G24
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
	s = m.G23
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
	o = m.G24
	p = *(*int32)(unsafe.Add(a, uint32(o)+48))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return r
i:
	k = 0 - j
	goto j
g:
	u = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	g = u
	goto a
e:
	i = 0 - h
	goto f
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[219])))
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
func Fn8592(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G19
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
	ae = m.G19
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8632(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, e, l, n, o, d, f, p, q, g, c, r, h, s, t int32
	var i, j int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	k = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < e {
		goto b
	}
	l = m.G12
	*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
b:
	n = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	r = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < h {
		goto d
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = h + 1
d:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	return c
a:
	Fn8603(m, b)
	a = m.M
	i = 0
	Fn8603(m, i)
	a = m.M
	j = m.G1
	Fn8637(m, j+77815, 682, j+2181)
	a = m.M
	return i
}
func Fn8633(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, n, o, p, q, c, r, d, s, t, e int32
	var f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[220])))
	j = m.G12
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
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
	Fn8637(m, g+77815, 691, g+2181)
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
func Fn8651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn8653(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8689(m *base.Module, l0 int32) {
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
	if n != k+4701 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[222])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[222]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+873060+c<<2+2808))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8700(m *base.Module, l0 int32) {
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
	if n != k+4705 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[223])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[223]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+873060+c<<2+2880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8688(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[225])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+873060+g<<2)+2916))
		c = 0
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
func Fn8711(m *base.Module, l0 int32) {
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
	if n != k+4709 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[226])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[226]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+873060+c<<2+2952))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8688(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[228])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[228]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+873060+g<<2)+2988))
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
func Fn8723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8688(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+873060+g<<2)+3024))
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
func Fn8727(m *base.Module, l0 int32) {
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
	if n != k+4715 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[231])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[231]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+873060+c<<2+3060))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[232])))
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
func Fn8793(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, d, o, f, p, e, q, r, s, t, u, v, w, x int32
	var c, y, g, h, z, A, B, C, i, j, D, k int32
	l = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[233])))
	if b == 0 {
		goto a
	}
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[235])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	x = m.G0
	c = x - 16
	m.G0 = c
	y = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[234])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	z = m.G1
	A = Fn8800(m, z+873184)
	a = m.M
	if A < h {
		k = h
		goto h
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[234])))
	i = C
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	D = Fn8623(m, i, c+12, -2147483647, j)
	a = m.M
	k = D
h:
	m.G0 = c + 16
	return k
e:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[236])))
	w = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, v)
	a = m.M
	return w
f:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[236])))
	t = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, s, 0)
	a = m.M
	return t
d:
	e = 0
	q = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return q
c:
	f = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return p
b:
	o = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return o
}
func Fn8819(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn8837(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn8904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn8926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn8928(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8953(m *base.Module, l0 int32) {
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
	if n != k+4848 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[237])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[237]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2060))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8960(m *base.Module, l0 int32) {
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
	if n != k+4850 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[238])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[238]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2096))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8959(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+876260+f<<2)+2132))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8971(m *base.Module, l0 int32) {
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
	if n != k+4854 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[241]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2168))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8976(m *base.Module, l0 int32) {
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
	if n != k+4856 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[242]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2204))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8981(m *base.Module, l0 int32) {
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
	if n != k+4858 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[243]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2240))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8986(m *base.Module, l0 int32) {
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
	if n != k+4860 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[244])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[244]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2276))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8991(m *base.Module, l0 int32) {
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
	if n != k+4862 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[245])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[245]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+876260+c<<2+2312))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
func Fn9046(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 38048
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+104700, b)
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
func Fn9096(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G19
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
	ad = m.G19
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[247])))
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
func Fn9251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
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
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn9253(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[248])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[249])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2212))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2248))
		c = 0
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
func Fn9300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[252])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[253])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2284))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[254])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[255])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[255]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+879124+f<<2)+2320))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2428))
		c = 0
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
func Fn9327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[258])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[259])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2464))
		c = 0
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
func Fn9332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[260])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[261])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2500))
		c = 0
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
func Fn9337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[262])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9285(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[263])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[263]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+879124+g<<2)+2536))
		c = 0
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
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+8400)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[264])))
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
