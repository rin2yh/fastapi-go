//go:build !arm64 && !amd64

package p157

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p156"
	"unsafe"
)

func Fn264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn284(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G26
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn374(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+24 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[0])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 44 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+908404+i<<2+3304))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[1])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80703
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn619(m, v+80682, 100, v+2155)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn727(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn727(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn705(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+80703)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 80703
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[4])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn963(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G26
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn1142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn963(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G27
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G26
	if b == R {
		goto g
	}
	S = m.G14
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G26
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn1168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
	if h != L {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = P
	goto a
b:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[8]))))
	if H&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[6])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn1021(m, C+913292)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[5])))
	if F == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[5])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))))
	if I&2 == 0 {
		goto l
	}
	J = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = J
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	K = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = K
	goto m
d:
	Q = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = Q
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if N&8 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = O
	goto i
}
func Fn1172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return base.B2i32(j < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	T = Fn963(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_le(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		c = h
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto p
q:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G26
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn1173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, d, w, f, g, x, h, i, y, z, A, j, B, k int32
	var l, C, D, n, E, F, o, p, G, q, H, r, I, s, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, b int32
	var t, e, W float64
	_ = S
	u = m.G0
	c = u - 16
	m.G0 = c
	v = m.G5
	if l0 == v {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(f) {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = x * (1 - g&3)
	if h != 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto j
	}
	b = l0
a:
	m.G0 = c + 16
	return b
c:
	W = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	V = m.Env.PyFloat_FromDouble(m, base.F64_sub(e, W))
	a = m.M
	b = V
	goto a
f:
	T = m.G5
	U = m.Env.PyNumber_Subtract(m, T, l1)
	a = m.M
	b = U
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if p == 0 {
		goto b
	}
	G = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if G != q {
		b = q
		goto a
	}
	H = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto b
	}
	I = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	if s != 0 {
		goto b
	}
	J = m.G39
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107322, c)
	a = m.M
	b = 0
	goto a
g:
	D = m.G25
	if d != D {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = base.F64_convert_i32_s(E * (1 - n&3))
	goto c
e:
	B = m.G27
	k = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if l == 0 {
		goto d
	}
	C = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
h:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto l
	}
	b = l0
	goto a
i:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = m.Env.PyLong_FromSsize_t(m, y*(1-f&3)-h)
	a = m.M
	b = z
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	t = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(t, float64(-1)) != 0 {
		e = t
		goto c
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto c
	}
	b = 0
	goto a
}
func Fn1194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, j, k, o, z, A, c, e, B, C, D, f, p int32
	var l, E, g, F, G, H, q, r, s, h, i, t, u, v, w, d int32
	var I int64
	_, _ = D, H
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	v = m.G1
	w = 0
	Fn1193(m, v+w, 57, v+2429)
	a = m.M
	d = w
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn1247(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn1247(m, l)
	a = m.M
	h = E
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	z = m.G1
	A = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+17)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 17
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn1250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn1252(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G26
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn1253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn1252(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G27
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G26
	if b == R {
		goto g
	}
	S = m.G14
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G26
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn1263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn1252(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G26
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18421
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn1193(m, v+18390, 274, v+2429)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn1287(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn1287(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+18421)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 18421
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn1322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn1534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn1542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[16])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn1647(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c + 923404
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = c + 923292
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = c + 923184
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G17
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+77923, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G17
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+77923, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[19]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn1660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn1915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&1023, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn2045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn2026(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G27
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G26
	if b == R {
		goto g
	}
	S = m.G14
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G26
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn2060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn2072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn2071(m, v+44157, 59, v+2406)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn2162(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn2162(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn2161(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+44170)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 44170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn2167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, J, e, l, w, n, x, y int32
	var z, A, f, B, o, p, q, K, L, r, C, N, O, P, Q, g int32
	var D, h, b, R, S, T, U, V, i, E, F, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto i
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_gt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
f:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
b:
	return base.B2i32(0 < h)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto k
	}
	D = g
l:
	h = D
	goto b
m:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = P - Q
	goto d
e:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	O = Fn2173(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G27
	if s != J {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto m
	}
	B = f<<2 + 8
	o = l0 + B
	p = l1 + B
	q = f
p:
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	r = K - L
	if uint32(q) < 2 {
		g = r
		goto d
	}
	C = -4
	if r == 0 {
		o = o + C
		p = p + C
		q = q + -1
		goto p
	}
	g = r
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto q
	}
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	return 1
q:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto r
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto f
r:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) == 0 {
		goto f
	}
	return 1
n:
	w = 3
	n = e & w
	x = l & w
	if !(uint32(n) <= uint32(x)) {
		h = -1
		goto b
	}
	if !(uint32(x) <= uint32(n)) {
		h = 1
		goto b
	}
	y = 3
	z = int32(uint32(e) >> (uint(y) % 32))
	A = (z - int32(uint32(l)>>(uint(y)%32))) * (1 - n)
	if A != 0 {
		h = A
		goto b
	}
	f = z
	goto o
k:
	D = 0 - g
	goto l
j:
	R = m.G26
	if b == R {
		goto g
	}
	S = m.G14
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G26
	i = base.B2i32(b == U)
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = i
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
s:
	V = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = V
	goto t
}
func Fn2267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[38])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2445(m *base.Module) int32 {
	a := m.M
	var w, b, k, d, f, x, y, z, A, B, C, l, e, D, E, F int32
	var G, H, I, J, K, n, g, L, N, O, P, o, c, Q, R, S int32
	var T, U, V, W, X, Y, Z, p, q, r, i, s, j, t, u, h int32
	var aa, v, ab int64
	w = m.G0
	b = w - 48
	m.G0 = b
	k = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		h = k
		goto a
	}
	f = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	l = Fn2455(m, b+12, b+16, A, B, C, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = l
	if l == 0 {
		goto b
	}
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	n = Fn2455(m, b+8, b+16, I, J, K, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	aa = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[55])))
	v = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(aa, v)
	ab = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ab, v)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	o = Fn2455(m, b+4, b+16, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58]))) = o
	if o == 0 {
		goto b
	}
	c = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	p = Fn2455(m, b, b+16, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 48
	return h
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn2451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[67])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[68])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[69])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[70])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn3062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[72])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[73])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 21563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn3061(m, v+21551, 398, v+1860)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn3200(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn3200(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+21563)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 21563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[76])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&127, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn3553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[77])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[78])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(L)%32))&7, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn3812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, X, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 10)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&1024 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[79])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[80])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&63, h, int32(0), int32(uint32(c)>>16)&1023, N, j, j, I, j, j, l2, l3, l3, X&8191, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, c, H, I, n, J, K, L, o, N, g, O, e, p, q, P int32
	var Q, R, r, b, S, T, h, i, s, t, u, v, f, w, d, x int32
	var y, z, A, B, C, D, j, k, U, E, l, F int32
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if H != 0 {
		F = 0
		goto h
	}
	I = m.G5
	if l2 == I {
		goto i
	}
	n = 1188
	if l2 == 0 {
		j = n
		goto b
	}
	J = m.G1
	K = m.G16
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	m.Env.PyErr_SetString(m, L, J+68508)
	a = m.M
	j = n
