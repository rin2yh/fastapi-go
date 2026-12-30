//go:build !arm64 && !amd64

package p146

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p145"
	"unsafe"
)

func Fn234(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[0]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn235(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn288(m, l0, b+12)
	a = m.M
	if i == -1 {
		c = e
	} else {
		j = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = j
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			k = m.G5
			if 1073741823 < f {
				c = k
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				l = m.G5
				if g != 0 {
					c = l
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					n = m.G5
					c = n
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[2]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn513(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[4]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[5])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn758(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[6]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[7])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn836(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn1092(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[8])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[9])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn1093(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn1100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, ag, b, u, ah, v, q, w, ai, x, y, r, z, A, B, g int32
	var C, D, o, aj, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ak, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, c, al, k, ab, ac, f, ad, ae, l, n int32
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[10])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ak, l1, L)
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
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
r:
	if l2 == 6 {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	c = d
a:
	if e != 0 {
		k = e
		goto s
	}
	al = m.Env.PyImport_ImportModuleLevelObject(m, l0, ag, j, c, int32(0))
	a = m.M
	k = al
s:
	if c == 0 {
		f = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = k
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		l = f
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
t:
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
		goto u
	}
	return 0
i:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
w:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ai)
	a = m.M
	if x != 0 {
		goto x
	}
	y = 6
y:
	if x == -1 {
		goto z
	}
	r = y
A:
	if r == 0 {
		goto B
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto t
	}
j:
	v = -1
	goto k
v:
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
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		goto D
	}
	E = 0
E:
	p = E
C:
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
B:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto w
	}
	n = b
	goto d
x:
	y = 0
	goto y
z:
	r = 5
	goto A
D:
	E = -1
	goto E
u:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[11])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[11]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn1174(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn1607(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[13])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[13]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[14])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn1608(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn1786(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[15]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn1787(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, i, b, ag, ah, r, ai, aj, ak, d, A, al, am, an, j, ao int32
	var ap, B, C, k, l, D, E, F, aq, e, s, c, ar, G, as, t int32
	var H, u, I, J, v, w, at, K, L, g, x, N, O, au, av, aw int32
	var h, P, Q, R, S, T, f, n, ax, U, o, V, W, X, Y, p int32
	var Z, aa, ay, y, ab, az, aA, ac, q, ad, ae, z int32
	_ = an
	af = m.G0
	i = af - 16
	m.G0 = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ag {
	case 0:
		goto m
	case 1:
		goto n
	default:
		z = 0
	}
g:
	m.G0 = i + 16
	return z
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y
	if p == 0 {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Z {
		goto d
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aa
	if aa != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	ay = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	ab = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ab {
		ac = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 1
	az = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[17])))
	ac = aA
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if q == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto e
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ae
	if ae != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	z = ac
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	z = o
	goto g
a:
	Fn1787(m, f)
	a = m.M
	n = 0
	Fn1787(m, n)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ax == n {
		o = n
		goto b
	}
	U = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, U+26603, 468, U+1609)
	a = m.M
	o = n
	goto b
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto i
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	R = m.G5
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		o = R
		goto b
	}
	T = m.G5
	*(*int32)(unsafe.Add(a, uint32(T))) = S + 1
	o = T
	goto b
j:
	N = m.T0[x].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if N != 0 {
		V = L
		W = g
		X = x
		Y = N
		goto h
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		h = g
		goto c
	}
	au = m.G23
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = Fn1842(m, O, av)
	a = m.M
	if aw == 0 {
		f = g
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	h = g
	goto c
p:
	at = *(*int32)(unsafe.Add(a, uint32(k)+4))
	K = *(*int32)(unsafe.Add(a, uint32(at)+112))
	if K == 0 {
		f = k
		goto a
	}
	L = -1
	g = k
	x = K
	goto j
f:
	ar = m.G32
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != ar {
		goto q
	}
	if G <= e {
		h = c
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	t = *(*int32)(unsafe.Add(a, uint32(as+e<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H < 1073741824 {
		J = H
		v = t
		goto k
	}
	w = t
l:
	V = e + 1
	W = c
	X = 0
	Y = w
	goto h
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D
	if l2 == D {
		f = l
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if F != 0 {
		L = E
		g = l
		x = F
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = E
	s = aq
	c = l
	goto f
m:
	ah = m.G5
	if l2 == ah {
		goto r
	}
	r = 0
	if l2 == r {
		f = r
		goto a
	}
	ai = m.G1
	aj = m.G12
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	m.Env.PyErr_SetString(m, ak, ai+27013)
	a = m.M
	f = r
	goto a
r:
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d == 0 {
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(i))) = A + 97487
		al = m.G38
		am = *(*int32)(unsafe.Add(a, uint32(al)))
		an = m.Env.PyErr_Format(m, am, A+7505, i)
		a = m.M
		f = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = m.G32
	if j == ao {
		goto s
	}
	ap = m.G31
	if j != ap {
		goto t
	}
s:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		e = B
		s = j
		c = d
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	e = B
	s = j
	c = d
	goto f
t:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto p
	}
	f = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	w = v
	goto l
q:
	if G <= e {
		h = c
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+e<<2+16)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < I {
		w = u
		goto l
	}
	J = I
	v = u
	goto k
}
func Fn2064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[18]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2065(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[20])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[20]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2335(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2430(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[22])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[23])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2431(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[24])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[24]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[25])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2542(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[26]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[27])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2618(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2632(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[28]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[29])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2633(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[30])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[30]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2895(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[32])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[32]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[33])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2901(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[34])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[34]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2905(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[36]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[37])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn2990(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3048(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[38]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[39])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3049(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, U, o, V, p, q, r int32
	var W, s, t, X, Y, u, Z, v, w, aa, ab, x, y, ac, z, ad int32
	var A, ae, B, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, b int32
	var C, d, ar float64
	_ = ao
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G29
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	T = m.G28
	if e != T {
		goto l
	}
	U = m.G5
	if l1 == U {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = V * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G37
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G37
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G37
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G1
	S = m.G5
	Fn3208(m, l0, S, R+104201, l2)
	a = m.M
	b = 0
	goto a
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ar))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	if l2 == 0 {
		goto p
	}
	ap = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ap
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ac = m.G37
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ac != z {
		b = z
		goto a
	}
	ad = m.G37
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < A {
		goto c
	}
	ae = m.G37
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	if B != 0 {
		goto c
	}
	af = m.G37
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	if l2 == 0 {
		goto q
	}
	ag = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ag)
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+104678, c)
	a = m.M
	b = 0
	goto a
f:
	Z = m.G28
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto r
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = W * (1 - r&3)
	if s != 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto t
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
s:
	X = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = X
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
p:
	aq = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aq
	goto a
}
func Fn3359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[40]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[41])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3360(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[42]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[43])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3483(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[44]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3595(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[46]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[47])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3841(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn3971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[48]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[49])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn3972(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[50]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[51])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4034(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[52])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[52]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4179(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[54])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[54]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[55])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4328(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[56]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4632(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4751(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[58])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[58]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4752(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn4945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[60]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[61])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn4946(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5003(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[62]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[63])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5004(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[64]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5009(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[66]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5151(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[68]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[69])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5347(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[70]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5351(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[72]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[73])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5475(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[74]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[75])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5605(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[76]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[77])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5784(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn5872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[78]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[79])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn5873(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[80]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[81])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6178(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[82]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[83])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6246(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[84])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[84]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[85])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6414(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[86])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[86]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[87])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6492(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6618(m *base.Module, l0 int32) {
	a := m.M
	var Q, R, S, T, U, V, W, b, p, q, c, r, s, d, t, u int32
	var e, v, w, f, x, y, g, z, A, h, B, C, i, D, E, j int32
	var F, G, k, H, I, l, J, K, n, L, N, X, O, o, Y, P int32
	var Z int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+196))
	if R == 0 {
		goto a
	}
	S = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if S != 0 {
		goto a
	}
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if V != T+3539 {
		goto a
	}
	W = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if W != 0 {
		goto n
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[88])))
	if 7 < o {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if Y != 56 {
		goto o
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[88]))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(P+931060+o<<2+1064))) = l0
	return
n:
	return
o:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+160))
	m.T0[Z].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto n
}
func Fn6623(m *base.Module, l0 int32) {
	a := m.M
	var Q, R, S, T, U, V, W, b, p, q, c, r, s, d, t, u int32
	var e, v, w, f, x, y, g, z, A, h, B, C, i, D, E, j int32
	var F, G, k, H, I, l, J, K, n, L, N, X, O, o, Y, P int32
	var Z int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+196))
	if R == 0 {
		goto a
	}
	S = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if S != 0 {
		goto a
	}
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if V != T+3541 {
		goto a
	}
	W = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if W != 0 {
		goto n
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[89])))
	if 7 < o {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if Y != 56 {
		goto o
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[89]))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(P+931060+o<<2+1100))) = l0
	return
