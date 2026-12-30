//go:build !arm64 && !amd64

package p150

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p149"
	"unsafe"
)

func Fn252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn351(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, R, l, n, c, o, p, S, q, r, d, s, t, T int32
	var u, v, e, w, x, U, y, z, f, A, B, V, C, D, g, E int32
	var F, W, G, H, h, I, J, X, K, L, i, N, O, Y, P, Q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		R = m.G5
		*(*int32)(unsafe.Add(a, uint32(R))) = k + 1
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		S = m.G5
		*(*int32)(unsafe.Add(a, uint32(S))) = p + 1
	}
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		T = m.G5
		*(*int32)(unsafe.Add(a, uint32(T))) = t + 1
	}
	if d == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
	} else {
		U = m.G5
		*(*int32)(unsafe.Add(a, uint32(U))) = x + 1
	}
	if e == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
	} else {
		V = m.G5
		*(*int32)(unsafe.Add(a, uint32(V))) = B + 1
	}
	if f == 0 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
	} else {
		W = m.G5
		*(*int32)(unsafe.Add(a, uint32(W))) = F + 1
	}
	if g == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
	} else {
		X = m.G5
		*(*int32)(unsafe.Add(a, uint32(X))) = J + 1
	}
	if h == 0 {
	} else {
		K = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = N
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
	} else {
		Y = m.G5
		*(*int32)(unsafe.Add(a, uint32(Y))) = O + 1
	}
	if i == 0 {
	} else {
		P = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = Q
			if Q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	return 0
}
func Fn417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var I, i, J, e, n, K, L, N, o, p, q, r, s, t, u, O int32
	var v, P, w, Q, R, d, x, S, y, T, z, U, V, b, A, B int32
	var W, g, X, Y, Z, l, aa, ab, ac, ad, ae, af, ag, ah, C, D int32
	var c, E, F, h, G, j, k, H, f int32
	_ = N
	I = m.G0
	i = I - 16
	m.G0 = i
	J = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if e != 0 {
		goto h
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 19860
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, n+57119, i)
	a = m.M
	G = 0
i:
	j = G
	k = 0
d:
	Fn235(m, j)
	a = m.M
	Fn235(m, k)
	a = m.M
	H = m.G1
	Fn269(m, H+67792, 176, H+2151)
	a = m.M
	f = 0
a:
	m.G0 = i + 16
	return f
h:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
j:
	p = m.Env.PyObject_IsInstance(m, l1, e)
	a = m.M
	if p == -1 {
		G = e
		goto i
	}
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
	if p == 0 {
		goto k
	}
	s = m.G9
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
		f = s
		goto a
	}
	u = m.G9
	*(*int32)(unsafe.Add(a, uint32(u))) = t + 1
	f = u
	goto a
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l1, v)
	a = m.M
	d = Q
m:
	x = 0
	if d != 0 {
		goto n
	}
	j = 0
	k = x
	goto d
l:
	R = m.Env.PyObject_GetAttr(m, l1, v)
	a = m.M
	d = R
	goto m
n:
	S = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	z = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if z == 0 {
		goto o
	}
	U = m.T0[z].(func(*base.Module, int32, int32) int32)(m, d, y)
	a = m.M
	b = U
p:
	if b == 0 {
		j = d
		k = x
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	W = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	X = m.G5
	if g != X {
		goto q
	}
	Y = m.G5
	Z = m.G9
	if b != Y {
		goto b
	}
	c = Z
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto g
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		f = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = c
	goto a
o:
	V = m.Env.PyObject_GetAttr(m, d, y)
	a = m.M
	b = V
	goto p
b:
	D = m.Env.PyObject_RichCompare(m, b, g, int32(2))
	a = m.M
	if D != 0 {
		c = D
		goto c
	}
	j = 0
	k = b
	goto d
q:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aa = m.G29
	if l == aa {
		goto b
	}
	ab = m.G28
	if l != ab {
		goto r
	}
	ac = m.G9
	if b == g {
		c = ac
		goto c
	}
	goto b
r:
	ad = m.G27
	if l != ad {
		goto b
	}
	ae = m.G9
	if b == g {
		c = ae
		goto c
	}
	af = m.G10
	ag = m.G9
	ah = m.Env.PyUnicode_Equal(m, b, g)
	a = m.M
	if ah != 0 {
		goto s
	}
	C = af
t:
	c = C
	goto c
s:
	C = ag
	goto t
}
func Fn444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, k, l, q, n, F, G, e, h, H, I, J, i int32
	var r, c, s, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var o, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == p {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 96930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+104287, b)
	a = m.M
a:
	z = m.G1
	Fn269(m, z+96890, 287, z+2151)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn235(m, d)
	a = m.M
	A = m.G1
	Fn269(m, A+96890, 287, A+2151)
	a = m.M
	f = s
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	o = Q
m:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = o
	goto f
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	s = 0
	d = Fn445(m, c, 1, s)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn401(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+96930, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 96930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	o = R
	goto m
}
func Fn517(m *base.Module) int32 {
	a := m.M
	var C, b, e, D, E, F, i, j, G, k, c, H, I, J, K, L int32
	var N, O, P, Q, R, l, f, S, n, o, T, p, q, r, U, s int32
	var d, V, W, X, Y, t, g, Z, aa, u, v, ab, w, ac, ad, x int32
	var y, ae, z, h, af, ag, A, B int32
	var ah, ai, aj int64
	C = m.G0
	b = C - 48
	m.G0 = b
	e = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	F = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	i = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	J = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R
	l = m.Env.PyTuple_FromArray(m, b, int32(10))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = l
	if l == 0 {
		goto a
	}
	f = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	ah = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = ah
	n = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[25])))
	p = m.G5
	q = m.Env.PySlice_New(m, T, p, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[26]))) = q
	if q == 0 {
		goto a
	}
	r = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	s = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))) = s
	if s == 0 {
		goto a
	}
	d = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	ai = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Y
	aj = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	t = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = u
	if u == 0 {
		goto a
	}
	v = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ab
	w = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[33]))) = w
	if w == 0 {
		goto a
	}
	ac = m.G9
	*(*int32)(unsafe.Add(a, uint32(b))) = ac
	ad = m.G1
	x = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[34]))) = x
	if x == 0 {
		goto a
	}
	y = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ae
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[36]))) = z
	if z == 0 {
		goto a
	}
	h = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	A = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = A
	if A != 0 {
		B = 0
		goto b
	}