b:
	k = 0
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == k {
		l = k
		goto c
	}
	E = m.G1
	Fn3992(m)
	a = m.M
	Fn3811(m, E+13842, j, E+1634)
	a = m.M
	l = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn3822(m, l0)
	a = m.M
	F = l
h:
	m.G0 = c + 16
	return F
i:
	o = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, N, g, O)
	a = m.M
	if e == 0 {
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		b = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	b = e
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = m.G32
	if S == T {
		goto k
	}
	f = b
	w = c + 12
	d = 0
	x = -2147483648
l:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	z = Fn3796(m, f, w, x)
	a = m.M
	if d == y {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		goto e
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	if z != 0 {
		l = z
		goto c
	}
f:
	j = 1189
	goto b
j:
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		goto m
	}
	P = m.G20
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_GivenExceptionMatches(m, q, Q)
	a = m.M
	if R == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
m:
	r = Fn3814(m, g)
	a = m.M
	if r == 0 {
		goto f
	}
	b = r
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = t + 1
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	f = h
	w = c + 8
	d = i
	x = 1
	goto l
}
func Fn4103(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+2155 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[83])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 44 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[83]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+942788+i<<2+408))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn4311(m *base.Module) {
	a := m.M
	var aw, e, P, Q, ax, b, ay, az, c, aA, aB, aC, aD, R, aE, S int32
	var q, T, r, s, U, V, t, W, aF, i, X, u, v, Y, aG, Z int32
	var w, f, aH, aI, aJ, n, x, aa, y, ab, aK, ac, z, ad, aL, ae int32
	var j, A, aM, B, aN, aO, aP, d, aQ, aR, aS, aT, af, aU, ag, C int32
	var ah, D, E, ai, aj, F, ak, aV, k, al, G, H, am, aW, an, I int32
	var g, aX, aY, aZ, o, J, ao, K, ap, a0, aq, L, ar, a1, as, l int32
	var N, a2, O, a3, p, a4, a5, a6, a7, a8, h, at, a9, ba, au, av int32
	aw = m.G0
	e = aw - 16
	m.G0 = e
	P = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(P)+88))
	if Q != 0 {
		goto q
	}
	b = 0
r:
	ay = m.G1
	az = m.G15
	c = *(*int32)(unsafe.Add(a, uint32(az)))
	if b != c {
		goto s
	}
	p = ay + 49258
h:
	Fn4304(m, P, e+12, e+8, e+4)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn4151(m, a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn4151(m, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	a6 = m.G1
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, a6+29282, e)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto t
	}
	Fn4151(m, at)
	a = m.M
g:
	m.G0 = e + 16
	return
q:
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	b = ax
	goto r
s:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+84))
	if -1 < aB {
		goto i
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aC&64 == 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if -1 < R {
		goto k
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aE&64 == 0 {
		goto k
	}
	S = 1
	if b == c {
		i = S
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if q == 0 {
		goto u
	}
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= T {
		goto v
	}
	X = 0
w:
	B = X
l:
	aN = m.G1
	if B == 0 {
		goto x
	}
	p = aN + 49258
	goto h
i:
	aM = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	B = aM
	goto l
k:
	if R&67108864 == 0 {
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= u {
		goto y
	}
	A = 0
m:
	B = A
	goto l
a:
	X = i
	goto w
u:
	t = b
z:
	if t == 0 {
		goto A
	}
	W = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if W != c {
		t = W
		goto z
	}
	i = S
	goto a
v:
	r = q + 16
	s = T + -1
B:
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = base.B2i32(U == c)
	if U == c {
		i = V
		goto a
	}
	if s != 0 {
		r = r + 4
		s = s + -1
		goto B
	}
	i = V
	goto a
A:
	aF = m.G23
	i = base.B2i32(c == aF)
	goto a
y:
	v = c + 16
	Y = u
C:
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if b == aG {
		goto D
	}
	Z = Y + -1
	if Z != 0 {
		v = v + 4
		Y = Z
		goto C
	}
	w = 0
E:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+w<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < aI {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aJ&64 == 0 {
		goto b
	}
	n = 1
	if b == f {
		j = n
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if x == 0 {
		goto F
	}
	aa = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if aa < 1 {
		goto b
	}
	y = x + 16
	ab = aa
G:
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if aK == f {
		j = n
		goto c
	}
	ac = ab + -1
	if ac == 0 {
		goto b
	}
	y = y + 4
	ab = ac
	goto G
D:
	A = 1
	goto m
c:
	A = j
	goto m
H:
	j = 0
	goto c
b:
	ae = w + 1
	if ae != u {
		w = ae
		goto E
	}
	goto H
F:
	z = b
I:
	if z == 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(z)+128))
	if ad != f {
		z = ad
		goto I
	}
	j = n
	goto c
J:
	aL = m.G23
	if f == aL {
		j = n
		goto c
	}
	goto b
x:
	aO = m.G1
	aP = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b == d {
		p = aO + 49295
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+84))
	if -1 < aR {
		goto j
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aS&64 == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aT)+84))
	if -1 < af {
		goto n
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aU&64 == 0 {
		goto n
	}
	ag = 1
	if b == d {
		k = ag
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if C == 0 {
		goto K
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if 1 <= ah {
		goto L
	}
	al = 0
M:
	O = al
o:
	a3 = m.G1
	if O == 0 {
		goto g
	}
	p = a3 + 49295
	goto h
j:
	a2 = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	O = a2
	goto o
n:
	if af&67108864 == 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= G {
		goto N
	}
	N = 0
p:
	O = N
	goto o
d:
	al = k
	goto M
K:
	F = b
O:
	if F == 0 {
		goto P
	}
	ak = *(*int32)(unsafe.Add(a, uint32(F)+128))
	if ak != d {
		F = ak
		goto O
	}
	k = ag
	goto d
L:
	D = C + 16
	E = ah + -1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	aj = base.B2i32(ai == d)
	if ai == d {
		k = aj
		goto d
	}
	if E != 0 {
		D = D + 4
		E = E + -1
		goto Q
	}
	k = aj
	goto d
P:
	aV = m.G23
	k = base.B2i32(d == aV)
	goto d
N:
	H = d + 16
	am = G
R:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if b == aW {
		goto S
	}
	an = am + -1
	if an != 0 {
		H = H + 4
		am = an
		goto R
	}
	I = 0
T:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+I<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+84))
	if -1 < aY {
		goto e
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if aZ&64 == 0 {
		goto e
	}
	o = 1
	if b == g {
		l = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if J == 0 {
		goto U
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if ao < 1 {
		goto e
	}
	K = J + 16
	ap = ao
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a0 == g {
		l = o
		goto f
	}
	aq = ap + -1
	if aq == 0 {
		goto e
	}
	K = K + 4
	ap = aq
	goto V
S:
	N = 1
	goto p
f:
	N = l
	goto p
W:
	l = 0
	goto f
e:
	as = I + 1
	if as != G {
		I = as
		goto T
	}
	goto W
U:
	L = b
X:
	if L == 0 {
		goto Y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(L)+128))
	if ar != g {
		L = ar
		goto X
	}
	l = o
	goto f
Y:
	a1 = m.G23
	if g == a1 {
		l = o
		goto f
	}
	goto e
t:
	m.Env.PyException_SetCause(m, h, at)
	a = m.M
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetObject(m, ba, h)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto g
}
func Fn4660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[84])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[85])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(L)%32))&15, h, int32(0), int32(uint32(c)>>13)&1023, O, j, j, I, j, j, l2, l3, l3, Y&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[86])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 6)
	h = w & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&14 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>2)&15, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 6)
	h = w & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&62 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[90])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>2)&15, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>22), P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5849(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[92])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[95])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[94])))
	if h != L {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = P
	goto a
b:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[95]))))
	if H&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[93])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn5828(m, C+957612)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[92])))
	if F == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[95]))))
	if I&2 == 0 {
		goto l
	}
	J = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = J
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	K = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = K
	goto m
