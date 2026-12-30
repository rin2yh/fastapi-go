//go:build !arm64 && !amd64

package p138

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p137"
	"unsafe"
)

func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&1, int32(uint32(c)>>5)&3, h, int32(0), int32(uint32(c)>>12)&1023, N, j, j, I, j, j, l2, l3, l3, X&8191, O, u)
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
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn465(m, a+76, l0, l1, l2)
	return b
}
func Fn1376(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, U, y, z, p, A, V, B int32
	var C, q, D, E, F, r, G, W, H, I, J, s, X, t, g, K int32
	var d, Y, L, N, u, O, j, P, k, l, n, Q, R, e, S, T int32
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
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[2])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[3])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>12)&1023, O, j, j, I, j, j, l2, l3, l3, Y&2047, P, u)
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
func Fn1628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, v, h, b, f, w, i, o, x, V, y, z, p, A, W, B int32
	var C, q, D, E, F, r, G, X, H, I, J, s, Y, t, g, K int32
	var d, Z, L, N, O, u, P, j, Q, k, l, n, R, S, e, T int32
	var U int32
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
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+4)))
	L = 7
	N = 3
	O = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[5])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>(uint(N)%32))&N, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>13)&1023, P, j, j, I, j, j, l2, l3, l3, Z&1023, Q, u)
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
func Fn1682(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, G, j, k, c, l, n, H, o, p, d, q, r, I int32
	var s, t, e, u, v, J, w, x, f, y, z, K, A, B, g, C int32
	var D, L, E, F int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		G = m.G5
		*(*int32)(unsafe.Add(a, uint32(G))) = i + 1
	}
	if b == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
	} else {
		H = m.G5
		*(*int32)(unsafe.Add(a, uint32(H))) = n + 1
	}
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
	} else {
		I = m.G5
		*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
	}
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = u
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
	} else {
		J = m.G5
		*(*int32)(unsafe.Add(a, uint32(J))) = v + 1
	}
	if e == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
	} else {
		K = m.G5
		*(*int32)(unsafe.Add(a, uint32(K))) = z + 1
	}
	if f == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = C
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
	} else {
		L = m.G5
		*(*int32)(unsafe.Add(a, uint32(L))) = D + 1
	}
	if g == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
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
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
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
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, Y, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 9)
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
	if c&512 == 0 {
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
	u = 15
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&u, int32(uint32(c)>>4)&1, int32(uint32(c)>>5)&u, h, int32(0), int32(uint32(c)>>(uint(u)%32))&1023, O, j, j, J, j, j, l2, l3, l3, Y&4095, P, v)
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
func Fn2171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2408(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn2269(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn2495(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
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
func Fn2554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 75619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn2500(m, v+75580, 30, v+1554)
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
	s = Fn2549(m, c)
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
	D = Fn2549(m, l)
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
	z = Fn2540(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+75619)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 75619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[13])))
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
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&511, P, u)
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
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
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
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[17])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[18])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&127, Q, u)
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
func Fn2836(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn2837(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn2868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, p, y, U, z, A, q, B, V, C int32
	var D, r, E, F, G, s, H, W, I, J, K, t, X, u, g, L int32
	var d, j, N, v, O, k, P, l, n, o, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 3)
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
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		z = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	z = U
g:
	*(*int32)(unsafe.Add(a, uint32(i+-4))) = z
	A = f + 4
	q = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < B {
		C = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	C = V
h:
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	D = 8
	r = x + 2
	if w&14 != r {
		f = f + D
		x = r
		i = i + D
		goto f
	}
	if c&8 == 0 {
		goto c
	}
	E = r
e:
	F = E << 2
	G = l1 + F
	s = *(*int32)(unsafe.Add(a, uint32(G)))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		I = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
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
	t = 0
	X = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = X<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		e = t
		goto a
	}
	L = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if L != 0 {
		goto k
	}
	n = g
	o = 0
l:
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Q {
		e = o
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	if R != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	e = o
	goto a
b:
	j = 1
	N = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	if d != 0 {
		goto m
	}
	O = v
n:
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[20])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	l = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&j, int32(uint32(c)>>(uint(j)%32))&j, int32(uint32(c)>>2)&j, h, int32(0), int32(uint32(c)>>7)&1023, O, k, k, J, k, k, l2, l3, l3, int32(uint32(c)>>17)&127, P, v)
	a = m.M
	if l == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l)+120)) = 0