n:
	return
o:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+160))
	m.T0[Z].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto n
}
func Fn6737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[90])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[90]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[91])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6738(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn6903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[92])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[92]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[93])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn6904(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[94])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[94]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7048(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[96])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[96]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7207(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7347(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[98])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[98]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[99])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7348(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[100])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[100]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[101])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7557(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[102]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[103])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7673(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[104])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[104]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[105])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn7793(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn7936(m *base.Module, l0 int32) {
	a := m.M
	var Q, R, S, T, U, V, W, b, p, q, c, r, s, d, t, u int32
	var e, v, w, f, x, y, g, z, A, h, B, C, i, D, E, j int32
	var F, G, k, H, I, l, J, K, n, L, N, X, O, o, Y, P int32
	var Z int32
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+196))
	if R == 0 {
		goto a
	}
	S = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if S != 0 {
		goto a
	}
	T = m.G2
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if V != T+4301 {
		goto a
	}
	W = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if W != 0 {
		goto n
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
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
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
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
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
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
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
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
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = y
	if y != 0 {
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
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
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
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto j
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto k
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto l
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < L {
		goto m
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = N
	if N != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	X = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[106])))
	if 7 < o {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(O)+16))
	if Y != 56 {
		goto o
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106]))) = o + 1
	*(*int32)(unsafe.Add(a, uint32(P+939252+o<<2+1744))) = l0
	return
