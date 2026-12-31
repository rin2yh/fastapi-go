//go:build !arm64 && !amd64

package p172

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p171"
	"unsafe"
)

func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, k, b, l, d, e, n, o, p, q, r, s, t, u, v, f int32
	var w, g, h, x int32
	var y, z, i, j int64
	var A float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G27
	if c != k {
		s = m.G25
		if c != s {
			u = m.G29
			v = m.G30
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
			o = m.G27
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
func Fn275(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn333(m *base.Module, l0 int32) {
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
	if n != k+8 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+908404+c<<2+3016))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn363(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+908404+g<<2)+3196))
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
func Fn378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn327(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+908404+g<<2)+3304))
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
func Fn405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn439(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, e, f, g, q, r, s, t, u, v, h, i, c, j int32
	var w int32
	var x, y, k, d, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G27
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
	r = m.G27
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
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[6])))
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
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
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
func Fn728(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn739(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn921(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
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
func Fn962(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn1041(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1066(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn1229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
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
func Fn1268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, e, f, g, p, q, r, s, t, u, h, i, c, j int32
	var v int32
	var w, x, k, d, l int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = m.G27
	if n != o {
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
	j = base.I32_div_s(c, int32(100))
	v = m.Env.PyLong_FromLong(m, (j*-100+c)>>31+j)
	a = m.M
	return v
a:
	return h
b:
	u = m.Env.PyNumber_FloorDivide(m, l0, l1)
	a = m.M
	h = u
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
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	k = w<<30 | x
	if f != 0 {
		goto h
	}
	d = k
i:
	l = base.I64_div_s(d, int64(100))
	p = m.Env.PyLong_FromLongLong(m, (l*-100+d)>>63+l)
	a = m.M
	return p
g:
	q = m.G27
	r = *(*int32)(unsafe.Add(a, uint32(q)+48))
	s = *(*int32)(unsafe.Add(a, uint32(r)+116))
	t = m.T0[s].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return t
h:
	d = 0 - k
	goto i
e:
	c = 0 - i
	goto f
}
func Fn1270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, b, c, d, e, r, s, t, u, v, w, f, g, h, i int32
	var j, x int32
	var y, z, k, l, n, o int64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = m.G27
	if p != q {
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
	i = 100
	j = base.I32_rem_s(h, i)
	x = m.Env.PyLong_FromLong(m, j>>31&i+j)
	a = m.M
	return x
a:
	return f
b:
	w = m.Env.PyNumber_Remainder(m, l0, l1)
	a = m.M
	f = w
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
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	z = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	k = y<<30 | z
	if d != 0 {
		goto h
	}
	l = k
i:
	n = 100
	o = base.I64_rem_s(l, n)
	r = m.Env.PyLong_FromLongLong(m, o>>63&n+o)
	a = m.M
	return r
g:
	s = m.G27
	t = *(*int32)(unsafe.Add(a, uint32(s)+48))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return v
h:
	l = 0 - k
	goto i
e:
	h = 0 - g
	goto f
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn1376(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[11])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+919716+g<<2)+980))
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
func Fn1403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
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
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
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
func Fn1511(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn1583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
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
func Fn1605(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1668(m *base.Module, l0 int32) {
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
	if n != k+795 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+922500+c<<2+1004))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn1700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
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
func Fn1724(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn1750(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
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
func Fn1822(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[18])))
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
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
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
func Fn2025(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn2028(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2040(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn2112(m *base.Module, l0 int32) {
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
	if n != k+1006 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+925796+c<<2+1384))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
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
func Fn2174(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn2175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G27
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
	v = m.Env.PyLong_FromLong(m, i+4)
	a = m.M
	return v
a:
	return g
b:
	s = m.G25
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(4), y))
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
	n = m.Env.PyLong_FromLongLong(m, k+4)
	a = m.M
	return n
h:
	o = m.G27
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
func Fn2205(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2314(m, l0, l1, l2, l3)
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
		b = *(*int32)(unsafe.Add(a, uint32(f+927364+g<<2)+1704))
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
func Fn2351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[24])))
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
func Fn2402(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2539(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[25])))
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
func Fn2652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2642(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929780+g<<2)+2520))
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
func Fn2657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2642(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929780+g<<2)+2556))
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
func Fn2658(m *base.Module, l0 int32) {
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
	if n != k+1301 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[30])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+929780+c<<2+2592))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2740(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn2797(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn2815(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48706
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+107447, b)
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
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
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
func Fn2966(m *base.Module, l0 int32) {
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
	if n != k+1491 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[33])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+933028+c<<2+708))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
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
func Fn3048(m *base.Module) int32 {
	a := m.M
	var j, c, f, k, g, l, h, i, n, o, p, q, r, b, d, e int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, g, c+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[37]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[38]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[41]))) = b + 935092
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[42]))) = b + 934904
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[43]))) = b + 934776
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
			p = m.G17
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+77923, c)
			a = m.M
			e = i
		}
	}
	m.G0 = c + 16
	return e
}
func Fn3145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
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
func Fn3151(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn3251(m, l0, s, l3, k)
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
func Fn3299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3294(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[46])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+935668+g<<2)+636))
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
func Fn3336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[47])))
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
func Fn3367(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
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
func Fn3505(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3603(m *base.Module, l0 int32) {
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
	if n != k+1839 {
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
	*(*int32)(unsafe.Add(a, uint32(g+937652+c<<2+1820))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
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
func Fn3695(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48706
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+107447, b)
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
func Fn3758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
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
func Fn3828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn3830(m, l0, s, l3, k)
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
func Fn3880(m *base.Module, l0 int32) {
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
	if n != k+1990 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[52])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+940020+c<<2+2312))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3896(m *base.Module, l0 int32) {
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
	if n != k+1996 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+940020+c<<2+2420))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3929(m *base.Module, l0 int32) {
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
	if n != k+2008 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+940020+c<<2+2636))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn3967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[55])))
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
func Fn4068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn4070(m, l0, s, l3, k)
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
func Fn4096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G16
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+79323)
	a = m.M
	return 0
}
func Fn4106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4107(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942788+g<<2)+408))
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
func Fn4134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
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
func Fn4185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn4187(m, l0, s, l3, k)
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
func Fn4231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn4228(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+943284+e<<2+1036)))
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn4259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4254(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+943284+g<<2)+608))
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
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn4313(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn4362(m, l0, s, l3, k)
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
func Fn4413(m *base.Module, l0 int32) {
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
	if n != k+2329 {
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
	*(*int32)(unsafe.Add(a, uint32(g+944676+c<<2+836))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn4540(m *base.Module, l0 int32) {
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
	if n != k+2416 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+945604+c<<2+880))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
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
func Fn4677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn4679(m, l0, s, l3, k)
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
func Fn4725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn4722(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+946612+e<<2)+uint32(_consts[70])))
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
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+946612+g<<2)+3608))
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
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[74])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+946612+g<<2)+3716))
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
func Fn4780(m *base.Module, l0 int32) {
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
	if n != k+2508 {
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
	*(*int32)(unsafe.Add(a, uint32(g+946612+c<<2+3752))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4796(m *base.Module, l0 int32) {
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
	if n != k+2514 {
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
	*(*int32)(unsafe.Add(a, uint32(g+946612+c<<2+3860))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4812(m *base.Module, l0 int32) {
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
	if n != k+2520 {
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
	*(*int32)(unsafe.Add(a, uint32(g+946612+c<<2+3968))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn4832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+946612+g<<2)+4076))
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
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+946612+g<<2)+uint32(_consts[82])))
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
func Fn4842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4749(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+946612+g<<2)+uint32(_consts[85])))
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
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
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
func Fn4921(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4981(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn4982(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn5080(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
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
func Fn5188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn5190(m, l0, s, l3, k)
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
func Fn5268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[88])))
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
func Fn5342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[89])))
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
func Fn5406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn5408(m, l0, s, l3, k)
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
func Fn5446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5447(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+954180+g<<2)+352))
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
func Fn5474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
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
func Fn5559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn5609(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5649(m *base.Module, l0 int32) {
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
	if n != k+3068 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+955812+c<<2+1572))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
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
func Fn5762(m *base.Module, l0 int32) {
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
	if n != k+3126 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[96])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+957476+c<<2+1868))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5775(m *base.Module, l0 int32) {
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
	if n != k+3130 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+957476+c<<2+1940))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98])))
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
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[99])))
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
func Fn6033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[100])))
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
func Fn6113(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[101])))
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
func Fn6275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn6277(m, l0, s, l3, k)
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
func Fn6360(m *base.Module, l0 int32) {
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
	if n != k+3394 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[103]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6365(m *base.Module, l0 int32) {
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
	if n != k+3396 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[104])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[105]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6381(m *base.Module, l0 int32) {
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
	if n != k+3402 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[107]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6397(m *base.Module, l0 int32) {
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
	if n != k+3408 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[108])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[109]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6407(m *base.Module, l0 int32) {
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
	if n != k+3412 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[111]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6424(m *base.Module, l0 int32) {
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
	if n != k+3418 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[112])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+962084+c<<2)+uint32(_consts[113]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn6440(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn6464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[116])))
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
func Fn6500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[118])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[119])))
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
func Fn6505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[122])))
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
func Fn6515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[125])))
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
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[128])))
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
func Fn6535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[130])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[131])))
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
func Fn6545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[134])))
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
func Fn6570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[137])))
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
func Fn6590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[140])))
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
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6347(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+962084+g<<2)+uint32(_consts[143])))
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
func Fn6677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[144])))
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
func Fn6732(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6751(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn6757(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48706
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+107447, b)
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
func Fn6779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, c, o, f, g, p, q, r, b, s, t, d, h, i, j, k int32
	var l, e int32
	_ = r
	n = m.G0
	c = n - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto b
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 81166
	p = m.G17
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_Format(m, q, g+67918, c)
	a = m.M
c:
	j = 0
d:
	Fn6160(m, j)
	a = m.M
	k = 0
	Fn6160(m, k)
	a = m.M
	l = m.G1
	Fn6255(m, l+51671, 735, l+2714)
	a = m.M
	e = k
a:
	m.G0 = c + 16
	return e
b:
	b = Fn6767(m, f, l1)
	a = m.M
	if b == 0 {
		goto c
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[145])))
	d = m.Env.PyNumber_Add(m, b, t)
	a = m.M
	if d == 0 {
		j = b
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		e = d
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = d
	goto a
}
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn7028(m, l0, s, l3, k)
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
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn7173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn7175(m, l0, s, l3, k)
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
func Fn7219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7214(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+972644+g<<2)+796))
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
func Fn7256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn7281(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn7329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn7331(m, l0, s, l3, k)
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
func Fn7413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[150])))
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
func Fn7474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn7476(m, l0, s, l3, k)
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
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[151])))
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
func Fn7594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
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
func Fn7660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn7775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn7796(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn7799(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn7851(m, l0, s, l3, k)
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
func Fn7888(m *base.Module, l0 int32) {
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
	if n != k+4469 {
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
	*(*int32)(unsafe.Add(a, uint32(g+977364+c<<2+1768))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn7952(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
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
func Fn7967(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn7982(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[157])))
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
func Fn8181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		e = Fn8183(m, l0, s, l3, k)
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
func Fn8246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8226(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+980436+g<<2)+2508))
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
func Fn8257(m *base.Module, l0 int32) {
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
	if n != k+4648 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+980436+c<<2+2616))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn8277(m *base.Module, l0 int32) {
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
	if n != k+4656 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+980436+c<<2+2760))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn8226(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+980436+g<<2)+2796))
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
func Fn8310(m *base.Module, l0 int32) {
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
	if n != k+4668 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+980436+c<<2+2976))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8316(m *base.Module, l0 int32) {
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
	if n != k+4670 {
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
	*(*int32)(unsafe.Add(a, uint32(g+980436+c<<2+3012))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8353(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[166])))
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
func Fn8366(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn8367(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = m.G27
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
	i = h
f:
	v = m.Env.PyLong_FromLong(m, i+9)
	a = m.M
	return v
a:
	return g
b:
	s = m.G25
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_add(y, float64(9)))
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
	k = j
j:
	n = m.Env.PyLong_FromLongLong(m, k+9)
	a = m.M
	return n
h:
	o = m.G27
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
func Fn8399(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn8454(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48706
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+107447, b)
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
func Fn8550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[167])))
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
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[168])))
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
func Fn8731(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8786(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn8880(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn8853(m, b)
	a = m.M
	k = 0
	Fn8853(m, k)
	a = m.M
	l = m.G1
	Fn8894(m, l+88104, 35, l+1770)
	a = m.M
	return k
}
func Fn8881(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn8853(m, b)
	a = m.M
	k = 0
	Fn8853(m, k)
	a = m.M
	l = m.G1
	Fn8894(m, l+88104, 65, l+1770)
	a = m.M
	return k
}
func Fn8901(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8955(m *base.Module, l0 int32) {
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
	if n != k+5059 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+986484+c<<2+2580))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8966(m *base.Module, l0 int32) {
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
	if n != k+5063 {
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
	*(*int32)(unsafe.Add(a, uint32(g+986484+c<<2+2652))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn8984(m *base.Module, l0 int32) {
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
	if n != k+5069 {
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
	*(*int32)(unsafe.Add(a, uint32(g+986484+c<<2+2760))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn9018(m *base.Module, l0 int32) {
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
	if n != k+5081 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+986484+c<<2+2976))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[173])))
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
func Fn9114(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, f, o, p, q, g, h, c, i, e, j, k, l, n, b int32
	if l2 == 0 {
		goto b
	}
	d = 0
	f = m.Env.PyDict_Size(m, l2)
	a = m.M
	if f < d {
		b = d
		goto a
	}
	if f == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if p&4 != 0 {
		goto d
	}
	q = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if q == 0 {
		b = d
		goto a
	}
d:
	g = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if g == 0 {
		b = d
		goto a
	}
	c = g
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
f:
	e = Fn9151(m, l0, l1, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
c:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
a:
	return b
b:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		c = h
		goto e
	}
	b = 0
	goto a
}
func Fn9308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 64 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989572+g<<2)+1664))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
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
func Fn9331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9288(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989572+g<<2)+1808))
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
func Fn9384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[178])))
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
func Fn9398(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9502(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[179])))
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
func Fn9542(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn9576(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn9584(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn9684(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn9747(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9798(m *base.Module, l0 int32) {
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
	if n != k+5555 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[181])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[181]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+993124+c<<2+884))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn9830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn9913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn10006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn10073(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn10200(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn10252(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn10427(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn10521(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn10630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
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
func Fn10655(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 0
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
func Fn10667(m *base.Module, l0 int32, l1 int32) int32 {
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
	Y = m.G23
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
	ae = m.G23
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189])))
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
func Fn10831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn10834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn10824(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019876+g<<2)+3436))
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
func Fn10835(m *base.Module, l0 int32) {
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
	if n != k+6083 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1019876+c<<2+3472))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10846(m *base.Module, l0 int32) {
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
	if n != k+6087 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[193])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019876+c<<2+3544))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10857(m *base.Module, l0 int32) {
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
	if n != k+6091 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[194])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019876+c<<2+3616))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10873(m *base.Module, l0 int32) {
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
	if n != k+6097 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1019876+c<<2+3724))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn10910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn10824(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1019876+g<<2)+3940))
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
func Fn10916(m *base.Module, l0 int32) {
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
	if n != k+6113 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[198])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1019876+c<<2+4012))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn10958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn11011(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11151(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[200])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024068+c<<2+680))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[201])))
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
func Fn11244(m *base.Module, l0 int32) {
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
	if n != k+6404 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1024836+c<<2+364))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[203])))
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
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn11416(m *base.Module, l0 int32) {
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
	if n != k+6503 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1025812+c<<2+480))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11422(m *base.Module, l0 int32) {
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
	if n != k+6505 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[206]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1025812+c<<2+516))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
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
func Fn11540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	b = 0
a:
	return b
}
func Fn11543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11538(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1026404+g<<2)+500))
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
func Fn11580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn11598(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn11744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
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
func Fn11829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, k, b, l, d, e, n, o, p, q, r, s, t, u, v, f int32
	var w, g, h, x int32
	var y, z, i, j int64
	var A float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G27
	if c != k {
		s = m.G25
		if c != s {
			u = m.G29
			v = m.G30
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
			o = m.G27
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
func Fn11889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11879(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1028228+g<<2)+3892))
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
func Fn11909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11879(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1028228+g<<2)+4036))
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
func Fn11910(m *base.Module, l0 int32) {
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
	if n != k+6745 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2+4072))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11926(m *base.Module, l0 int32) {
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
	if n != k+6751 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2)+uint32(_consts[219]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11942(m *base.Module, l0 int32) {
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
	if n != k+6757 {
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
	c = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[220])))
	if 7 < c {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if q != 12 {
		goto d
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2)+uint32(_consts[221]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11948(m *base.Module, l0 int32) {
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
	if n != k+6759 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2)+uint32(_consts[223]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11959(m *base.Module, l0 int32) {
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
	if n != k+6763 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2)+uint32(_consts[225]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn11975(m *base.Module, l0 int32) {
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
	if n != k+6769 {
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
	*(*int32)(unsafe.Add(a, uint32(g+1028228+c<<2)+uint32(_consts[227]))) = l0
	return
c:
	return
d:
	r = *(*int32)(unsafe.Add(a, uint32(f)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn12012(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[228])))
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
func Fn12029(m *base.Module, l0 int32, l1 int32) int32 {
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
	X = m.G23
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
	ad = m.G23
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, e, f, g, q, r, s, t, u, v, h, i, c, j int32
	var w int32
	var x, y, k, d, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G27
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
	r = m.G27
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
func Fn12147(m *base.Module, l0 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 9619
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	s = m.G16
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = m.Env.PyErr_Format(m, t, j+29021, c)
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
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, k, v, c, e, l, n, o, p, q, b, r, f, g, h int32
	var w, x, i, s, d, y, z, j int32
	t = m.G5
	if l0 != t {
		goto d
	}
	u = m.G5
	if l1 == u {
		goto b
	}
	return 1
c:
	return base.B2i32(j != 0)
e:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = y - z
	goto c
a:
	return d
b:
	d = 0
	goto a
d:
	k = 1
	v = m.G5
	if l1 == v {
		d = k
		goto a
	}
	if l0 == l1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto f
	}
	b = int32(uint32(c) >> 3)
g:
	if b == 0 {
		goto b
	}
	if b == 1 {
		goto e
	}
	r = b<<2 + 8
	f = l0 + r
	g = l1 + r
	h = b
h:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	i = w - x
	if uint32(h) < 2 {
		j = i
		goto c
	}
	s = -4
	if i == 0 {
		f = f + s
		g = g + s
		h = h + -1
		goto h
	}
	j = i
	goto c
f:
	l = 3
	n = c & l
	if n != e&l {
		d = k
		goto a
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto g
}
func Fn12290(m *base.Module) int32 {
	a := m.M
	var j, b, d, e, f, k, g, c, l, n, o, p, q, r, s, h int32
	var i int32
	var t int64
	j = m.G0
	b = j - 32
	m.G0 = b
	d = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	e = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[230]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[232]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	h = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = h
	if h != 0 {
		i = 0
		goto b
	}
a:
	i = -1
b:
	m.G0 = b + 32
	return i
}
func Fn12334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
func Fn12340(m *base.Module, l0 int32, l1 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48706
	r = m.G16
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+107447, b)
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
func Fn12395(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, d, f, o, p, g, q, e, h, r, s, i, c, t, j int32
	var u, v, k, l int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	t = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto d
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = j + 1
d:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = v
	return c
a:
	Fn12366(m, b)
	a = m.M
	k = 0
	Fn12366(m, k)
	a = m.M
	l = m.G1
	Fn12379(m, l+88276, 221, l+2383)
	a = m.M
	return k
}
func Fn12450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[242])))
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
func Fn12523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12524(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+1034404+g<<2)+472))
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
func Fn12551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = m.G16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	m.Env.PyErr_SetString(m, r, p+14185)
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
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[245])))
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
func Fn12571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, b, d, e, f, n, o, p, q, r, s, t, u, g, h int32
	var i, v int32
	var w, x, j, k int64
	var y float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G27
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
	v = m.Env.PyLong_FromLong(m, i+l2)
	a = m.M
	return v
a:
	return g
b:
	s = m.G25
	if c != s {
		goto g
	}
	y = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyFloat_FromDouble(m, base.F64_add(y, base.F64_convert_i32_u(l2)))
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
	n = m.Env.PyLong_FromLongLong(m, k+base.I64_extend_i32_u(l2))
	a = m.M
	return n
h:
	o = m.G27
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
func Fn12573(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = m.G25
	if c == i {
		goto a
	}
	j = m.G27
	if c != j {
		goto f
	}
	if l0 != l1 {
		goto a
	}
	return 1
f:
	k = m.G33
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
	n = m.G26
	if a == n {
		goto b
	}
	o = m.G14
	if a == o {
		goto b
	}
	p = m.G5
	if a != p {
		goto g
	}
b:
	q = m.G26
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