d:
	Q = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = Q
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if N&8 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = O
	goto i
}
func Fn5883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, Y, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 8)
	h = w & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&62 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	u = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[97])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>2)&63, h, int32(0), int32(uint32(c)>>14)&1023, O, j, j, J, j, j, l2, l3, l3, Y&4095, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn5982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 9)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&512 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[98])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(L)%32))&63, h, int32(0), int32(uint32(c)>>15)&1023, O, j, j, I, j, j, l2, l3, l3, Y&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 12)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&4096 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 31
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>5)&3, int32(uint32(c)>>7)&L, h, int32(0), int32(uint32(c)>>18)&1023, O, j, j, I, j, j, l2, l3, l3, Y&8191, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn6393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, K, L, N, b int32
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
	b = 0
a:
	return b
}
func Fn6439(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+3424 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[102])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 36 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+962084+i<<2)+uint32(_consts[103]))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, j, C, k, D, E, F, G, l, f, H, n, I, J, b, d int32
	var K, L, N, O, o, p, q, r, P, Q, g, R, s, h, S, t int32
	var T, U, V, W, u, X, i, v, Y, Z, w, x, c, aa, y, z int32
	var e, A int32
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B != 0 {
		A = 0
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G5
	if l2 == C {
		goto f
	}
	k = 151
	if l2 == 0 {
		c = k
		goto a
	}
	D = m.G1
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+68508)
	a = m.M
	c = k
a:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aa != 0 {
		goto g
	}
	e = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	A = e
e:
	return A
f:
	G = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[104])))
	f = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(H)+72))
	if n == 0 {
		goto h
	}
	I = m.T0[n].(func(*base.Module, int32, int32) int32)(m, f, l)
	a = m.M
	b = I
i:
	d = 152
	if b == 0 {
		c = d
		goto a
	}
	K = m.G26
	if b == K {
		goto c
	}
	L = m.G14
	if b == L {
		goto c
	}
	N = m.G5
	if b != N {
		goto j
	}
c:
	O = m.G26
	p = base.B2i32(b == O)
k:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if p == 0 {
		goto l
	}
	P = m.G63
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	g = 0
	Fn6291(m, Q, g, g, g)
	a = m.M
	c = 153
	goto a
h:
	J = m.Env.PyObject_GetAttr(m, f, l)
	a = m.M
	b = J
	goto i
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
	goto a
j:
	o = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if o < 0 {
		goto m
	}
	p = o
	goto k
l:
	R = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[104])))
	h = *(*int32)(unsafe.Add(a, uint32(j)+8))
	S = *(*int32)(unsafe.Add(a, uint32(h)+4))
	t = *(*int32)(unsafe.Add(a, uint32(S)+76))
	if t == 0 {
		goto n
	}
	T = m.G26
	U = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, h, s, T)
	a = m.M
	u = U
o:
	if 0 <= u {
		goto p
	}
	c = 155
	goto a
n:
	V = m.G26
	W = m.Env.PyObject_SetAttr(m, h, s, V)
	a = m.M
	u = W
	goto o
p:
	X = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[105])))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	e = Z
	goto b
g:
	y = 0
	Fn6696(m, y)
	a = m.M
	z = m.G1
	Fn6255(m, z+82200, c, z+2714)
	a = m.M
	e = y
	goto b
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5677
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	w = m.G1
	Fn6255(m, w+5637, 773, w+2714)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn6756(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn6756(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn6687(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+5677, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 5677
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn6834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[107])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	switch i + -128 {
	case 0:
		goto f
	case 1:
		goto b
	case 2:
		goto g
	default:
	}
	if i != 8 {
		goto b
	}
	x = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = x
a:
	m.G0 = c + 16
	return b
c:
	q = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	if h != L {
		goto h
	}
	s = 24
i:
	t = *(*int32)(unsafe.Add(a, uint32(g+s)))
	if t == 0 {
		goto d
	}
	P = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, r, -2147483646, 0)
	a = m.M
	b = P
	goto a
b:
	G = m.G1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[110]))))
	if H&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[108])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn6831(m, C+962660)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[107])))
	if F == 0 {
		goto c
	}
	goto b
g:
	z = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, 1, 0)
	a = m.M
	b = z
	goto a
f:
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, c, 1)
	a = m.M
	b = y
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[107])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[110]))))
	if I&2 == 0 {
		goto l
	}
	J = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, 0)
	a = m.M
	f = J
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = f
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
	goto a
l:
	K = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	f = K
	goto m