n:
	return
o:
	Z = *(*int32)(unsafe.Add(a, uint32(O)+160))
	m.T0[Z].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto n
}
func Fn8066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[107])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[107]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[108])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8067(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, ag, b, u, ah, v, q, w, ai, x, y, r, z, A, B, g int32
	var C, D, o, aj, E, p, F, G, h, i, H, I, s, J, K, e int32
	var t, j, d, L, ak, N, O, P, Q, R, S, T, U, V, W, X int32
	var Y, Z, aa, c, al, k, ab, ac, f, ad, ae, l, n int32
	af = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[109])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah != 0 {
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
	ak = *(*int32)(unsafe.Add(a, uint32(d)+12))
	base.MemoryCopy(m, ak, l1, L)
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
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = U + 1
p:
	if l2 == 4 {
		c = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < W {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = W + 1
q:
	if l2 == 5 {
		c = d
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = Y + 1
r:
	if l2 == 6 {
		c = d
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa + 1
	c = d
a:
	if e != 0 {
		k = e
		goto s
	}
	al = m.Env.PyImport_ImportModuleLevelObject(m, l0, ag, j, c, int32(0))
	a = m.M
	k = al
s:
	if c == 0 {
		f = k
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		f = k
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	ad = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ad {
		l = f
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ae
	if ae != 0 {
		l = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto b
t:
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
		goto u
	}
	return 0
i:
	if l1 == 0 {
		goto v
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
w:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, ai)
	a = m.M
	if x != 0 {
		goto x
	}
	y = 6
y:
	if x == -1 {
		goto z
	}
	r = y
A:
	if r == 0 {
		goto B
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto t
	}
j:
	v = -1
	goto k
v:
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
		goto C
	}
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj != 0 {
		goto D
	}
	E = 0
E:
	p = E
C:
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
B:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto w
	}
	n = b
	goto d
x:
	y = 0
	goto y
z:
	r = 5
	goto A
D:
	E = -1
	goto E
u:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8397(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, c, e, E, F, f, G, g, h, H, I, J, K, i, j, L int32
	var N, k, O, l, P, n, Q, R, S, T, U, o, V, p, q, r int32
	var W, s, t, X, Y, u, Z, v, w, aa, ab, x, y, ac, z, ad int32
	var A, ae, B, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, b int32
	var C, d, ar float64
	_ = ao
	D = m.G0
	c = D - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	E = m.G29
	if e != E {
		goto g
	}
	F = m.G5
	if l1 == F {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = G * (1 - f&3)
	if g != 0 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto k
	}
	b = l0
a:
	m.G0 = c + 16
	return b
g:
	T = m.G28
	if e != T {
		goto l
	}
	U = m.G5
	if l1 == U {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(o) {
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = V * (1 - o&3)
	if p != 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= 1073741823 {
		goto o
	}
	b = l1
	goto a
h:
	J = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+48))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	L = m.G37
	N = m.G5
	k = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, N)
	a = m.M
	if L != k {
		b = k
		goto a
	}
	O = m.G37
	l = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < l {
		goto b
	}
	P = m.G37
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = n
	if n != 0 {
		goto b
	}
	Q = m.G37
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
b:
	R = m.G1
	S = m.G5
	Fn8335(m, l0, S, R+104201, l2)
	a = m.M
	b = 0
	goto a
e:
	ar = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	I = m.Env.PyFloat_FromDouble(m, base.F64_add(d, ar))
	a = m.M
	b = I
	goto a
j:
	d = base.F64_convert_i32_s(g)
	goto e
i:
	C = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(C, float64(-1)) != 0 {
		d = C
		goto e
	}
	H = m.Env.PyErr_Occurred(m)
	a = m.M
	if H == 0 {
		d = float64(-1)
		goto e
	}
	b = 0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	b = l0
	goto a
l:
	if l2 == 0 {
		goto p
	}
	ap = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = ap
	goto a
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(ab)+48))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto c
	}
	ac = m.G37
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ac != z {
		b = z
		goto a
	}
	ad = m.G37
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < A {
		goto c
	}
	ae = m.G37
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = B
	if B != 0 {
		goto c
	}
	af = m.G37
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 43
	if l2 == 0 {
		goto q
	}
	ag = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(ag)
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	am = m.G12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, al+104678, c)
	a = m.M
	b = 0
	goto a
f:
	Z = m.G28
	v = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if v == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w == 0 {
		goto d
	}
	aa = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = aa
	goto a
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if Y&1 == 0 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u <= 1073741823 {
		goto r
	}
	b = l0
	goto a
n:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(r) {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	s = W * (1 - r&3)
	if s != 0 {
		goto s
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t <= 1073741823 {
		goto t
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
	b = l1
	goto a
s:
	X = m.Env.PyLong_FromSsize_t(m, s+p)
	a = m.M
	b = X
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = t + 1
	b = l0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
	b = l0
	goto a
p:
	aq = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aq
	goto a
}
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[110])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[110]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[111])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8439(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[112])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[112]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[113])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8808(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn8976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[114]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[115])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn8977(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[116])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[116]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[117])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9036(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9052(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[118]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9053(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9341(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[120])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[120]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[121])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9342(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[122])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[122]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[123])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9473(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn9479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[124])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[124]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[125])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn9480(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+97490)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+59308)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+33273)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+89479, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+40976)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+94858, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+7378)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+94884, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+15923)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+94162, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, n, o, r, p, J, K, e, h, L, N, O, i int32
	var s, c, t, u, P, Q, d, v, w, R, x, S, y, T, j, U int32
	var V, W, z, A, X, g, k, B, C, D, f, E, F, G, l int32
	var Y int64
	_, _ = O, W
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104287, b)
	a = m.M