a:
	B = -1
b:
	m.G0 = b + 48
	return B
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[40])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&14 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, C, b, D, f, q, k, r, l, E, F, n, G, H, I, g int32
	var J, K, L, o, s, c, t, N, O, P, u, v, w, d, h, x int32
	var y, i, Q, R, S, j, z, A, B, e int32
	var T int64
	_, _ = L, S
	p = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	D = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	q = l1 + l2<<2
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	Q = m.G12
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, i+104287, b)
	a = m.M
a:
	B = m.G1
	Fn543(m, B+12315, 536, B+1637)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	t = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[17])))
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[42])))
	P = m.Env.PyDict_SetItem(m, c, N, O)
	a = m.M
	if -1 < P {
		d = c
		goto j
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
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	w = m.G1
	Fn543(m, w+12315, 539, w+1637)
	a = m.M
	d = 0
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		e = d
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		e = d
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	goto b
f:
	if l2 != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto d
g:
	n = 0
	G = m.G1
	H = Fn672(m, l3, q, b+64, n, b+76, l2, f, G+12486, n)
	a = m.M
	if H < n {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	J = m.G12
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, g+104287, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	l = 0
	E = m.G1
	F = Fn672(m, l3, q, b+64, l, b+76, l2, f, E+12486, l)
	a = m.M
	if l <= F {
		goto d
	}
	goto c
	goto c
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, f, q, k, r, l, F, G, n, H, I, J, g int32
	var K, L, N, o, s, c, t, O, P, Q, u, R, S, T, v, w int32
	var x, d, h, y, z, i, U, V, W, j, A, B, C, e int32
	var X int64
	_, _ = N, W
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	if l3 == p {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f < 0 {
		goto a
	}
	if f == 0 {
		goto f
	}
	q = l1 + l2<<2
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104287, b)
	a = m.M
a:
	C = m.G1
	Fn543(m, C+12363, 546, C+1637)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = B
	if B != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	t = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	P = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[43])))
	Q = m.Env.PyDict_SetItem(m, c, O, P)
	a = m.M
	if Q < 0 {
		goto j
	}
	u = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[17])))
	S = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	T = m.Env.PyDict_SetItem(m, c, R, S)
	a = m.M
	if -1 < T {
		d = c
		goto k
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	x = m.G1
	Fn543(m, x+12363, 549, x+1637)
	a = m.M
	d = 0
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		e = d
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		e = d
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = d
	goto b
f:
	if l2 != 1 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < s {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = s + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto d
g:
	n = 0
	H = m.G1
	I = Fn672(m, l3, q, b+64, n, b+76, l2, f, H+12486, n)
	a = m.M
	if I < n {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 12486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+104287, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	l = 0
	F = m.G1
	G = Fn672(m, l3, q, b+64, l, b+76, l2, f, F+12486, l)
	a = m.M
	if l <= G {
		goto d
	}
	goto c
	goto c
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[45])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[46])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, O, P, r, i, Q, R, S, T, s, j, U, t, V, W, k int32
	var e, u, v, l, X, w, n, Y, x, Z, aa, b, y, ab, ac, ad int32
	var ae, z, A, B, C, D, E, F, G, af, H, o, ag, I, ah, ai int32
	var p, f, J, K, c, d, q, aj, L, g, N int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch O {
	case 0:
		goto j
	case 1:
		goto k
	case 2:
		goto l
	default:
		N = 0
	}
m:
	return N
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	N = g
	goto m
a:
	Fn1174(m, d)
	a = m.M
	q = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aj == q {
		g = q
		goto b
	}
	L = m.G1
	Fn1446(m)
	a = m.M
	Fn1222(m, L+84134, c, L+1806)
	a = m.M
	g = q
	goto b
n:
	af = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[48])))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+4))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+72))
	if I == 0 {
		goto o
	}
	ah = m.T0[I].(func(*base.Module, int32, int32) int32)(m, o, H)
	a = m.M
	p = ah
p:
	if p != 0 {
		goto q
	}
	c = 592
	d = l
	goto a
e:
	E = m.G5
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < F {
		g = E
		goto b
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = F + 1
	g = G
	goto b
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
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	if B != 0 {
		goto n
	}
	goto e
h:
	c = A
	d = 0
	goto a
l:
	if l2 != 0 {
		goto e
	}
	A = 592
	goto h
k:
	l = 0
	if l2 != 0 {
		goto r
	}
	c = 590
	d = l
	goto a
j:
	P = m.G5
	if l2 == P {
		goto s
	}
	r = 588
	i = 0
	if l2 == i {
		c = r
		d = i
		goto a
	}
	Q = m.G1
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+27013)
	a = m.M
	c = r
	d = i
	goto a
s:
	T = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[47])))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	t = *(*int32)(unsafe.Add(a, uint32(U)+72))
	if t == 0 {
		goto t
	}
	V = m.T0[t].(func(*base.Module, int32, int32) int32)(m, j, s)
	a = m.M
	k = V
u:
	if k != 0 {
		goto v
	}
	A = 590
	goto h
t:
	W = m.Env.PyObject_GetAttr(m, j, s)
	a = m.M
	k = W
	goto u
v:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	return k
r:
	X = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[49])))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	x = *(*int32)(unsafe.Add(a, uint32(Y)+72))
	if x == 0 {
		goto w
	}
	Z = m.T0[x].(func(*base.Module, int32, int32) int32)(m, n, w)
	a = m.M
	b = Z
x:
	y = 591
	if b == 0 {
		c = y
		d = l
		goto a
	}
	ab = m.G9
	if b == ab {
		goto i
	}
	ac = m.G10
	if b == ac {
		goto i
	}
	ad = m.G5
	if b != ad {
		goto y
	}
i:
	ae = m.G9
	B = base.B2i32(b == ae)
	goto f
w:
	aa = m.Env.PyObject_GetAttr(m, n, w)
	a = m.M
	b = aa
	goto x
