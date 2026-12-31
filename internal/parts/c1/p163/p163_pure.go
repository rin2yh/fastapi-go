//go:build !arm64 && !amd64

package p163

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p162"
	"unsafe"
)

func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn709(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn708(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn932(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn931(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1021(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, k, f, B, l, C, D, b, n, d, E, g, h, o, F, p int32
	var i, q, G, H, r, s, I, J, K, L, N, O, P, t, Q, R int32
	var j, u, v, w, c, S, x, y, z, e int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	l = *(*int32)(unsafe.Add(a, uint32(B)+72))
	if l == 0 {
		goto f
	}
	C = m.T0[l].(func(*base.Module, int32, int32) int32)(m, f, k)
	a = m.M
	b = C
g:
	n = -1
	if b == 0 {
		e = n
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = m.G31
	if d == E {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if g != 0 {
		goto h
	}
	h = d
i:
	if h == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	F = m.G31
	if o != F {
		h = o
		goto i
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = J & -113
	c = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if S == 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		e = x
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		e = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
f:
	D = m.Env.PyObject_GetAttr(m, f, k)
	a = m.M
	b = D
	goto g
a:
	return e
c:
	K = m.G22
	if d == K {
		goto k
	}
	L = m.G22
	N = m.Env.PyType_IsSubtype(m, d, L)
	a = m.M
	if N == 0 {
		c = b
		goto b
	}
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if P&32 != 0 {
		c = b
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		c = b
		goto b
	}
	Q = m.G5
	if t == Q {
		c = b
		goto b
	}
	R = m.G1
	j = 0
	u = m.Env.PyCMethod_New(m, R+722344, b, j, j)
	a = m.M
	if u == j {
		e = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	c = u
	goto b
h:
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if p < 1 {
		goto c
	}
	i = g + 16
	q = p
l:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	H = m.G31
	if G == H {
		goto d
	}
	r = q + -1
	if r == 0 {
		goto c
	}
	i = i + 4
	q = r
	goto l
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	e = 0
	goto a
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1240(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1239(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1414(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1413(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1515(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1514(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1594(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1593(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1710(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1709(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1818(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1817(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn1883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn1887(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn1886(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2005(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2004(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2186(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2185(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2364(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2363(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2550(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2549(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2700(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2699(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn2889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn2893(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn2892(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1495 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3008(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[0])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3015(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3014(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3147(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1565 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3148(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[1])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3155(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3154(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3244(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+68852)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	b = m.Env.X_PyObject_GC_New(m, k)
	a = m.M
	if b == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn3283(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, b, s, t, i, u, v, w, x, j, k, y, z, c, A int32
	var h, B, C, D, E, l, F, n, o, G, H, d, I, J, K, L int32
	var e, p, q, f int32
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if s == g {
		goto d
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = m.G34
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if v == u {
		goto e
	}
	j = 58629
f:
	m.Env.PyErr_SetString(m, x, i+j)
	a = m.M
	f = g
a:
	m.G0 = b + 16
	return f
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto g
	}
	y = m.G5
	z = Fn3249(m, l0, k, y, b+8)
	a = m.M
	e = z
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 1 {
		goto h
	}
	f = q
	goto a
e:
	j = 58657
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto i
	}
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	if h != B {
		goto j
	}
	C = Fn3283(m, c)
	a = m.M
	d = C
b:
	if d != 0 {
		goto k
	}
	I = Fn3250(m, l0, b+8)
	a = m.M
	e = I
	goto c
i:
	K = m.G5
	L = Fn3251(m, l0, K, b+8, 0)
	a = m.M
	e = L
	goto c
j:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[2])))
	if h != E {
		goto l
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	F = m.G5
	n = Fn3248(m, c, F, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 1 {
		goto m
	}
	d = o
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(h)+112))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = H
	goto b
m:
	Fn3255(m, n, o, 0)
	a = m.M
	d = l
	goto b
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	f = d
	goto a
h:
	Fn3255(m, e, q, 1)
	a = m.M
	f = p
	goto a
}
func Fn3338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1658 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3339(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3348(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3347(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1754 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3494(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3504(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3503(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1845 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3648(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[7])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3655(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3654(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn3760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+1941 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3761(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[8])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2012 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn3970(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn3978(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn3977(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn4136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2156 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4137(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn4140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4144(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4143(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn4293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2226 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4294(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn4299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4302(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4301(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn4446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2331 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4447(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[12])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn4452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4455(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4454(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2420 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4582(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[13])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn4585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4588(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4587(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn4916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2550 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn4917(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn4927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn4930(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn4929(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2793 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5118(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5127(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5126(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2839 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5271(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[16])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5279(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5278(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2912 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5345(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[17])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5351(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5350(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	b = 0
a:
	return b
}
func Fn5476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+2958 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5477(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[18])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5483(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5482(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3032 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5562(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[19])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5569(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5568(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3069 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5683(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5690(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5689(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3134 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5815(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5826(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5825(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn5934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3221 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn5935(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn5938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn5941(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn5940(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3282 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6036(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[23])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn6043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn6046(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn6045(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn6145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3336 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6146(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[24])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn6149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn6152(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn6151(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn6592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	b = 0
a:
	return b
}
func Fn6679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+3506 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn6680(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[25])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn6688(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn6692(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn6691(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, c, x, y, z, h, A, B, C, D, i, e, E, j, F, G int32
	var b, k, l, n, H, I, o, p, f, q, r, s, d, J, t, u int32
	var g, v int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if x != 0 {
		v = 0
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	z = m.G5
	if l2 == z {
		goto e
	}
	h = 246
	if l2 == 0 {
		d = h
		goto a
	}
	A = m.G1
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	m.Env.PyErr_SetString(m, C, A+68759)
	a = m.M
	d = h
a:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if J != 0 {
		goto f
	}
	g = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	v = g
d:
	m.G0 = c + 16
	return v
e:
	D = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[26])))
	e = *(*int32)(unsafe.Add(a, uint32(y)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+4))
	j = *(*int32)(unsafe.Add(a, uint32(E)+72))
	if j == 0 {
		goto g
	}
	F = m.T0[j].(func(*base.Module, int32, int32) int32)(m, e, i)
	a = m.M
	b = F
h:
	k = 247
	if b == 0 {
		d = k
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
i:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	o = m.Env.PyObject_VectorcallMethod(m, I, c+8, int32(-2147483647), n)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto b
	}
	f = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		r = f
		goto j
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q
j:
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	if o != 0 {
		g = o
		goto c
	}
	d = k
	goto a
g:
	G = m.Env.PyObject_GetAttr(m, e, i)
	a = m.M
	b = G
	goto h
f:
	t = 0
	Fn6696(m, t)
	a = m.M
	u = m.G1
	Fn6255(m, u+91412, d, u+2714)
	a = m.M
	g = t
	goto c
}
func Fn7106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4000 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7107(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[28])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7113(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7112(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4089 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7259(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[29])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7265(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7264(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4183 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7416(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[30])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7422(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7421(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4268 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7543(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7549(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7548(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4333 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7597(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[32])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4366 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7663(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[33])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7670(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7669(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4407 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7778(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[34])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7784(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7783(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn7883(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, b, s, t, i, u, v, w, x, j, k, y, z, c, A int32
	var h, B, C, D, E, l, F, n, o, G, H, d, I, J, K, L int32
	var e, p, q, f int32
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if s == g {
		goto d
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = m.G34
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if v == u {
		goto e
	}
	j = 58629
f:
	m.Env.PyErr_SetString(m, x, i+j)
	a = m.M
	f = g
a:
	m.G0 = b + 16
	return f
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto g
	}
	y = m.G5
	z = Fn7849(m, l0, k, y, b+8)
	a = m.M
	e = z
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 1 {
		goto h
	}
	f = q
	goto a
e:
	j = 58657
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto i
	}
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	if h != B {
		goto j
	}
	C = Fn7883(m, c)
	a = m.M
	d = C
b:
	if d != 0 {
		goto k
	}
	I = Fn7850(m, l0, b+8)
	a = m.M
	e = I
	goto c
i:
	K = m.G5
	L = Fn7851(m, l0, K, b+8, 0)
	a = m.M
	e = L
	goto c
j:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[36])))
	if h != E {
		goto l
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	F = m.G5
	n = Fn7848(m, c, F, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 1 {
		goto m
	}
	d = o
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(h)+112))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = H
	goto b
m:
	Fn7855(m, n, o, 0)
	a = m.M
	d = l
	goto b
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	f = d
	goto a
h:
	Fn7855(m, e, q, 1)
	a = m.M
	f = p
	goto a
}
func Fn7954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4483 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn7955(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn7963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn7966(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn7965(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4589 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8087(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn8093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn8096(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn8095(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn8217(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, r, b, s, t, i, u, v, w, x, j, k, y, z, c, A int32
	var h, B, C, D, E, l, F, n, o, G, H, d, I, J, K, L int32
	var e, p, q, f int32
	g = 0
	r = m.G0
	b = r - 16
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if s == g {
		goto d
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = m.G34
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if v == u {
		goto e
	}
	j = 58629
f:
	m.Env.PyErr_SetString(m, x, i+j)
	a = m.M
	f = g
a:
	m.G0 = b + 16
	return f
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto g
	}
	y = m.G5
	z = Fn8183(m, l0, k, y, b+8)
	a = m.M
	e = z
c:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 1 {
		goto h
	}
	f = q
	goto a
e:
	j = 58657
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto i
	}
	A = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[39])))
	if h != B {
		goto j
	}
	C = Fn8217(m, c)
	a = m.M
	d = C
b:
	if d != 0 {
		goto k
	}
	I = Fn8184(m, l0, b+8)
	a = m.M
	e = I
	goto c
i:
	K = m.G5
	L = Fn8185(m, l0, K, b+8, 0)
	a = m.M
	e = L
	goto c
j:
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	if h != E {
		goto l
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	F = m.G5
	n = Fn8182(m, c, F, b+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n != 1 {
		goto m
	}
	d = o
	goto b
l:
	G = *(*int32)(unsafe.Add(a, uint32(h)+112))
	H = m.T0[G].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = H
	goto b
m:
	Fn8189(m, n, o, 0)
	a = m.M
	d = l
	goto b
k:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(J)
	f = d
	goto a
h:
	Fn8189(m, e, q, 1)
	a = m.M
	f = p
	goto a
}
func Fn8230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	b = 0
a:
	return b
}
func Fn8286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	b = 0
a:
	return b
}
func Fn8368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4678 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8369(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[41])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn8375(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn8374(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn8441(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, h, l, C, n, o, b, D, E, p, q, r, s, c, j, t int32
	var F, d, G, H, I, J, K, i, u, v, e, w, x, y, z, A int32
	var B, f int32
	var g int64
	_ = D
	k = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	if l < 1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if C != 40 {
		goto c
	}
	n = m.G1
	o = l + -1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43]))) = o
	b = *(*int32)(unsafe.Add(a, uint32(n+981924+o<<2)+2996))
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	D = m.Env.PyObject_Init(m, b, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
f:
	F = m.G2
	d = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	i = Fn8394(m, G, F+4691, H, c, I, J, K)
	a = m.M
	if i == 0 {
		e = c
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		f = i
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		A = c
		B = i
		goto d
	}
	f = i
a:
	return f
d:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	f = B
	goto a
b:
	w = m.G1
	Fn8166(m, w+7382, 313, w+1010)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		f = 0
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	z = 0
	if y != 0 {
		f = z
		goto a
	}
	A = e
	B = z
	goto d
c:
	E = *(*int32)(unsafe.Add(a, uint32(h)+152))
	p = m.T0[E].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if p != 0 {
		c = p
		goto e
	}
	q = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < r {
		e = q
		goto b
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = r + 1
	e = s
	goto b
}
func Fn8572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4878 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8573(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[48])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn8576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn8579(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn8578(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn8736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+4949 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn8737(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[49])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn8747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn8750(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn8749(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5101 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9073(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[50])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9080(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9079(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	b = 0
a:
	return b
}
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	b = 0
a:
	return b
}
func Fn9406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5317 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9407(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[51])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9413(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9412(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5459 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9558(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[52])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9567(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9566(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9674(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5497 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9675(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[53])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9681(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9680(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5575 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9853(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[54])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9860(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9859(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn9935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5650 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn9936(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[55])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn9939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn9942(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn9941(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5687 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10029(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[56])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10035(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10034(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5740 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10180(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[57])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10191(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10190(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5882 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10450(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[58])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10459(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10458(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+5978 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10578(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[59])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10590(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10589(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6013 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10653(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[60])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6046 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10725(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[61])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10733(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10732(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn10980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6137 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn10981(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[62])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn10988(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn10987(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6375 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11206(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[63])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11212(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11211(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6423 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11299(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[64])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11305(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11304(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6469 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11380(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[65])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11386(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11385(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6525 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11477(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[66])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11484(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11483(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6586 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11603(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[67])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11611(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11610(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6658 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11689(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[68])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11695(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11694(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6705 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn11767(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[69])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn11774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn11777(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn11776(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn12034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+6791 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12035(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[70])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn12040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn12043(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn12042(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn12356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7068 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12357(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn12364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn12368(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn12367(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn12472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7115 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12473(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn12480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn12483(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn12482(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
func Fn12540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, b int32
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
	b = 0
a:
	return b
}
func Fn12573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, v, w, x, y, z, d, A, e, h, f, i, B, C int32
	var j, g, k, D, l, E, F, G, n, H, I, J, c, o, p, b int32
	var K, L, N, q, r int32
	if l1 == 0 {
		s = m.G1
		t = m.G16
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		m.Env.PyErr_SetString(m, u, s+77557)
		a = m.M
		return -1
	}
	v = m.G5
	if l1 == v {
		goto e
	}
	w = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if w == 0 {
		x = m.G1
		y = m.G16
		z = *(*int32)(unsafe.Add(a, uint32(y)))
		m.Env.PyErr_SetString(m, z, x+68519)
		a = m.M
		return -1
	}
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G22
	if d == A {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+172))
	if e == 0 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h < 1 {
		goto a
	}
	f = e + 16
	i = h
g:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	C = m.G22
	if B == C {
		goto c
	}
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		goto g
	}
a:
	J = m.G5
	if l1 == J {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	b = m.Env.PyObject_GenericGetDict(m, l0, int32(0))
	a = m.M
	if b != 0 {
		goto h
	}
	return -1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l)+8)))
	if F&32 != 0 {
		n = 0
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = G
i:
	H = m.G2
	if E != H+7165 {
		goto a
	}
	if n != l0 {
		goto a
	}
	I = Fn12574(m, l0, 0)
	a = m.M
	return I
f:
	g = d
j:
	if g == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)+128))
	D = m.G22
	if k != D {
		g = k
		goto j
	}
	goto c
h:
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[73])))
	N = m.Env.PyDict_SetItem(m, b, L, l1)
	a = m.M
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
	return N
}
func Fn12580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var D, c, E, F, k, l, n, e, o, p, f, g, d, G, q, H int32
	var h, r, s, t, i, u, I, v, w, J, x, K, y, z, A, j int32
	var L, B, N, O, C, P, Q, R, S, T, b int32
	_ = S
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = m.G33
	if E != F {
		goto d
	}
	k = -1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != k {
		e = l
		goto e
	}
	n = m.Env.PyObject_Hash(m, l0)
	a = m.M
	if n == -1 {
		b = k
		goto a
	}
	e = n
e:
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == 0 {
		goto c
	}
	p = o
	f = l2 + 4
	g = l2 - l1
f:
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	G = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e != G {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != H {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+16))
	r = 2
	s = 7
	t = int32(uint32(h)>>(uint(r)%32)) & s
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t != int32(uint32(i)>>(uint(r)%32))&s {
		goto b
	}
	if h&32 == 0 {
		goto g
	}
	if h&64 != 0 {
		goto h
	}
	u = 28
i:
	v = d + u
j:
	if i&32 == 0 {
		goto k
	}
	if i&64 != 0 {
		goto l
	}
	w = 28
m:
	x = l0 + w
n:
	K = m.Env.Memcmp(m, v, x, t*q)
	a = m.M
	if K != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g >> 2
	b = 1
a:
	m.G0 = c + 16
	return b
d:
	T = Fn12583(m, l0, l1, l2, l3, l4)
	a = m.M
	b = T
	goto a
c:
	A = 0
	if l1 == l2 {
		b = A
		goto a
	}
	j = l1
o:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	B = *(*int32)(unsafe.Add(a, uint32(L)))
	N = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if e != N {
		goto p
	}
	O = Fn12582(m, B, l0)
	a = m.M
	if O != 0 {
		goto q
	}
p:
	C = j + 4
	if C != l2 {
		j = C
		goto o
	}
	b = A
	goto a
b:
	y = 4
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if z != 0 {
		p = z
		f = f + y
		g = g + y
		goto f
	}
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(d)+28))
	v = I
	goto j
h:
	u = 20
	goto i
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	x = J
	goto n
l:
	w = 20
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	P = m.G1
	Q = m.G16
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = m.Env.PyErr_Format(m, R, P+107734, c)
	a = m.M
	b = -1
	goto a
}