a:
	G = m.G1
	Fn12032(m, G+59184, 360, G+2742)
	a = m.M
	l = 0
e:
	m.G0 = b + 64
	return l
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		l = f
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto e
c:
	D = m.G1
	Fn12032(m, D+59184, 362, D+2742)
	a = m.M
	f = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto l
	}
	if 1073741823 < k {
		f = g
		goto b
	}
	B = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
m:
	X = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	g = X
	goto h
n:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Q, b+56, int32(-2147483647), u)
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
	if d == 0 {
		goto c
	}
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[128])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if y == 0 {
		goto m
	}
	T = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	g = T
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	p = 0
	J = m.G1
	K = Fn12116(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, J+59308, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < p {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 59308
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
l:
	if 1073741823 < k {
		goto c
	}
	C = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, n, o, r, p, J, K, e, h, L, N, O, i int32
	var s, c, t, u, P, Q, d, v, w, R, x, S, y, T, j, U int32
	var V, W, z, A, X, g, k, B, C, D, f, E, F, G, l int32
	var Y int64
	_, _ = O, W
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 3613
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104287, b)
	a = m.M
a:
	G = m.G1
	Fn12032(m, G+3594, 364, G+2742)
	a = m.M
	l = 0
e:
	m.G0 = b + 64
	return l
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		l = f
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto e
c:
	D = m.G1
	Fn12032(m, D+3594, 366, D+2742)
	a = m.M
	f = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto l
	}
	if 1073741823 < k {
		f = g
		goto b
	}
	B = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