d:
	Q = m.Env.PyObject_VectorcallDict(m, g, r, int32(-2147483646), int32(0))
	a = m.M
	b = Q
	goto a
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h)+85)))
	if N&8 == 0 {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(h)+28))
	s = O
	goto i
}
func Fn7147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[111])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[112])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[113])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(L)%32))&7, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn7313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&256 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[114])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[115])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&1, int32(uint32(c)>>5)&7, h, int32(0), int32(uint32(c)>>12)&1023, N, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22), O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn7558(m *base.Module) int32 {
	a := m.M
	var f, d, i, w, P, o, p, q, r, b, x, y, z, A, B, C int32
	var s, Q, t, g, D, e, u, E, v, F, j, G, k, l, n, H int32
	var I, c, J, K, h, R, L, N, O int32
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		return -1
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[125]))) = h
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	O = -1
g:
	return O
e:
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < x {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = y + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < z {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = z + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	B = m.Env.PyDict_SetDefault(m, f, b, b)
	a = m.M
	if B != 0 {
		goto l
	}
	c = 0
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		h = c
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
l:
	C = 0
	if i == C {
		e = C
		goto c
	}
	s = 0
	Q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	t = Q<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		c = s
		goto a
	}
	D = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if D != 0 {
		goto m
	}
	l = g
	n = 0
n:
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		c = n
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	u = 0
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[123])))
	if e != 0 {
		goto o
	}
	F = v
p:
	j = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[124])))
	if i != 0 {
		goto q
	}
	G = v
r:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(1), u, u, int32(4), u, int32(3), F, j, j, B, j, j, P, w, w, int32(1), G, v)
	a = m.M
	if k == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
s:
	if e == 0 {
		c = k
		goto a
	}
	l = e
	n = k
	goto n
m:
	if t == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, D, int32(0), t)
	e = g
	goto c
o:
	F = e
	goto p
q:
	G = i
	goto r
f:
	O = 0
	goto g
}
func Fn7704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 4)
	h = w & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&14 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[127])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>2)&3, h, int32(0), int32(uint32(c)>>8)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>18)&511, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn7831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[128])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[129])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>13)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>23), P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[130])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn8267(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+4652 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[132])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 36 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+980436+i<<2+2688))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn8288(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+4660 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 40 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+980436+i<<2+2832))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 76277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn8164(m, v+76252, 488, v+1010)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn8462(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn8462(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn8358(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+76277)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 76277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn8480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[135])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[136])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn8569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn8573(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G26
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn8601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[137])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 6)
	h = v & 63
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&62 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&64 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[138])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[139])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&L, int32(uint32(c)>>5)&1, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, Y&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn8725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn8726(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G26
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn8895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, X, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	y = T
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	B = U
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	H = V
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	W = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = W<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		e = n
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[140])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[141])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&3, int32(uint32(c)>>6)&1, h, int32(0), int32(uint32(c)>>12)&1023, N, j, j, I, j, j, l2, l3, l3, X&2047, O, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	N = d
	goto n
o:
	O = l4
	goto p
}
func Fn9001(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+5075 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 36 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+986484+i<<2+2868))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn9180(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67279
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	w = m.G1
	Fn8894(m, w+67254, 937, w+1770)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn9181(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn9181(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn9055(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+67279, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 67279
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[144])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>22), P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, j, s, H, k, t, I, u, v, b, J, K, L, N, O, h int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, U, V, g, F, i, c int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	j = 0
	if l0 == l1 {
		c = j
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_lt(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
a:
	return c
b:
	return int32(uint32(i) >> 31)
d:
	if g == 0 {
		c = j
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	F = g
j:
	i = F
	goto b
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	T = Fn9413(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto l
	}
	f = int32(uint32(e) >> 3)
m:
	if f == 0 {
		c = j
		goto a
	}
	if f == 1 {
		goto k
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
n:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto n
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto o
	}
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	return 1
o:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto p
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
q:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto r
	}
	return -1
p:
	if u == 0 {
		return 1
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto q
r:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G26
	h = base.B2i32(b == N)
t:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = h
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
s:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = O
	goto t
l:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		i = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		i = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		i = C
		goto b
	}
	f = B
	goto m
i:
	F = 0 - g
	goto j
}
func Fn9485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[146])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn9496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&L, int32(uint32(c)>>4)&1, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&255, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[149])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 5)
	h = w & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		E = 0
		goto e
	}
	f = l1
	x = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		z = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	q = x + 2
	if w&30 != q {
		f = f + D
		x = q
		i = i + D
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	E = q
e:
	F = E << 2
	G = l1 + F
	r = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	I = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+F))) = I
c:
	J = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if J != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	K = 0
	if l4 == K {
		d = K
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	u = 3
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[151])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(u)%32))&u, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, v)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn9714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_ge(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return int32(uint32(j^-1) >> 31)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	T = Fn9682(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_ge(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		c = v
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		goto c
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		c = h
		goto a
	}
	goto p
q:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G26
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[152])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn9872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[153])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn10040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[154])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn10063(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[156])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21), P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn10283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53409
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	w = m.G1
	Fn10062(m, w+53382, 1005, w+1036)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn10284(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn10284(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn10163(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+53409, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53409
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn10344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[158])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[159])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn10508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[160])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	t = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	u = t
n:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	X = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = X
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = p
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if v != 0 {
		goto s
	}
	w = 6
