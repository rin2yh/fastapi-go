//go:build !arm64 && !amd64

package p156

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p155"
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
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, T, y, z, p, A, U, B int32
	var C, q, D, E, F, r, G, V, H, I, J, s, W, t, g, K int32
	var d, X, L, u, N, j, O, k, l, n, P, Q, e, R, S int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(uint32(c) >> 8)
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
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[0])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[1])))
	if l4 != 0 {
		goto o
	}
	O = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&1, int32(uint32(c)>>5)&7, h, int32(0), int32(uint32(c)>>13)&1023, N, j, j, I, j, j, l2, l3, l3, X&2047, O, u)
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
func Fn544(m *base.Module) int32 {
	a := m.M
	var v, b, k, c, d, w, x, y, z, A, B, C, D, l, e, E int32
	var F, G, H, I, J, K, L, n, f, N, O, P, Q, R, S, T int32
	var U, o, g, V, W, X, Y, Z, aa, ab, ac, p, q, r, i, s int32
	var j, t, u, h int32
	v = m.G0
	b = v - 32
	m.G0 = b
	k = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		h = k
		goto a
	}
	d = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	l = Fn549(m, b+12, b+16, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = l
	if l == 0 {
		goto b
	}
	e = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	n = Fn549(m, b+8, b+16, J, K, L, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	T = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	U = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	o = Fn549(m, b+4, b+16, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = o
	if o == 0 {
		goto b
	}
	g = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	p = Fn549(m, b, b+16, aa, ab, ac, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 32
	return h
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[25])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[27])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80145
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn619(m, v+80124, 100, v+2155)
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
	z = Fn705(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+80145)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 80145
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
func Fn1080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 77099
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+77072, 1129, w+2244)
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
	t = Fn1081(m, c)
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
	E = Fn1081(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+77099, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 77099
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+58567, 1244, w+2244)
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
	t = Fn1086(m, c)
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
	E = Fn1086(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+58594, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 51405
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+51378, 1342, w+2244)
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
	t = Fn1091(m, c)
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
	E = Fn1091(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+51405, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 51405
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+65582, 1447, w+2244)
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
	t = Fn1096(m, c)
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
	E = Fn1096(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+65609, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 65609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8672
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+8645, 1495, w+2244)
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
	t = Fn1098(m, c)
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
	E = Fn1098(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+8672, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 8672
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 8714
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+8687, 1529, w+2244)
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
	t = Fn1100(m, c)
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
	E = Fn1100(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+8714, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 8714
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53840
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+53813, 1609, w+2244)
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
	t = Fn1104(m, c)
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
	E = Fn1104(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+53840, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53840
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50043
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+50016, 1648, w+2244)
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
	t = Fn1106(m, c)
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
	E = Fn1106(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+50043, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 50043
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61712
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+61685, 1702, w+2244)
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
	t = Fn1109(m, c)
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
	E = Fn1109(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+61712, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 61712
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44671
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+44644, 1745, w+2244)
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
	t = Fn1111(m, c)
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
	E = Fn1111(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+44671, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 44671
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7897
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+7870, 1881, w+2244)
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
	t = Fn1118(m, c)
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
	E = Fn1118(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+7897, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7897
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7941
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+7914, 2034, w+2244)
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
	t = Fn1123(m, c)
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
	E = Fn1123(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+7941, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7941
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 76283
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+76256, 2109, w+2244)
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
	t = Fn1126(m, c)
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
	E = Fn1126(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+76283, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 76283
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 49724
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+49697, 2232, w+2244)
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
	t = Fn1130(m, c)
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
	E = Fn1130(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+49724, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 49724
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41024
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+40997, 2494, w+2244)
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
	t = Fn1141(m, c)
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
	E = Fn1141(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+41024, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 41024
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 19126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+19099, 2635, w+2244)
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
	t = Fn1145(m, c)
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
	E = Fn1145(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+19126, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 19126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44032
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+44005, 2703, w+2244)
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
	t = Fn1148(m, c)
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
	E = Fn1148(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+44032, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 44032
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 43922
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn780(m, w+43895, 2789, w+2244)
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
	t = Fn1151(m, c)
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
	E = Fn1151(m, n)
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
	A = Fn927(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+43922, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 43922
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[29])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[32])))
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
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[32]))))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[30])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn1021(m, C+910028)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[29])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[33])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[34])))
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[36])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 18205
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn1193(m, v+18174, 274, v+2429)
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
	z = Fn1234(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+18205)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 18205
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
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
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[39])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[40])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[41])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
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
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[43])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn1659(m, w+4243, 138, w+2352)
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
	t = Fn1747(m, c)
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
	E = Fn1747(m, n)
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
	A = Fn1705(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+4277, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 4277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn1767(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, d, y, z, A, B, C, D, n, e, E, F, G int32
	var H, I, o, f, J, K, L, N, O, p, g, P, Q, R, S, q int32
	var h, T, U, V, W, X, r, s, t, j, u, k, v, w, i int32
	var Y, Z, aa int64
	x = m.G0
	b = x - 32
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	d = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	n = Fn1774(m, b+16, b+20, B, C, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = n
	if n == 0 {
		goto b
	}
	e = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Y
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	o = Fn1774(m, b+12, b+20, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = o
	if o == 0 {
		goto b
	}
	f = m.G1
	Z = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Z
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	p = Fn1774(m, b+8, b+20, L, N, O, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	aa = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = aa
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	q = Fn1774(m, b+4, b+20, Q, R, S, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = q
	if q == 0 {
		goto b
	}
	h = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[67])))
	r = Fn1774(m, b, b+20, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[68]))) = r
	if r == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		i = 0
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	j = 0
	if t == j {
		w = j
		goto c
	}
	i = j
a:
	m.G0 = b + 32
	return i
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = w
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = l
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = k
		goto a
	}
	w = k
	goto c
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[70])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[71])))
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
func Fn2043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 57456
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn1914(m, v+57418, 332, v+2217)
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
	s = Fn2038(m, l0, c)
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
	D = Fn2038(m, l0, l)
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
	z = Fn2001(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+57456)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 57456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[74])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[75])))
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44096
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn2071(m, v+44083, 59, v+2406)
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
	z = Fn2161(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+44096)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 44096
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
	l = Fn2455(m, b+12, b+16, A, B, C, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))) = l
	if l == 0 {
		goto b
	}
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	n = Fn2455(m, b+8, b+16, I, J, K, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	aa = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	v = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(aa, v)
	ab = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ab, v)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	o = Fn2455(m, b+4, b+16, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97]))) = o
	if o == 0 {
		goto b
	}
	c = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	p = Fn2455(m, b, b+16, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = p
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
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[107])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[108])))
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
func Fn2726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 5762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn2591(m, w+5748, 110, w+2886)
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
	t = Fn2727(m, c)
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
	E = Fn2727(m, n)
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
	A = Fn2694(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+5762, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 5762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[110])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[111])))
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[112])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[113])))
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 21347
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn3061(m, v+21335, 398, v+1860)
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
	z = Fn3150(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+21347)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 21347
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[115])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[116])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[117])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[118])))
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
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[119])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[120])))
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
	p = ay + 49200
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
	h = m.Env.PyObject_CallFunction(m, a8, a6+29040, e)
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
	p = aN + 49200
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
		p = aO + 49237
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
	p = a3 + 49237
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[121])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[122])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[123])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[124])))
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[125])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[126])))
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[127])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[130])))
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
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[130]))))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[128])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn5828(m, C+954348)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[130]))))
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[131])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[132])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[133])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[134])))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[135])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[136])))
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
	m.Env.PyErr_SetString(m, F, D+67988)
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
	l = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[137])))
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
	s = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[137])))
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
	i = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[138])))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[138])))
	e = Z
	goto b