m:
	X = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	g = X
	goto h
n:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Q, b+56, int32(-2147483647), u)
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
	if d == 0 {
		goto c
	}
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[129])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if y == 0 {
		goto m
	}
	T = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	g = T
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	p = 0
	J = m.G1
	K = Fn12116(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, J+3613, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < p {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 3613
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
l:
	if 1073741823 < k {
		goto c
	}
	C = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn12158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, n, o, r, p, J, K, e, h, L, N, O, i int32
	var s, c, t, u, P, Q, d, v, w, R, x, S, y, T, j, U int32
	var V, W, z, A, X, g, k, B, C, D, f, E, F, G, l int32
	var Y int64
	_, _ = O, W
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 18234
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104287, b)
	a = m.M
a:
	G = m.G1
	Fn12032(m, G+18215, 368, G+2742)
	a = m.M
	l = 0
e:
	m.G0 = b + 64
	return l
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		l = f
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto e
c:
	D = m.G1
	Fn12032(m, D+18215, 370, D+2742)
	a = m.M
	f = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto l
	}
	if 1073741823 < k {
		f = g
		goto b
	}
	B = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
m:
	X = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	g = X
	goto h
n:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Q, b+56, int32(-2147483647), u)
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
	if d == 0 {
		goto c
	}
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[130])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if y == 0 {
		goto m
	}
	T = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	g = T
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	p = 0
	J = m.G1
	K = Fn12116(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, J+18234, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < p {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 18234
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
l:
	if 1073741823 < k {
		goto c
	}
	C = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn12159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, H, b, I, n, o, r, p, J, K, e, h, L, N, O, i int32
	var s, c, t, u, P, Q, d, v, w, R, x, S, y, T, j, U int32
	var V, W, z, A, X, g, k, B, C, D, f, E, F, G, l int32
	var Y int64
	_, _ = O, W
	q = 0
	H = m.G0
	b = H - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	I = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	if l3 == q {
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
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 41906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 104833
	U = m.G12
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, j+104287, b)
	a = m.M
a:
	G = m.G1
	Fn12032(m, G+41887, 372, G+2742)
	a = m.M
	l = 0
e:
	m.G0 = b + 64
	return l
b:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		l = f
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		l = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	goto e
c:
	D = m.G1
	Fn12032(m, D+41887, 374, D+2742)
	a = m.M
	f = 0
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if g == 0 {
		goto l
	}
	if 1073741823 < k {
		f = g
		goto b
	}
	B = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		f = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = g
	goto b
m:
	X = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	g = X
	goto h
n:
	if e == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
o:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	P = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, Q, b+56, int32(-2147483647), u)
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
	if d == 0 {
		goto c
	}
	R = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[131])))
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(S)+72))
	if y == 0 {
		goto m
	}
	T = m.T0[y].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	g = T
	goto h
f:
	if l2 != 1 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	c = i
	goto d
g:
	p = 0
	J = m.G1
	K = Fn12116(m, l3, l1+l2<<2, b+56, p, b+52, l2, n, J+41906, p)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K < p {
		goto n
	}
	if l2 != 0 {
		c = e
		goto d
	}
	if e != 0 {
		c = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 41906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 104833
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, h+104287, b+32)
	a = m.M
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = r + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	goto g
l:
	if 1073741823 < k {
		goto c
	}
	C = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