q:
	if d == 0 {
		e = l
		goto a
	}
	n = d
	o = l
	goto l
k:
	if u == 0 {
		d = g
		goto b
	}
	base.MemoryFill(m, L, int32(0), u)
	d = g
	goto b
m:
	O = d
	goto n
o:
	P = l4
	goto p
}
func Fn2925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 65887
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn2867(m, v+65850, 60, v+1585)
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
	s = Fn2918(m, c)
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
	D = Fn2918(m, l)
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
	z = Fn2908(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+65887)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 65887
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn2926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn2867(m, v+53185, 74, v+1585)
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
	s = Fn2919(m, c)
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
	D = Fn2919(m, l)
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
	z = Fn2908(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+53222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn3023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[22])))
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
func Fn3252(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn3248(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn3258(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn3248(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn3314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[23])))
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
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[24])))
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
func Fn3595(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn3600(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn3619(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn3600(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[25])))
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
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&255, P, u)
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
func Fn3754(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn3759(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67192
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn3649(m, v+67121, 99, v+1173)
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
	s = Fn3751(m, c)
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
	D = Fn3751(m, l)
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
	z = Fn3737(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+67192)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 67192
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn3789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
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
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[30])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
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
func Fn4114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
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
func Fn4129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&15, int32(uint32(c)>>4)&L, int32(uint32(c)>>5)&L, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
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
func Fn4285(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn4197(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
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
func Fn4345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[36])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[37])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>3)&1, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>21)&255, P, u)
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
func Fn4909(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn4896(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn4934(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn4896(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn4993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[38])))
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
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[39])))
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
func Fn5294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 52577
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+52435, 23, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+52435, 25, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+52577)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 52577
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5296(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+61016, 27, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+61016, 35, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+61545)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 61545
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+45495, 41, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+45495, 43, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+45641)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 45641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 53910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+53877, 51, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+53877, 53, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+53910)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 53910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+54182, 55, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+54182, 61, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+54215)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 54215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, t, b, u, h, i, k, v, w, c, e, x, y, z, f, l int32
	var d, A, B, n, o, p, g, C, D, E, q, r, s int32
	var F int64
	_, _ = z, E
	j = 0
	t = m.G0
	b = t - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	u = m.G1
	F = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	if l3 == j {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, g+98279, b)
	a = m.M
a:
	s = m.G1
	Fn5247(m, s+54497, 63, s+910)
	a = m.M
b:
	m.G0 = b + 80
	return 0
h:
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
c:
	A = m.G57
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn5295(m, B)
	a = m.M
	n = m.G1
	Fn5247(m, n+54497, 69, n+910)
	a = m.M
	if d == 0 {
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
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
d:
	if l2 != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		d = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
	d = f
	goto c
e:
	v = m.G1
	w = Fn5288(m, l3, l1+l2<<2, b+64, b+76, l2, h, v+54530)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w < 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 54530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	x = m.G10
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, e+98279, b+32)
	a = m.M
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < k {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = k + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Q, R, o, b, u, S, v, p, T, w, x, y, z, A, f, B int32
	var C, q, U, D, r, E, F, g, h, G, H, i, I, J, d, s int32
	var j, k, V, t, K, c, W, l, L, N, e, O, P, n int32
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41])))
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
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn5573(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[42])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[43])))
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
func Fn5802(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn5803(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[44])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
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
func Fn6000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[46])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[47])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&255, Q, u)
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
func Fn6201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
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
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 7)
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
	if c&128 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>5)&u, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>21)&1023, P, v)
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
func Fn6392(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn6368(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn6669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, w, h, b, f, x, i, o, y, U, z, A, p, B, V, C int32
	var D, q, E, F, G, r, H, W, I, J, K, s, X, t, g, L int32
	var d, u, N, v, O, j, P, k, l, n, Q, R, e, S, T int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = int32(uint32(c) >> 7)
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
	if c&128 == 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[51])))
	if d != 0 {
		goto m
	}
	O = v
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[52])))
	if l4 != 0 {
		goto o
	}
	P = v
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(u)%32))&u, int32(uint32(c)>>5)&u, h, int32(0), int32(uint32(c)>>11)&1023, O, j, j, J, j, j, l2, l3, l3, int32(uint32(c)>>21)&511, P, v)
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
func Fn6760(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn6738(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn6818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[53])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[54])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>(uint(L)%32))&L, int32(uint32(c)>>5)&1, h, int32(0), int32(uint32(c)>>10)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>20)&1023, P, u)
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
func Fn7211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[55])))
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
func Fn7226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[57])))
	if l4 != 0 {
		goto o
	}
	P = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&7, int32(uint32(c)>>3)&L, int32(uint32(c)>>4)&L, h, int32(0), int32(uint32(c)>>9)&1023, O, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>19)&511, P, u)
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
func Fn7321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[59])))
	if l4 != 0 {
		goto o
	}
	Q = u
p:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, c&L, int32(uint32(c)>>2)&N, int32(uint32(c)>>(uint(L)%32))&N, h, int32(0), int32(uint32(c)>>8)&1023, P, j, j, I, j, j, l2, l3, l3, int32(uint32(c)>>18)&255, Q, u)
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
func Fn7379(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn7377(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn7452(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn7472(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn7467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[60])))
	if d != 0 {
		goto m
	}
	N = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[61])))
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
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[62])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[63])))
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
func Fn7912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 75828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn7806(m, v+75807, 100, v+1614)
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
	s = Fn7913(m, c)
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
	D = Fn7913(m, l)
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
	z = Fn7891(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+75828)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 75828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn7953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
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
func Fn8264(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn8148(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn8307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 6728
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+6701, 2034, w+1698)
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
	t = Fn8308(m, c)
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
	E = Fn8308(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+6728, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 6728
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71189
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+71162, 2109, w+1698)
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
	t = Fn8311(m, c)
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
	E = Fn8311(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+71189, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 71189
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 42250
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+42223, 2232, w+1698)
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
	t = Fn8315(m, c)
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
	E = Fn8315(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+42250, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 42250
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 32292
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+32265, 2494, w+1698)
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
	t = Fn8326(m, c)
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
	E = Fn8326(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+32292, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 32292
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8327(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn8148(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn8329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 19723
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+19696, 2635, w+1698)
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
	t = Fn8330(m, c)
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
	E = Fn8330(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+19723, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 19723
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+35756, 2703, w+1698)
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
	t = Fn8333(m, c)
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
	E = Fn8333(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+35783, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[66])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35673
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn7966(m, w+35646, 2789, w+1698)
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
	t = Fn8336(m, c)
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
	E = Fn8336(m, n)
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
	A = Fn8112(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+35673, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35673
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, c, v, e, w, i, x, y, z, A, B, j, C, D, E, F int32
	var G, H, d, k, l, n, I, J, K, f, o, p, q, g, r, h int32
	var L, N, O, s, t, P, Q, b int32
	u = m.G0
	c = u - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[67])))
	if e == 0 {
		goto e
	}
	w = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[70])))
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
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	r = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[70]))))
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
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[68])))
	if B != 0 {
		goto c
	}
	j = 0
	C = m.G1
	D = Fn8206(m, C+836028)
	a = m.M
	if D < j {
		b = j
		goto a
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[70]))))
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
func Fn8357(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn8148(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn8358(m *base.Module, l0 int32, l1 int32) int32 {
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
	w = m.G36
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
	G = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if G != q {
		b = q
		goto a
	}
	H = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto b
	}
	I = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = s
	if s != 0 {
		goto b
	}
	J = m.G41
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
	Q = m.G10
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+98679, c)
	a = m.M
	b = 0
	goto a
g:
	D = m.G35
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
	B = m.G36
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
func Fn8379(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[71])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[72])))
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
func Fn8431(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[73])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	v = m.G1
	w = 0
	Fn8378(m, v+w, 57, v+1789)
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
	s = Fn8432(m, c)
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
	E = Fn8432(m, l)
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
	A = Fn8419(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+17)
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
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn8437(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto r
	}