g:
	y = 0
	Fn6696(m, y)
	a = m.M
	z = m.G1
	Fn6255(m, z+81642, c, z+2714)
	a = m.M
	e = y
	goto b
}
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 16192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn6255(m, w+16152, 695, w+2714)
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
	t = Fn6752(m, c)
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
	E = Fn6752(m, n)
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
	A = Fn6687(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+16192, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 16192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[141])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144])))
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
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[143])))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[144]))))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn6831(m, C+959396)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[141])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[144]))))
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[145])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[146])))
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[147])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[148])))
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
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[149])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[150])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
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
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[151])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 75719
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn8159(m, v+75694, 396, v+1010)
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
	s = Fn8413(m, c)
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
	D = Fn8413(m, l)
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
	z = Fn8325(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+75719)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 75719
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[152])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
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
func Fn8520(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn8524(m, S)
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
func Fn8570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[154])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[155])))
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
func Fn8676(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn8677(m, S)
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
func Fn8844(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, w, d, i, x, y, j, z, e, k, A, B, l, C, f, n int32
	var D, E, o, F, g, p, G, H, q, I, h, r, J, K, s, c int32
	var L, t, N, O, u, v int32
	b = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if b == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(w)+8))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		j = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	j = y
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(z)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		l = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	l = B
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(C)+16))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		o = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	E = *(*int32)(unsafe.Add(a, uint32(D)+16))
	o = E
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	F = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	g = *(*int32)(unsafe.Add(a, uint32(F)+20))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		q = g
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	H = *(*int32)(unsafe.Add(a, uint32(G)+20))
	q = H
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	h = *(*int32)(unsafe.Add(a, uint32(I)+24))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		s = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	s = K
f:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	L = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < t {
		goto g
	}
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(N))) = t + 1
g:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = O
	return c