t:
	if v == -1 {
		goto u
	}
	x = w
v:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	u = -1
	goto n
r:
	y = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, o, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	C = 0
y:
	r = C
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = q
		h = r
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	w = p
	goto t
u:
	x = 5
	goto v
x:
	C = -1
	goto y
}
func Fn10571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, w, b, x, j, k, o, y, z, c, e, A, B, C, f, p int32
	var l, D, g, E, F, G, q, r, s, h, i, t, u, v, d int32
	var H int64
	_, _ = C, G
	n = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	x = m.G1
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 79242
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106922, b)
	a = m.M
a:
	v = m.G1
	Fn10513(m, v+79232, 94, v+3392)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		d = h
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	s = Fn10572(m, c)
	a = m.M
	if c == 0 {
		d = s
		goto b
	}
	h = s
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	D = Fn10572(m, l)
	a = m.M
	h = D
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	y = m.G1
	z = Fn10563(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+79242)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z < 0 {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 79242
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn10589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[162])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	u = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	v = u
n:
	g = u
	h = v
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = W
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		d = p
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if w != 0 {
		goto s
	}
	x = 6
t:
	if w == -1 {
		goto u
	}
	y = x
v:
	switch y {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	v = -1
	goto n
r:
	z = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch z + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	A = 0
	f = m.Env.PyUnicode_Substring(m, o, A, z)
	a = m.M
	if f == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	D = 0
y:
	r = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		g = q
		h = r
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	x = p
	goto t
u:
	y = 5
	goto v
x:
	D = -1
	goto y
}
func Fn10648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[163])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	t = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	u = t
n:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	X = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = X
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = p
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if v != 0 {
		goto s
	}
	w = 6
t:
	if v == -1 {
		goto u
	}
	x = w
v:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	u = -1
	goto n
r:
	y = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, o, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	C = 0
y:
	r = C
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = q
		h = r
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	w = p
	goto t
u:
	x = 5
	goto v
x:
	C = -1
	goto y
}
func Fn10775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 5)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&32 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 1
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[165])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&2047, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn10830(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+6081 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[166])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 44 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+1019876+i<<2+3436))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn10906(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+6109 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[167])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 44 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[167]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+1019876+i<<2+3940))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn11067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, x, b, y, j, k, p, l, z, A, c, e, B, C, D, f int32
	var q, n, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	o = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[168])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == o {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 48359
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	w = m.G1
	Fn10774(m, w+48289, 705, w+3421)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn11066(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn11066(m, n)
	a = m.M
	h = E
	i = n
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	n = f
	goto f
d:
	l = 0
	z = m.G1
	A = Fn10963(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+48359, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < l {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		n = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 48359
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn11130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[169])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	t = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	u = t
n:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	X = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = X
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = p
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if v != 0 {
		goto s
	}
	w = 6
t:
	if v == -1 {
		goto u
	}
	x = w
v:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	u = -1
	goto n
r:
	y = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, o, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	C = 0
y:
	r = C
w:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = q
		h = r
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	w = p
	goto t
u:
	x = 5
	goto v
x:
	C = -1
	goto y
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, j, k, o, z, p, A, c, e, B, C, D, f int32
	var q, l, E, g, F, G, H, r, s, t, h, i, u, v, w, d int32
	var I int64
	_, _ = D, H
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	if l3 == n {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto c
	}
	switch l2 {
	case 0:
		goto d
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11036
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 107542
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106922, b)
	a = m.M
a:
	w = m.G1
	Fn11142(m, w+10983, 106, w+1381)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		d = h
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		d = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = h
	goto b
i:
	t = Fn11202(m, c)
	a = m.M
	if c == 0 {
		d = t
		goto b
	}
	h = t
	i = c
	goto e
j:
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
f:
	E = Fn11202(m, l)
	a = m.M
	h = E
	i = l
	goto e
c:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	l = f
	goto f
d:
	z = m.G1
	p = 0
	A = Fn11188(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+11036, p)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < p {
		goto j
	}
	if l2 != 0 {
		goto i
	}
	if c != 0 {
		l = c
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 11036
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 107542
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106922, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
}
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[171])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn11539(m *base.Module, l0 int32) {
	a := m.M
	var A, B, C, D, E, F, G, b, j, k, c, l, n, d, o, p int32
	var e, q, r, f, s, t, g, u, v, h, w, x, H, y, i, I int32
	var z, J int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+196))
	if B == 0 {
		goto a
	}
	C = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if C != 0 {
		goto a
	}
	D = m.G2
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if F != D+6562 {
		goto a
	}
	G = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if G != 0 {
		goto i
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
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
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto g
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	H = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[172])))
	if 7 < i {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if I != 44 {
		goto j
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[172]))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(z+1026404+i<<2+500))) = l0
	return