y:
	z = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if 0 <= z {
		B = z
		goto f
	}
	c = y
	d = b
	goto a
o:
	ai = m.Env.PyObject_GetAttr(m, o, H)
	a = m.M
	p = ai
	goto p
q:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = K
	if K != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	return p
}
func Fn1618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[52])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&30 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn2620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, ad, o, b, x, ae, y, s, z, af, A, B, t, C, D, E int32
	var g, F, G, p, ag, H, q, I, J, h, i, K, L, u, N, O int32
	var d, v, j, f, P, ah, r, Q, R, S, T, U, w, V, W, X int32
	var c, ai, k, Y, Z, e, aa, ab, l, n int32
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[53])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	x = 0
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae != 0 {
		goto l
	}
	y = x
m:
	h = x
	i = y
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	v = 0
	j = m.Env.PyFrozenDict_New(m, v)
	a = m.M
	if j == v {
		l = d
		goto a
	}
	if l1 == 0 {
		c = v
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	P = l2 << 2
	if P == 0 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ah, l1, P)
n:
	if l2 == 1 {
		V = 0
		goto o
	}
	r = l1
	Q = 0
p:
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
q:
	T = *(*int32)(unsafe.Add(a, uint32(r+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
r:
	w = Q + 2
	if l2&30 != w {
		r = r + 8
		Q = w
		goto p
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	V = w
o:
	W = *(*int32)(unsafe.Add(a, uint32(l1+V<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < X {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = X + 1
	c = f
d:
	if d != 0 {
		k = d
		goto s
	}
	ai = m.Env.PyImport_ImportModuleLevelObject(m, l0, ad, j, c, l4)
	a = m.M
	k = ai
s:
	if c == 0 {
		e = k
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		e = k
		goto e
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		l = e
		goto a
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
t:
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		d = u
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		d = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = u
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K <= 1073741823 {
		goto u
	}
	return 0
k:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto c
	}
	s = l1
	z = l2
w:
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	A = m.Env.PyObject_HasAttrWithError(m, b, af)
	a = m.M
	if A != 0 {
		goto x
	}
	B = 6
y:
	if A == -1 {
		goto z
	}
	t = B
A:
	if t == 0 {
		goto B
	}
	switch t + -5 {
	default:
		goto g
	case 1:
		goto t
	}
i:
	o = l3
	goto j
l:
	y = -1
	goto m
v:
	D = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch D + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	E = 0
	g = m.Env.PyUnicode_Substring(m, o, E, D)
	a = m.M
	if g == E {
		goto g
	}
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
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto C
	}
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag != 0 {
		goto D
	}
	H = 0
E:
	q = H
C:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		h = p
		i = q
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
B:
	C = z + -1
	if C != 0 {
		s = s + 4
		z = C
		goto w
	}
	n = b
	goto c
x:
	B = 0
	goto y
z:
	t = 5
	goto A
D:
	H = -1
	goto E
u:
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, d, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, e, v, w int32
	var x, S, T, f, y, z, g, A, B, C, k int32
	var U int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	if l3 == o {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 121
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn3370(m, C+82, 373, C+2398)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto g
	}
	v = m.Env.PyObject_Size(m, e)
	a = m.M
	if v == -1 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto h
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	S = m.G9
	T = m.G10
	if v != 0 {
		goto l
	}
	f = S
m:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		g = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = y + 1
	g = f
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = g
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = R
	goto f
o:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto n
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = N
	goto f
d:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
e:
	F = m.G1
	G = Fn3425(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+121)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 121
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn3360(m, e)
	a = m.M
	z = m.G1
	Fn3370(m, z+82, 375, z+2398)
	a = m.M
	g = 0
	goto i
l:
	f = T
	goto m
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn3669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G29
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G29
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G28
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G28
	if Y != Z {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G28
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G37
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G37
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G37
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+104678, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn3752(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn3873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn3943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G29
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G29
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G28
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G28
	if Y != Z {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G28
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G37
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G37
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G37
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+104678, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn3946(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn4400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn4876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, r, s, aa, t, u, ab, ac, ad, v int32
	var ae, w, x, af, ag, ah, b int32
	var ai, aj, y, e, ak float64
	_ = W
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G29
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G29
	if d != B {
		goto h
	}
	ai = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ai, aj))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	X = m.G28
	if f != X {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = m.G28
	if Y != Z {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = aa * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G28
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G37
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G37
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G37
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, T+104678, c)
	a = m.M
	b = 0
	goto a
i:
	ah = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = ah
	goto a
c:
	ag = Fn4883(m, l0, l1)
	a = m.M
	b = ag
	goto a
f:
	ae = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	af = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = af
	goto a
j:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto q
	}
	b = l0
	goto a
k:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ac = m.Env.PyLong_FromSsize_t(m, ab*(1-r&3)-t)
	a = m.M
	b = ac
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
}
func Fn5057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn5083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn5235(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn5236(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+920676+e<<2+1364)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
e:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
c:
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn5260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, J, d, h, K, L, o, N, O, P, Q, p, i, R, q, S int32
	var T, e, r, s, t, u, U, f, v, w, x, b, V, y, j, W int32
	var z, X, Y, A, B, C, Z, D, k, aa, E, ab, ac, l, g, F int32
	var G, c, ad, H, ae, I int32
	n = 0
	J = m.G0
	d = J - 16
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch K {
	case 0:
		goto h
	case 1:
		goto i
	default:
		I = n
	}
j:
	m.G0 = d + 16
	return I
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = ae
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5186(m, l0)
	a = m.M
	goto e
a:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ad == 0 {
		goto b
	}
	Fn5326(m, 0)
	a = m.M
	H = m.G1
	Fn5173(m, H+88471, c, H+1582)
	a = m.M
	goto b
c:
	V = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[59])))
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	z = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if z == 0 {
		goto k
	}
	X = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, j, y, b)
	a = m.M
	A = X
l:
	if A < 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
f:
	Z = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[59])))
	k = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	E = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if E == 0 {
		goto n
	}
	ab = m.T0[E].(func(*base.Module, int32, int32) int32)(m, k, D)
	a = m.M
	l = ab
o:
	if l != 0 {
		goto p
	}
	c = 94
	goto a
i:
	if l2 != 0 {
		goto q
	}
	c = 93
	goto a
h:
	L = m.G5
	if l2 == L {
		goto r
	}
	o = 92
	if l2 == 0 {
		c = o
		goto a
	}
	N = m.G1
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+57674)
	a = m.M
	c = o
	goto a
r:
	Q = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	R = *(*int32)(unsafe.Add(a, uint32(i)+4))
	q = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if q == 0 {
		goto s
	}
	S = m.T0[q].(func(*base.Module, int32, int32) int32)(m, i, p)
	a = m.M
	e = S
t:
	r = 93
	if e == 0 {
		c = r
		goto a
	}
	s = Fn5332(m, l0, e, d+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if s == 1 {
		goto u
	}
	if s != 0 {
		c = r
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	b = U
	goto c
s:
	T = m.Env.PyObject_GetAttr(m, i, p)
	a = m.M
	e = T
	goto t
u:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto e
q:
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		b = l2
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
	b = l2
	goto c
k:
	Y = m.Env.PyObject_SetAttr(m, j, y, b)
	a = m.M
	A = Y
	goto l
m:
	g = 93
	if b == 0 {
		c = g
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		c = g
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = g
	goto a
n:
	ac = m.Env.PyObject_GetAttr(m, k, D)
	a = m.M
	l = ac
	goto o
p:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	goto b
}
func Fn5547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[60])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn5958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn6326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn7919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn8889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[61])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, J, c, k, K, L, l, N, O, P, d, n, b, o, Q, R int32
	var S, T, U, V, W, X, Y, f, p, q, r, s, t, u, v, w int32
	var i, x, y, g, z, A, B, C, h, D, E, e, Z, F, G, H int32
	var aa, ab, I int32
	j = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch K {
	case 0:
		goto k
	case 1:
		goto l
	default:
		I = j
	}
m:
	m.G0 = c + 16
	return I
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = ab
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto f
c:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = H + 1
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if Z == 0 {
		goto b
	}
	Fn9294(m, 0)
	a = m.M
	F = m.G1
	Fn9085(m, F+4745, e, F+1075)
	a = m.M
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	h = 172
	if b == 0 {
		e = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = h
	goto a
l:
	if l2 != 0 {
		goto c
	}
	e = 172
	goto a
k:
	L = m.G5
	if l2 == L {
		goto n
	}
	l = 171
	if l2 == 0 {
		e = l
		goto a
	}
	N = m.G1
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+57674)
	a = m.M
	e = l
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
o:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto d
	}
	o = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto d
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[64])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	f = m.Env.PyObject_VectorcallMethod(m, Y, c+4, int32(-2147483646), int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto h
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto i
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	t = 172
	if f == 0 {
		e = t
		goto a
	}
	u = Fn9292(m, l0, f, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if u == 1 {
		goto p
	}
	if u != 0 {
		e = t
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn9330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, J, c, k, K, L, l, N, O, P, d, n, b, o, Q, R int32
	var S, T, U, V, W, X, Y, f, p, q, r, s, t, u, v, w int32
	var i, x, y, g, z, A, B, C, h, D, E, e, Z, F, G, H int32
	var aa, ab, I int32
	j = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	K = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch K {
	case 0:
		goto k
	case 1:
		goto l
	default:
		I = j
	}
m:
	m.G0 = c + 16
	return I
f:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = ab
	goto m
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9099(m, l0)
	a = m.M
	goto f
c:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		goto b
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = H + 1
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if Z == 0 {
		goto b
	}
	Fn9294(m, 0)
	a = m.M
	F = m.G1
	Fn9085(m, F+19423, e, F+1075)
	a = m.M
	goto b
d:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	h = 175
	if b == 0 {
		e = h
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		e = h
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		e = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = h
	goto a
l:
	if l2 != 0 {
		goto c
	}
	e = 175
	goto a
k:
	L = m.G5
	if l2 == L {
		goto n
	}
	l = 174
	if l2 == 0 {
		e = l
		goto a
	}
	N = m.G1
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	m.Env.PyErr_SetString(m, P, N+57674)
	a = m.M
	e = l
	goto a
n:
	d = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
o:
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto d
	}
	o = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	R = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	S = m.Env.PyDict_SetItem(m, b, Q, R)
	a = m.M
	if S < 0 {
		goto d
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[66])))
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	W = m.Env.PyDict_SetItem(m, b, U, V)
	a = m.M
	if W < 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	f = m.Env.PyObject_VectorcallMethod(m, Y, c+4, int32(-2147483646), int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto h
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto i
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	t = 175
	if f == 0 {
		e = t
		goto a
	}
	u = Fn9292(m, l0, f, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto j
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if u == 1 {
		goto p
	}
	if u != 0 {
		e = t
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto c
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn9858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn9652(m, C+67192, 838, C+2501)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[69])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn9778(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+67222)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 67222
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn9627(m, d)
	a = m.M
	z = m.G1
	Fn9652(m, z+67192, 840, z+2501)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn9859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 47492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn9652(m, C+47462, 842, C+2501)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[70])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn9778(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+47492)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 47492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn9627(m, d)
	a = m.M
	z = m.G1
	Fn9652(m, z+47462, 844, z+2501)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 14711
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn9652(m, C+14681, 846, C+2501)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[71])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn9778(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+14711)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 14711
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn9627(m, d)
	a = m.M
	z = m.G1
	Fn9652(m, z+14681, 848, z+2501)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn9866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 20020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn9652(m, C+19990, 874, C+2501)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[72])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn9778(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+20020)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 20020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn9627(m, d)
	a = m.M
	z = m.G1
	Fn9652(m, z+19990, 876, z+2501)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn10601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, aa, b, u, ab, v, q, w, ac, x, y, r, z, A, B, g int32
	var C, D, o, ad, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ae, N, O, P, Q, R, S, T, U, c, af, k int32
	var V, W, f, X, Y, l, n int32
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[73])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto b
	}
	if i != -1 {
		e = h
		goto c
	}
	n = 0