f:
	N = m.G31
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
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn8437(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn8448(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	T = Fn8437(m, S)
	a = m.M
	c = T
	goto a
g:
	P = m.G36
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
	J = m.G31
	if b == J {
		goto f
	}
	K = m.G30
	if b == K {
		goto f
	}
	L = m.G5
	if b != L {
		goto s
	}
f:
	N = m.G31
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
func Fn8471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 19214
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn8378(m, v+19183, 274, v+1789)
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
	s = Fn8472(m, c)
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
	D = Fn8472(m, l)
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
	z = Fn8419(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+19214)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 19214
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn8507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[75])))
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
func Fn8718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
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
func Fn8726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn8836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, t, R, u, o, S, v, w, x, y, z, f, A, B int32
	var p, T, C, q, D, E, g, h, F, G, i, H, I, d, r, j int32
	var k, U, s, J, c, V, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[79])))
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
func Fn8844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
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
func Fn8936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[82])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 2855
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn8843(m, w+2821, 138, w+1735)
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
	t = Fn8931(m, c)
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
	E = Fn8931(m, n)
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
	A = Fn8889(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+2855, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 2855
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[83])))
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
func Fn9099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[84])))
	if d != 0 {
		goto m
	}
	P = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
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
func Fn9226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 50787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn9098(m, v+50749, 332, v+1671)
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
	s = Fn9221(m, l0, c)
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
	D = Fn9221(m, l0, l)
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
	z = Fn9184(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+50787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 50787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn9228(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn9209(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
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
func Fn9255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[88])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[89])))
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
func Fn9342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	H = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[90])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35847
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+98279, b)
	a = m.M
a:
	v = m.G1
	Fn9254(m, v+35834, 59, v+1766)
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
	s = Fn9344(m, c)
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
	D = Fn9344(m, l)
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
	z = Fn9343(m, l3, l1+l2<<2, b+64, b+76, l2, j, y+35847)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35847
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	A = m.G10
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = m.Env.PyErr_Format(m, B, e+98279, b+32)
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
func Fn9349(m *base.Module, l0 int32, l1 int32) int32 {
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
	H = m.G35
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
	O = Fn9355(m, N)
	a = m.M
	c = O
	goto a
h:
	J = m.G36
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
	R = m.G31
	if b == R {
		goto g
	}
	S = m.G30
	if b == S {
		goto g
	}
	T = m.G5
	if b != T {
		goto s
	}
g:
	U = m.G31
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
func Fn9449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[91])))
	if d != 0 {
		goto m
	}
	O = u
n:
	j = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[92])))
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
func Fn9626(m *base.Module) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
	B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98])))
	l = Fn9636(m, b+12, b+16, A, B, C, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = l
	if l == 0 {
		goto b
	}
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	n = Fn9636(m, b+8, b+16, I, J, K, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = n
	if n == 0 {
		goto b
	}
	g = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	aa = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[108])))
	v = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_rotl(aa, v)
	ab = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ab, v)
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	o = Fn9636(m, b+4, b+16, N, O, P, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))) = o
	if o == 0 {
		goto b
	}
	c = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = R
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	X = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96])))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117])))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	p = Fn9636(m, b, b+16, X, Y, Z, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = p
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
func Fn9632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, b, s, R, t, o, S, u, v, w, x, y, f, z, A int32
	var p, T, B, q, C, D, g, h, E, F, i, G, H, d, r, j int32
	var k, U, V, I, J, c, W, l, K, L, e, N, O, n int32
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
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
func Fn9772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn9905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	I = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[123])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+98279, b)
	a = m.M
a:
	w = m.G1
	Fn9771(m, w+4253, 110, w+2156)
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
	t = Fn9906(m, c)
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
	E = Fn9906(m, n)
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
	A = Fn9873(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, z+4267, l)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 4267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	B = m.G10
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, e+98279, b+32)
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