a:
	Fn8804(m, b)
	a = m.M
	u = 0
	Fn8804(m, u)
	a = m.M
	v = m.G1
	Fn8845(m, v+87513, 522, v+1770)
	a = m.M
	return u
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[156])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[157])))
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
func Fn9131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66802
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn8845(m, w+66777, 937, w+1770)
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
	t = Fn9132(m, c)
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
	E = Fn9132(m, n)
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
	A = Fn9006(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+66802, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 66802
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn9389(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn9364(m, S)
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
func Fn9395(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, b, v, h, i, l, w, x, c, e, y, z, A, f, n int32
	var d, B, C, j, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	k = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == k {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 15433
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+106331, b)
	a = m.M
a:
	t = m.G1
	Fn9189(m, t+15415, 355, t+3054)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	B = m.G55
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0
	Fn9224(m, C, j, j)
	a = m.M
	o = m.G1
	Fn9189(m, o+15415, 359, o+3054)
	a = m.M
	if d == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	x = Fn9340(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+15433)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 15433
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+106331, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn9396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, b, v, h, i, l, w, x, c, e, y, z, A, f, n int32
	var d, B, C, j, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	k = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == k {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 40059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+106331, b)
	a = m.M
a:
	t = m.G1
	Fn9189(m, t+40041, 361, t+3054)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	B = m.G55
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0
	Fn9224(m, C, j, j)
	a = m.M
	o = m.G1
	Fn9189(m, o+40041, 365, o+3054)
	a = m.M
	if d == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	x = Fn9340(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+40059)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 40059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+106331, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, u, b, v, h, i, l, w, x, c, e, y, z, A, f, n int32
	var d, B, C, j, o, p, q, g, D, E, F, r, s, t int32
	var G int64
	_, _ = A, F
	k = 0
	u = m.G0
	b = u - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	v = m.G1
	G = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	if l3 == k {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto a
	}
	if h == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	D = m.G16
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, g+106331, b)
	a = m.M
a:
	t = m.G1
	Fn9189(m, t+56295, 373, t+3054)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	B = m.G55
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = 0
	Fn9224(m, C, j, j)
	a = m.M
	o = m.G1
	Fn9189(m, o+56295, 377, o+3054)
	a = m.M
	if d == j {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	d = f
	goto c
e:
	w = m.G1
	x = Fn9340(m, l3, l1+l2<<2, b+64, b+76, l2, h, w+56313)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x < 0 {
		goto h
	}
	if l2 != 0 {
		d = c
		goto c
	}
	if c != 0 {
		d = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 56313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	y = m.G16
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, e+106331, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = l + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn9447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[160])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[161])))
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
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[162])))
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
func Fn9530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[163])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[164])))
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
func Fn9665(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn9633(m, S)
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
func Fn9823(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[165])))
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
func Fn9991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[166])))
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
func Fn10234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[167])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10013(m, w+53321, 1005, w+1036)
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
	t = Fn10235(m, c)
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
	E = Fn10235(m, n)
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
	A = Fn10114(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+53348, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn10459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[168])))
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
func Fn10522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[169])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 78684
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+106331, b)
	a = m.M
a:
	v = m.G1
	Fn10464(m, v+78674, 94, v+3392)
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
	s = Fn10523(m, c)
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
	D = Fn10523(m, l)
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
	z = Fn10514(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+78684)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 78684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	A = m.G16
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+106331, b+32)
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
func Fn10540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[170])))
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
func Fn10599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[171])))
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
func Fn11018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[172])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 48301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10725(m, w+48231, 705, w+3421)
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
	t = Fn11017(m, c)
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
	E = Fn11017(m, n)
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
	A = Fn10914(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+48301, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 48301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn11019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[173])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 43215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn10725(m, w+43145, 708, w+3421)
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
	t = Fn11016(m, l0, c)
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
	E = Fn11016(m, l0, n)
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
	A = Fn10914(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+43215, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 43215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn11081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, t, S, u, p, T, v, w, x, y, z, f, A int32
	var B, q, U, C, r, D, E, g, h, F, G, i, H, I, d, s int32
	var j, k, V, W, J, K, c, X, l, L, N, e, O, P, n int32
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
func Fn11157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[175])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 10864
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 106951
	F = m.G16
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+106331, b)
	a = m.M
a:
	w = m.G1
	Fn11093(m, w+10811, 106, w+1381)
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
	t = Fn11153(m, c)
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
	E = Fn11153(m, l)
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
	A = Fn11139(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+10864, p)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 10864
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 106951
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+106331, b+32)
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
func Fn11650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[176])))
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
func Fn11734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[177])))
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
func Fn11769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[178])))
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
func Fn12251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[179])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[180])))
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
func Fn12326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[181])))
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
func Fn12426(m *base.Module, l0 int32, l1 int32) int32 {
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
	T = Fn12422(m, S)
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