d:
	return n
b:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = e
		goto b
	}
	if l1 == 0 {
		c = t
		goto a
	}
	d = m.Env.PyList_New(m, l2)
	a = m.M
	if d == 0 {
		f = e
		goto e
	}
	if l2 == 0 {
		c = d
		goto a
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ae, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
o:
	if l2 == 3 {
		c = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < U {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
	c = d
a:
	if e != 0 {
		k = e
		goto p
	}
	af = m.Env.PyImport_ImportModuleLevelObject(m, l0, aa, j, c, int32(0))
	a = m.M
	k = af
p:
	if c == 0 {
		f = k
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		f = k
		goto e
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		l = f
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
q:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		e = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		e = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto r
	}
	return 0
i:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
t:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ac)
	a = m.M
	if x != 0 {
		goto u
	}
	y = 6
v:
	if x == -1 {
		goto w
	}
	r = y
x:
	if r == 0 {
		goto y
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto q
	}
j:
	v = -1
	goto k
s:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto z
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto A
	}
	E = 0
B:
	p = E
z:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
y:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto t
	}
	n = b
	goto d
u:
	y = 0
	goto v
w:
	r = 5
	goto x
A:
	E = -1
	goto B
r:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10666(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, e, s, S, l, T, g, t, U, u, v, V, W, X, n, Y int32
	var h, o, w, x, y, z, A, B, Z, p, aa, i, C, D, ab, ac int32
	var ad, E, b, ae, af, q, r, F, G, H, I, j, f, J, K, c int32
	var L, N, O, P, k, Q, d int32
	R = m.G0
	e = R - 16
	m.G0 = e
	s = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[73])))
	l = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[74])))
	T = *(*int32)(unsafe.Add(a, uint32(l)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, S, l, T)
	a = m.M
	if g == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t < 1073741824 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if U == g {
		goto c
	}
e:
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[73])))
	p = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[75])))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, Z, p, aa)
	a = m.M
	if i == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		b = i
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = C + 1
	b = i
f:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = m.G21
	if ae == af {
		goto n
	}
	j = b
	f = 0
	J = e + 12
	K = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	c = Fn10609(m, j, J, K)
	a = m.M
	if f == 0 {
		goto d
	}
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
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto g
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if c == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	if k == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
a:
	m.G0 = e + 16
	return d
b:
	Q = m.G1
	Fn10613(m, Q+56143, 505, Q+1106)
	a = m.M
	d = 0
	goto a
c:
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		d = y
		goto a
	}
	A = m.G10
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	d = A
	goto a
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 1073741823 < o {
		goto i
	}
	x = o + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	if x != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	if w != h {
		goto e
	}
	goto c
k:
	v = m.Env.PyErr_Occurred(m)
	a = m.M
	if v == 0 {
		goto p
	}
	V = m.G16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_GivenExceptionMatches(m, v, W)
	a = m.M
	if X == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
p:
	n = Fn10615(m, l)
	a = m.M
	if n == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	h = n
	o = Y
	goto h
l:
	u = t + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	h = g
	o = u
	goto h
i:
	if w != h {
		goto e
	}
	goto c
m:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto q
	}
	ab = m.G16
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = m.Env.PyErr_GivenExceptionMatches(m, D, ac)
	a = m.M
	if ad == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
q:
	E = Fn10615(m, p)
	a = m.M
	if E == 0 {
		goto b
	}
	b = E
	goto f
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
r:
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
s:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto j
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
j:
	j = q
	f = r
	J = e + 8
	K = 2
	goto o
}
func Fn10744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn11186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, H, b, I, j, k, q, J, K, c, f, L, N, O, g, r int32
	var e, P, s, Q, t, R, h, S, T, U, u, v, V, d, l, w int32
	var x, y, z, n, A, B, C, D, i, E, F, G, o int32
	var W int64
	_, _ = O, U
	p = 0
	H = m.G0
	b = H - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	I = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == p {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 94248
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 104833
	S = m.G12
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = m.Env.PyErr_Format(m, T, h+104287, b)
	a = m.M
a:
	G = m.G1
	Fn11017(m, G+94238, 319, G+2551)
	a = m.M
	o = 0
e:
	m.G0 = b + 80
	return o
f:
	l = 0
	if d == l {
		n = l
		goto g
	}
	w = m.Env.PyObject_Hash(m, d)
	a = m.M
	if w != -1 {
		goto l
	}
	n = d
g:
	Fn10992(m, n)
	a = m.M
	A = m.G1
	Fn11017(m, A+94238, 320, A+2551)
	a = m.M
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == B {
		o = l
		goto e
	}
	D = B
	i = C
m:
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	o = D
	goto e
n:
	V = m.Env.PyObject_GetAttr(m, e, s)
	a = m.M
	d = V
	goto f
o:
	if c == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
b:
	P = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(Q)+72))
	if t == 0 {
		goto n
	}
	R = m.T0[t].(func(*base.Module, int32, int32) int32)(m, e, s)
	a = m.M
	d = R
	goto f
c:
	if l2 != 1 {
		goto k
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	e = g
	goto b
d:
	J = m.G1
	K = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, j, J+94248)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K < 0 {
		goto o
	}
	if l2 != 0 {
		e = c
		goto b
	}
	if c != 0 {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 94248
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, f+104287, b+32)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
l:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto i
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	z = m.Env.PyLong_FromSsize_t(m, w)
	a = m.M
	if z != 0 {
		D = z
		i = e
		goto m
	}
	n = 0
	goto g
}
func Fn11196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, b, C, l, n, p, D, E, d, g, F, G, H, h, q int32
	var c, I, r, J, s, K, i, L, N, O, t, u, P, e, Q, R int32
	var j, v, w, x, f, y, z, A, k int32
	var S int64
	_, _ = H, O
	o = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 4019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, i+104287, b)
	a = m.M
a:
	A = m.G1
	Fn11017(m, A+4009, 350, A+2551)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[78])))
	j = m.Env.PyNumber_Rshift(m, e, R)
	a = m.M
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = j
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = f
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	P = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = P
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if s == 0 {
		goto k
	}
	K = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = K
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	D = m.G1
	E = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, D+4019)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 4019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	F = m.G12
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10992(m, e)
	a = m.M
	x = m.G1
	Fn11017(m, x+4009, 352, x+2551)
	a = m.M
	f = 0
	goto d
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, C, b, D, l, n, p, E, F, d, g, G, H, I, h, q int32
	var c, J, r, K, s, L, i, N, O, P, t, u, Q, e, R, S int32
	var v, j, w, x, y, f, z, A, B, k int32
	var T int64
	_, _ = I, P
	o = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	D = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 62783
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104833
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, i+104287, b)
	a = m.M