i:
	return
j:
	J = *(*int32)(unsafe.Add(a, uint32(y)+160))
	m.T0[J].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto i
}
func Fn11699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[173])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	u = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	v = u
n:
	g = u
	h = v
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = W
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		d = p
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if w != 0 {
		goto s
	}
	x = 6
t:
	if w == -1 {
		goto u
	}
	y = x
v:
	switch y {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	v = -1
	goto n
r:
	z = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch z + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	A = 0
	f = m.Env.PyUnicode_Substring(m, o, A, z)
	a = m.M
	if f == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	D = 0
y:
	r = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		g = q
		h = r
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	x = p
	goto t
u:
	y = 5
	goto v
x:
	D = -1
	goto y
}
func Fn11783(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[174])))
	if l3 != 0 {
		goto j
	}
	o = l0
k:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto l
	}
	u = 0
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S != 0 {
		goto m
	}
	v = u
n:
	g = u
	h = v
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	s = 0
	j = m.Env.PyFrozenDict_New(m, s)
	a = m.M
	if j == s {
		n = d
		goto b
	}
	if l1 == 0 {
		c = s
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(V))) = t
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	c = k
f:
	if d != 0 {
		l = d
		goto o
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, R, j, c, l4)
	a = m.M
	l = W
o:
	if c == 0 {
		e = l
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		e = l
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		n = e
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
p:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		d = p
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		d = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = p
	goto e
a:
	return i
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
l:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		i = b
		goto a
	}
	p = 0
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = m.Env.PyObject_HasAttrWithError(m, b, T)
	a = m.M
	if w != 0 {
		goto s
	}
	x = 6
t:
	if w == -1 {
		goto u
	}
	y = x
v:
	switch y {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto p
	case 5:
		goto g
	case 6:
		goto q
	}
j:
	o = l3
	goto k
m:
	v = -1
	goto n
r:
	z = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch z + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	A = 0
	f = m.Env.PyUnicode_Substring(m, o, A, z)
	a = m.M
	if f == A {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	q = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if q != 0 {
		r = 1
		goto w
	}
	U = m.Env.PyErr_Occurred(m)
	a = m.M
	if U != 0 {
		goto x
	}
	D = 0
y:
	r = D
w:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		g = q
		h = r
		goto d
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = q
	h = r
	goto d
s:
	x = p
	goto t
u:
	y = 5
	goto v
x:
	D = -1
	goto y
}
func Fn11818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[175])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[176])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[177])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&4095, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
func Fn12300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 7)
	h = v & 15
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	y = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	B = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&14 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&128 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	H = W
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		goto d
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	if T != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < Q {
		e = n
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = R
	if R != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[178])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&1, int32(uint32(c)>>(uint(L)%32))&15, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&511, P, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn12375(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[180])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	s = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	t = s
l:
	g = s
	h = t
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	W = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = W
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		d = o
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if u != 0 {
		goto q
	}
	v = 6
r:
	if u == -1 {
		goto s
	}
	w = v
t:
	switch w {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	t = -1
	goto l
p:
	x = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch x + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	y = 0
	f = m.Env.PyUnicode_Substring(m, l0, y, x)
	a = m.M
	if f == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto i
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	B = 0
w:
	q = B
u:
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		g = p
		h = q
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = D
	if D != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	v = o
	goto r
s:
	w = 5
	goto t
v:
	B = -1
	goto w
}
func Fn12475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, s, H, k, t, I, u, v, b, J, K, L, N, O, i int32
	var w, x, P, e, l, y, n, z, A, B, C, f, D, o, p, q int32
	var Q, R, r, E, S, T, c, U, V, g, F, j int32
	var d float64
	G = m.G5
	if l1 == G {
		goto e
	}
	h = 1
	if l0 == l1 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G25
	if s != H {
		goto g
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(k) {
		goto h
	}
	t = 1
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_le(d, base.F64_convert_i32_s(I*(t-k&3))) != 0 {
		c = t
		goto a
	}
c:
	return 0
b:
	return base.B2i32(j < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = U - V
	goto d
a:
	return c
e:
	S = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	T = Fn12471(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G27
	if s != P {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != l {
		goto k
	}
	f = int32(uint32(e) >> 3)
l:
	if f == 0 {
		c = h
		goto a
	}
	if f == 1 {
		goto j
	}
	D = f<<2 + 8
	o = l0 + D
	p = l1 + D
	q = f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(o)))
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	r = Q - R
	if uint32(q) < 2 {
		g = r
		goto d
	}
	E = -4
	if r == 0 {
		o = o + E
		p = p + E
		q = q + -1
		goto m
	}
	g = r
	goto d
h:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto n
	}
	if base.F64_le(d, float64(0)) == 0 {
		goto c
	}
	c = h
	goto a
n:
	u = k & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto o
	}
	v = 1
	if uint32(v) < uint32(u) {
		goto c
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = v
		goto a
	}
p:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto q
	}
	return -1
o:
	if u == 0 {
		c = h
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto p
q:
	J = m.G26
	if b == J {
		goto f
	}
	K = m.G14
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G26
	i = base.B2i32(b == N)
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		c = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return i
r:
	O = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	i = O
	goto s
k:
	y = 3
	n = e & y
	z = l & y
	if !(uint32(n) <= uint32(z)) {
		j = -1
		goto b
	}
	if !(uint32(z) <= uint32(n)) {
		j = 1
		goto b
	}
	A = 3
	B = int32(uint32(e) >> (uint(A) % 32))
	C = (B - int32(uint32(l)>>(uint(A)%32))) * (1 - n)
	if C != 0 {
		j = C
		goto b
	}
	f = B
	goto l
i:
	if e&2 != 0 {
		goto t
	}
	F = g
u:
	j = F
	goto b
t:
	F = 0 - g
	goto u
}
func Fn12498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto j
	}
	t = 0
	R = m.Env.PyErr_Occurred(m)
	a = m.M
	if R != 0 {
		goto k
	}
	u = t
l:
	g = t
	h = u
d:
	if h == 1 {
		n = g
		goto b
	}
	if h == -1 {
		i = 0
		goto a
	}
	d = g
e:
	r = 0
	j = m.Env.PyFrozenDict_New(m, r)
	a = m.M
	if j == r {
		n = d
		goto b
	}
	if l1 == 0 {
		c = r
		goto f
	}
	k = m.Env.PyList_New(m, l2)
	a = m.M
	if k == 0 {
		e = d
		goto c
	}
	if l2 == 0 {
		c = k
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(U))) = s
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		c = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	c = k
f:
	if d != 0 {
		l = d
		goto m
	}
	V = m.Env.PyImport_ImportModuleLevelObject(m, l0, Q, j, c, int32(0))
	a = m.M
	l = V
m:
	if c == 0 {
		e = l
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = l
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = l
c:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		n = e
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = O
	if O != 0 {
		n = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = e
b:
	return n
n:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		d = o
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		d = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto e
a:
	return i
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	i = 0
	goto a
j:
	if l1 == 0 {
		goto p
	}
	if l2 == 0 {
		i = b
		goto a
	}
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.Env.PyObject_HasAttrWithError(m, b, S)
	a = m.M
	if v != 0 {
		goto q
	}
	w = 6
r:
	if v == -1 {
		goto s
	}
	x = w
t:
	switch x {
	default:
		i = b
		goto a
	case 1, 2, 3, 4:
		goto n
	case 5:
		goto g
	case 6:
		goto o
	}
k:
	u = -1
	goto l
p:
	y = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch y + 2 {
	case 0:
		goto g
	case 1:
		i = b
		goto a
	default:
	}
	z = 0
	f = m.Env.PyUnicode_Substring(m, l0, z, y)
	a = m.M
	if f == z {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	p = m.Env.PyImport_GetModule(m, f)
	a = m.M
	if p != 0 {
		q = 1
		goto u
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T != 0 {
		goto v
	}
	C = 0
w:
	q = C
u:
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		g = p
		h = q
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		g = p
		h = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = p
	h = q
	goto d
q:
	w = o
	goto r
s:
	x = 5
	goto t
v:
	C = -1
	goto w
}
func Fn12509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, L, N, O, u, P, j, Q, k, l, n, R, S, e, T, U int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 4)
	h = v & 31
	b = m.Env.PyTuple_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	if h == 0 {
		goto c
	}
	if h == 1 {
		D = 0
		goto e
	}
	f = l1
	w = 0
	i = b + 20
f:
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		y = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	y = V
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = y
	z = f + 4
	p = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		B = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = A + 1
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	B = W
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	C = 8
	q = w + 2
	if v&30 != q {
		f = f + C
		w = q
		i = i + C
		goto f
	}
	if c&16 == 0 {
		goto c
	}
	D = q
e:
	E = D << 2
	F = l1 + E
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	H = X
i:
	*(*int32)(unsafe.Add(a, uint32(b+16+E))) = H
c:
	I = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if I != 0 {
		goto j
	}
	e = 0
a:
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto d
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return e
j:
	J = 0
	if l4 == J {
		d = J
		goto b
	}
	s = 0
	Y = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	t = Y<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, s, t)
	a = m.M
	if g == s {
		e = s
		goto a
	}
	K = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if K != 0 {
		goto k
	}
	l = g
	n = 0
l:
	R = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < R {
		e = n
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = S
	if S != 0 {
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	e = n
	goto a
b:
	L = 3
	N = 1
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[182])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[183])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>9)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&127, Q, u)
	a = m.M
	if k == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
q:
	if d == 0 {
		e = k
		goto a
	}
	l = d
	n = k
	goto l
k:
	if t == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, K, int32(0), t)
	d = g
	goto b
m:
	P = d
	goto n
o:
	Q = l4
	goto p
}