a:
	B = m.G1
	Fn11017(m, B+62773, 394, B+2551)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[79])))
	v = 0
	j = Fn11204(m, e, S, v)
	a = m.M
	if j == v {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		f = j
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		k = f
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	Q = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = Q
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	J = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[77])))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if s == 0 {
		goto k
	}
	L = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = L
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	E = m.G1
	F = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, l, E+62783)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 62783
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 104833
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, g+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn10992(m, e)
	a = m.M
	y = m.G1
	Fn11017(m, y+62773, 396, y+2551)
	a = m.M
	f = 0
	goto d
}
func Fn11206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, n, o, q, G, H, d, h, I, J, K, i, r int32
	var c, L, N, s, j, O, P, Q, t, u, v, w, e, R, S, k int32
	var x, y, z, A, f, l, B, C, D, g int32
	var T int64
	_, _ = K, Q
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	if l3 == p {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto a
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 36912
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11017(m, D+36902, 402, D+2551)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if l == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = f
	goto b
k:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		f = k
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		f = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = k
	goto c
h:
	Fn10992(m, x)
	a = m.M
	y = m.G1
	Fn11017(m, y+36902, 404, y+2551)
	a = m.M
	f = 0
	goto c
d:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[80])))
	k = m.Env.PyUnicode_Concat(m, S, e)
	a = m.M
	if k != 0 {
		goto k
	}
	x = e
	goto h
l:
	v = 0
	w = m.Env.PyObject_Str(m, c)
	a = m.M
	if w == v {
		x = v
		goto h
	}
	e = w
	goto d
m:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = m.G27
	if L != N {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		e = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
	e = c
	goto d
f:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	c = i
	goto e
g:
	G = m.G1
	H = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, n, G+36912)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < 0 {
		goto m
	}
	if l2 != 0 {
		c = d
		goto e
	}
	if d != 0 {
		c = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 36912
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+104287, b+32)
	a = m.M
	goto a
i:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	goto g
}
func Fn11265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ab, ac, b, w, ad, x, r, y, ae, z, A, s, B, C, D, g int32
	var E, F, o, af, G, p, H, I, h, i, J, K, t, L, N, d int32
	var u, j, f, O, ag, P, q, Q, R, S, T, v, U, V, W, c int32
	var ah, k, X, Y, e, Z, aa, l, n int32
	ab = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[81])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	w = 0
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		goto j
	}
	x = w
k:
	h = w
	i = x
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto b
	}
	n = 0
c:
	return n
a:
	n = l
	goto c
b:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto d
	}
	f = m.Env.PyList_New(m, l2)
	a = m.M
	if f == 0 {
		e = d
		goto e
	}
	if l2 == 0 {
		c = f
		goto d
	}
	O = l2 << 2
	if O == 0 {
		goto l
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ag, l1, O)
l:
	if l2 == 1 {
		U = 0
		goto m
	}
	P = 0
	q = l1
n:
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
o:
	S = *(*int32)(unsafe.Add(a, uint32(q+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
p:
	v = P + 2
	if l2&62 != v {
		P = v
		q = q + 8
		goto n
	}
	if l2&1 == 0 {
		c = f
		goto d
	}
	U = v
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+U<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
	c = f
d:
	if d != 0 {
		k = d
		goto q
	}
	ah = m.Env.PyImport_ImportModuleLevelObject(m, l0, ac, j, c, int32(0))
	a = m.M
	k = ah
q:
	if c == 0 {
		e = k
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		e = k
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		l = e
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
r:
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		d = t
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J <= 1073741823 {
		goto s
	}
	return 0
i:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	y = l2
u:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	z = m.Env.PyObject_HasAttrWithError(m, b, ae)
	a = m.M
	if z != 0 {
		goto v
	}
	A = 6
w:
	if z == -1 {
		goto x
	}
	s = A
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
j:
	x = -1
	goto k
t:
	C = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch C + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	D = 0
	g = m.Env.PyUnicode_Substring(m, l0, D, C)
	a = m.M
	if g == D {
		goto g
	}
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
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto A
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af != 0 {
		goto B
	}
	G = 0
C:
	p = G
A:
	H = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < H {
		h = o
		i = p
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
z:
	B = y + -1
	if B != 0 {
		r = r + 4
		y = B
		goto u
	}
	n = b
	goto c
v:
	A = 0
	goto w
x:
	s = 5
	goto y
B:
	G = -1
	goto C
s:
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn11590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, E, b, F, l, n, q, o, G, H, d, h, I, J, K, i int32
	var r, c, L, s, N, t, O, j, P, Q, R, u, v, S, e, w int32
	var x, y, T, U, f, z, A, g, B, C, D, k int32
	var V int64
	_, _ = K, R
	p = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	F = m.G1
	V = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	if l3 == p {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 48918
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	P = m.G12
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, j+104287, b)
	a = m.M
a:
	D = m.G1
	Fn11364(m, D+48901, 510, D+2380)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
f:
	if e == 0 {
		goto g
	}
	w = m.Env.PySequence_Contains(m, e, c)
	a = m.M
	if w < 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	T = m.G10
	U = m.G9
	if w == 1 {
		goto l
	}
	f = T
m:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		g = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	g = f
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		k = g
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		k = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = g
	goto c
n:
	S = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	e = S
	goto f
o:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	L = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[83])))
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(N)+72))
	if t == 0 {
		goto n
	}
	O = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	e = O
	goto f
d:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto b
e:
	o = 0
	G = m.G1
	H = Fn11492(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, G+48918, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < o {
		goto o
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 48918
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+104287, b+32)
	a = m.M
	goto a
j:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto e
g:
	Fn11334(m, e)
	a = m.M
	A = m.G1
	Fn11364(m, A+48901, 513, A+2380)
	a = m.M
	g = 0
	goto i
l:
	f = U
	goto m
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, D, b, E, k, l, q, n, F, G, e, h, H, I, J, i int32
	var r, c, s, d, j, K, L, N, t, u, O, v, P, w, Q, R int32
	var o, x, y, z, A, f, B, C, g int32
	var S int64
	_, _ = J, N
	p = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	E = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == p {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, j+104287, b)
	a = m.M
a:
	z = m.G1
	Fn11364(m, z+73109, 540, z+2380)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
f:
	if c == 0 {
		g = f
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		g = f
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
g:
	Fn11334(m, d)
	a = m.M
	A = m.G1
	Fn11364(m, A+73109, 540, A+2380)
	a = m.M
	f = s
	goto f
k:
	O = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[85])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if w == 0 {
		goto l
	}
	Q = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	o = Q
m:
	if o == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	f = o
	goto f
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
c:
	s = 0
	d = Fn11521(m, c, 1, s)
	a = m.M
	if d != 0 {
		goto k
	}
	goto g
d:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto c
e:
	n = 0
	F = m.G1
	G = Fn11492(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, F+73234, n)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < n {
		goto n
	}
	if l2 != 0 {
		c = e
		goto c
	}
	if e != 0 {
		c = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 73234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	R = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	o = R
	goto m
}
func Fn11676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, o, F, G, H, I, J, g, K, l, p, q, L, N int32
	var O, P, h, r, s, Q, R, S, T, t, u, U, n, c, e, v int32
	var w, x, V, W, X, Y, Z, aa, ab, ac, d, f, i, ad, ae, y int32
	var af, z, A, j, ag, ah, ai, aj, k, B, C int32
	_, _ = Z, ag
	D = m.G0
	b = D - 32
	m.G0 = b
	E = m.G5
	if l2 == E {
		g = 0
		goto b
	}
	o = 0
	if l2 == o {
		g = o
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	G = m.G25
	if F == G {
		g = l2
		goto b
	}
	H = m.G1
	I = m.G12
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	m.Env.PyErr_SetString(m, J, H+57406)
	a = m.M
a:
	m.G0 = b + 32
	return
b:
	K = m.G5
	if l1 == K {
		goto l
	}
	l = l1
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if q&1073741824 == 0 {
		goto n
	}
	if l != 0 {
		goto o
	}
	d = l0
	f = 0
	i = p
c:
	if l3 == 0 {
		goto p
	}
	ad = m.G5
	if l3 != ad {
		goto q
	}
	j = 0
d:
	m.Env.PyException_SetCause(m, d, j)
	a = m.M
p:
	m.Env.PyErr_SetObject(m, i, d)
	a = m.M
	if g == 0 {
		goto e
	}
	ag = m.Env.PyException_SetTraceback(m, d, g)
	a = m.M
e:
	if f == 0 {
		goto a
	}
	k = f
r:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
l:
	l = 0
	goto m
n:
	if -1 < q {
		goto g
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if P&64 == 0 {
		goto g
	}
	if l == 0 {
		goto s
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if r&1073741824 == 0 {
		t = r
		goto h
	}
	s = 0
	if h != l0 {
		goto t
	}
	d = l1
	f = s
	i = l0
	goto c
o:
	L = m.G1
	N = m.G12
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+50114)
	a = m.M
	goto a
g:
	aa = m.G1
	ab = m.G12
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	m.Env.PyErr_SetString(m, ac, aa+37950)
	a = m.M
	goto a
f:
	e = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if V&64 == 0 {
		goto u
	}
	d = e
	f = e
	i = l0
	goto c
j:
	if n == 0 {
		goto a
	}
	c = n
	goto f
h:
	if t&67108864 == 0 {
		goto v
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < u {
		c = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u + 1
	c = l1
	goto f
w:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	t = T
	goto h
s:
	R = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	n = R
	goto j
t:
	Q = m.Env.PyObject_IsSubclass(m, h, l0)
	a = m.M
	switch Q + 1 {
	case 0:
		goto a
	case 1:
		goto w
	default:
		d = l1
		f = s
		i = h
		goto c
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	U = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	n = U
	goto j
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	W = m.G1
	X = m.G12
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, W+96148, b)
	a = m.M
	k = e
	goto r
x:
	ah = m.G1
	ai = m.G12
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	m.Env.PyErr_SetString(m, aj, ah+37902)
	a = m.M
	goto e
q:
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ae)+84))
	if -1 < y {
		goto k
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+87)))
	if af&64 == 0 {
		goto k
	}
	z = m.Env.PyObject_CallObject(m, l3, int32(0))
	a = m.M
	if z != 0 {
		j = z
		goto d
	}
	goto e
k:
	if y&1073741824 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < A {
		j = l3
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = A + 1
	j = l3
	goto d
}
func Fn11825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c, f, A, d, B, C, D, g, E, h, i, F, G, H, I int32
	var j, k, J, l, n, K, o, L, p, N, q, O, P, Q, R, S int32
	var T, U, V, W, X, Y, Z, aa, r, s, ab, t, u, ac, ad, ae int32
	var v, af, w, x, ag, ah, ai, aj, b int32
	var ak, al, y, e, am float64
	_ = X
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G29
	if f != A {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = m.G29
	if d != B {
		goto h
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	al = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	C = m.Env.PyFloat_FromDouble(m, base.F64_sub(ak, al))
	a = m.M
	b = C
a:
	m.G0 = c + 16
	return b
g:
	Y = m.G28
	if f != Y {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = m.G28
	if Z != aa {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(r) {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(s) {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = ab * (1 - s&3)
	if t != 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto l
	}
	b = l0
	goto a
h:
	D = m.G28
	if d != D {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = E * (1 - g&3)
	if h != 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto p
	}
	b = l0
	goto a
m:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if H&1 == 0 {
		goto d
	}
	I = m.G29
	j = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto d
	}
	J = m.T0[k].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = J
	goto a
e:
	am = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	G = m.Env.PyFloat_FromDouble(m, base.F64_sub(am, e))
	a = m.M
	b = G
	goto a
o:
	e = base.F64_convert_i32_s(h)
	goto e
n:
	y = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(y, float64(-1)) != 0 {
		e = y
		goto e
	}
	F = m.Env.PyErr_Occurred(m)
	a = m.M
	if F == 0 {
		e = float64(-1)
		goto e
	}
	b = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	goto a
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if l == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto b
	}
	K = m.G37
	o = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if K != o {
		b = o
		goto a
	}
	L = m.G37
	p = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < p {
		goto b
	}
	N = m.G37
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = q
	if q != 0 {
		goto b
	}
	O = m.G37
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 45
	if l2 == 0 {
		goto q
	}
	P = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(P)
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	V = m.G12
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = m.Env.PyErr_Format(m, W, U+104678, c)
	a = m.M
	b = 0
	goto a
i:
	if l2 == 0 {
		goto r
	}
	ai = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
	a = m.M
	b = ai
	goto a
c:
	ah = Fn11828(m, l0, l1, l2)
	a = m.M
	b = ah
	goto a
f:
	af = m.G28
	w = *(*int32)(unsafe.Add(a, uint32(af)+48))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto c
	}
	ag = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = ag
	goto a
j:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ae&1 == 0 {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v <= 1073741823 {
		goto s
	}
	b = l0
	goto a
k:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ad = m.Env.PyLong_FromSsize_t(m, ac*(1-r&3)-t)
	a = m.M
	b = ad
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	b = l0
	goto a
r:
	aj = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	b = aj
	goto a
}
func Fn11942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 45565
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn11626(m, C+45543, 1336, C+2932)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[88])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+45565)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 45565
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn11604(m, d)
	a = m.M
	z = m.G1
	Fn11626(m, z+45543, 1338, z+2932)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn11943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, D, b, E, l, n, p, F, G, e, h, H, I, J, i, q int32
	var c, K, r, L, s, N, j, O, P, Q, t, u, R, d, S, v int32
	var T, w, U, V, g, x, y, z, f, A, B, C, k int32
	var W int64
	_, _ = J, Q
	o = 0
	D = m.G0
	b = D - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	E = m.G1
	W = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, j+104287, b)
	a = m.M
a:
	C = m.G1
	Fn11626(m, C+59243, 1340, C+2932)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if d == 0 {
		goto h
	}
	S = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[90])))
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	w = *(*int32)(unsafe.Add(a, uint32(T)+72))
	if w == 0 {
		goto k
	}
	U = m.T0[w].(func(*base.Module, int32, int32) int32)(m, d, v)
	a = m.M
	g = U
l:
	if g == 0 {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		f = g
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		k = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
m:
	R = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	d = R
	goto g
n:
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	K = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[89])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if s == 0 {
		goto m
	}
	N = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	d = N
	goto g
e:
	if l2 != 1 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		c = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
	c = i
	goto b
f:
	F = m.G1
	G = Fn11780(m, l3, l1+l2<<2, b+64, b+76, l2, l, F+59308)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G < 0 {
		goto n
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	H = m.G12
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+104287, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn11604(m, d)
	a = m.M
	z = m.G1
	Fn11626(m, z+59243, 1342, z+2932)
	a = m.M
	f = 0
	goto d
k:
	V = m.Env.PyObject_GetAttr(m, d, v)
	a = m.M
	g = V
	goto l
}
func Fn12695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var U, g, V, h, i, c, s, W, X, Y, t, Z, aa, u, v, w int32
	var j, ab, x, n, b, k, d, ac, ad, y, ae, o, z, p, A, B int32
	var q, r, C, D, af, ag, ah, E, F, G, H, I, J, K, l, L int32
	var N, ai, aj, ak, al, O, am, P, an, Q, ao, ap, f, R, aq, S int32
	var e, T int32
	_ = Y
	U = m.G0
	g = U - 16
	m.G0 = g
	V = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if V != 0 {
		T = 0
		goto i
	}
	h = 0
	if l2 == h {
		f = h
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if c != 0 {
		goto j
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 97487
	W = m.G38
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, s+7505, g)
	a = m.M
	f = 0
b:
	Fn12583(m, f)
	a = m.M
	R = 0
	Fn12583(m, R)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aq == R {
		e = h
		goto a
	}
	S = m.G1
	Fn12701(m)
	a = m.M
	Fn12602(m, S+26603, 17, S+2276)
	a = m.M
	e = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn12614(m, l0)
	a = m.M
	T = e
i:
	m.G0 = g + 16
	return T
j:
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G32
	if t == Z {
		goto k
	}
	aa = m.G31
	if t != aa {
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u <= 1073741823 {
		goto m
	}
	n = 0
	b = c
	k = 0
e:
	d = n
n:
	if k != 0 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ad = m.G32
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if ac != ad {
		goto p
	}
	if y <= d {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = *(*int32)(unsafe.Add(a, uint32(ae+d<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if z < 1073741824 {
		B = z
		q = o
		goto f
	}
	r = o
g:
	J = d + 1
	K = r
q:
	l = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = K
	if l == 0 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+87)))
	if ak&16 != 0 {
		d = J
		goto n
	}
	al = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < O {
		goto r
	}
	am = m.G10
	*(*int32)(unsafe.Add(a, uint32(am))) = O + 1
r:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	an = m.G10
	if 1073741823 < P {
		e = an
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	ao = m.G10
	if Q != 0 {
		e = ao
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	ap = m.G10
	e = ap
	goto a
l:
	w = 0
	j = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if j == w {
		f = w
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if x == 0 {
		f = j
		goto b
	}
	n = -1
	b = j
	k = x
	goto e
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	v = 0
	n = v
	b = c
	k = v
	goto e
c:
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
	G = m.G9
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < H {
		e = G
		goto a
	}
	I = m.G9
	*(*int32)(unsafe.Add(a, uint32(I))) = H + 1
	e = I
	goto a
o:
	C = m.T0[k].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if C != 0 {
		J = d
		K = C
		goto q
	}
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D == 0 {
		goto c
	}
	af = m.G23
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = Fn12625(m, D, ag)
	a = m.M
	if ah != 0 {
		goto s
	}
	f = b
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(q))) = B + 1
	r = q
	goto g
p:
	if y <= d {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+16+d<<2)))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < A {
		r = p
		goto g
	}
	B = A
	q = p
	goto f
s:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto c
}
