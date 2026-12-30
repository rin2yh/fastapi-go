//go:build !arm64 && !amd64

package p145

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p144"
	"unsafe"
)

func Fn373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, e, d, f, g, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	b = m.T0[i].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+16))
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c
		e = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = d
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
		}
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return 0
	}
	return -1
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, y, b, z, e, p, j, q, k, A, B, l, C, D, E, f int32
	var F, G, H, n, r, c, s, g, t, u, h, I, J, K, i, v int32
	var w, x, d int32
	var L int64
	_, _ = H, K
	o = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == o {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11808
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn265(m, x+11733, 383, x+1573)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto i
	}
	s = m.G1
	Fn265(m, s+11733, 385, s+1573)
	a = m.M
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	C = m.G1
	D = Fn393(m, l3, p, b+64, l, b+76, l2, e, C+11808, l)
	a = m.M
	if D < l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 11808
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	A = m.G1
	B = Fn393(m, l3, p, b+64, k, b+76, l2, e, A+11808, k)
	a = m.M
	if k <= B {
		goto d
	}
	goto c
	goto c
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn942(m, u+64116, 136, u+1742)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1153(m, l3, l, b+64, b+76, l2, d, z+64134)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1153(m, l3, l, b+64, b+76, l2, d, x+64134)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 64134
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn942(m, u+64116, 141, u+1742)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1153(m, l3, l, b+64, b+76, l2, d, z+64134)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 64134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1153(m, l3, l, b+64, b+76, l2, d, x+64134)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn942(m, u+46934, 878, u+1742)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn1153(m, l3, l, b+64, b+76, l2, d, z+46964)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn1153(m, l3, l, b+64, b+76, l2, d, x+46964)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn942(m, w+46889, 923, w+1742)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn942(m, t+46889, 924, t+1742)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn1153(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+46964)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn942(m, w+46842, 967, w+1742)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn942(m, t+46842, 968, t+1742)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn1153(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+46964)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46964
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn1279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn942(m, w+81865, 982, w+1742)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn942(m, t+81865, 983, t+1742)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[4])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn1153(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+81993)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, z, b, A, j, k, p, l, B, C, d, f, D, E, F, g int32
	var q, c, G, H, r, h, I, J, K, s, t, u, v, w, L, n int32
	var i, x, y, e int32
	var N int64
	_, _ = F, K
	o = 0
	z = m.G0
	b = z - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	A = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == o {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	y = m.G1
	Fn1535(m, y+82688, 357, y+1545)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	if 1073741823 < n {
		e = i
		goto b
	}
	x = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		e = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = i
	goto b
i:
	v = m.Env.PyObject_Str(m, c)
	a = m.M
	if v != 0 {
		goto j
	}
	w = m.G1
	Fn1535(m, w+82688, 358, w+1545)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	n = L
	i = v
	goto f
k:
	u = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	n = u
	i = c
	goto f
l:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = m.G14
	if G != H {
		goto i
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if r <= 1073741823 {
		goto k
	}
	e = c
	goto b
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto c
e:
	l = 0
	B = m.G1
	C = Fn1673(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, B+84038, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C < l {
		goto l
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	D = m.G15
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, y, b, z, e, p, j, q, k, A, B, l, C, D, E, f int32
	var F, G, H, n, r, c, s, g, t, u, h, I, J, K, i, v int32
	var w, x, d int32
	var L int64
	_, _ = H, K
	o = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	z = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == o {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	p = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 11138
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn1535(m, x+11109, 442, x+1545)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	c = m.Env.PySet_New(m, int32(0))
	a = m.M
	if c != 0 {
		goto i
	}
	s = m.G1
	Fn1535(m, s+11109, 446, s+1545)
	a = m.M
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		d = c
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto d
f:
	l = 0
	C = m.G1
	D = Fn1673(m, l3, p, b+64, l, b+76, l2, e, C+11138, l)
	a = m.M
	if D < l {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 11138
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	F = m.G15
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	k = 0
	A = m.G1
	B = Fn1673(m, l3, p, b+64, k, b+76, l2, e, A+11138, k)
	a = m.M
	if k <= B {
		goto d
	}
	goto c
	goto c
}
func Fn1761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, C, b, D, k, l, s, n, E, F, d, f, G, H, I, g int32
	var t, c, J, o, u, h, K, L, N, v, w, O, P, Q, i, x int32
	var y, p, q, j, z, A, B, e int32
	var R int64
	_, _ = I, N
	r = 0
	C = m.G0
	b = C - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	D = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == r {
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
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46751
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	B = m.G1
	Fn1535(m, B+46722, 621, B+1545)
	a = m.M
	e = 0
b:
	m.G0 = b + 80
	return e
f:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		e = j
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		e = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = j
	goto b
g:
	if c == 0 {
		e = q
		goto b
	}
	j = q
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
	q = p
	goto g
k:
	O = m.G47
	P = m.G10
	Q = m.G9
	if c == O {
		goto l
	}
	i = P
m:
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		q = i
		goto g
	}
	y = x
	p = i
	goto h
n:
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	J = m.G9
	if c != J {
		goto k
	}
	o = m.G9
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	if u < 1073741824 {
		y = u
		p = o
		goto h
	}
	j = o
	goto f
d:
	if l2 != 1 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	c = g
	goto c
e:
	n = 0
	E = m.G1
	F = Fn1673(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, E+46751, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F < n {
		goto n
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46751
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	G = m.G15
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, f+99579, b+32)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = s + 1
o:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
l:
	i = Q
	goto m
}
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2141(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, h, p, N, q, r, d, O, P, s, t, u, v, c, w, e int32
	var i, j, k, l, Q, b, R, x, n, y, z, A, B, C, D, f int32
	var E, F, G, H, I, J, g int32
	var K, L int64
	_ = O
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[7])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if p < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 20 {
		goto c
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = r
	d = *(*int32)(unsafe.Add(a, uint32(q+852068+r<<2)+364))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(d))) = K
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = w + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1102
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = A + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		g = b
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D == 0 {
		I = b
		J = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	g = I
	goto a
b:
	E = m.G1
	Fn2060(m, E+24277, 38, E+2057)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		g = 0
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	H = 0
	if G != 0 {
		g = H
		goto a
	}
	I = H
	J = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	s = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if s != 0 {
		c = s
		goto i
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto b
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto b
}
func Fn2206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var S, b, e, c, s, t, u, f, g, h, T, j, U, v, V, w int32
	var W, k, x, y, z, l, n, X, A, B, d, C, D, i, o, E int32
	var Y, Z, aa, F, G, H, I, J, ab, ac, ad, ae, K, L, N, O int32
	var p, q, P, Q, R, af, r int32
	_ = af
	S = m.G0
	b = S - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	c = m.Env.PyMem_Malloc(m, (e+l3)<<2)
	a = m.M
	if c == 0 {
		goto f
	}
	if l3 == 0 {
		goto b
	}
	s = l3 & 3
	if uint32(l3) < 4 {
		x = 0
		goto g
	}
	t = 0
	u = t
	f = t
h:
	g = c + f
	h = l2 + f
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	j = 4
	U = *(*int32)(unsafe.Add(a, uint32(h+j)))
	*(*int32)(unsafe.Add(a, uint32(g+j))) = U
	v = 8
	V = *(*int32)(unsafe.Add(a, uint32(h+v)))
	*(*int32)(unsafe.Add(a, uint32(g+v))) = V
	w = 12
	W = *(*int32)(unsafe.Add(a, uint32(h+w)))
	*(*int32)(unsafe.Add(a, uint32(g+w))) = W
	k = u + j
	if l3&-4 != k {
		u = k
		f = f + 16
		goto h
	}
	if s == 0 {
		goto b
	}
	x = k
g:
	y = x << 2
	z = s
	l = l2 + y
	n = c + y
i:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(n))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		l = l + A
		n = n + A
		goto i
	}
b:
	d = m.Env.PyTuple_New(m, e)
	a = m.M
	if d != 0 {
		goto j
	}
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = 0
c:
	m.G0 = b + 16
	return r
f:
	af = m.Env.PyErr_NoMemory(m)
	a = m.M
	r = 0
	goto c
j:
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	D = c + l3<<2
	i = C
	o = 268435456
k:
	E = m.Env.PyDict_Next(m, l4, b+12, b+8, b+4)
	a = m.M
	if E == 1 {
		goto l
	}
	if E != 0 {
		goto a
	}
	if o != 0 {
		goto m
	}
	Y = m.G1
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	m.Env.PyErr_SetString(m, aa, Y+17004)
	a = m.M
	K = 0
n:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if e < 1 {
		goto o
	}
	O = e
	p = D
p:
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	if Q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	R = O + -1
	if R != 0 {
		O = R
		p = p + 4
		goto p
	}
o:
	m.Env.PyMem_Free(m, c)
	a = m.M
	r = K
	goto c
m:
	ae = m.T0[l1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, c, l3, d)
	a = m.M
	K = ae
	goto n
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+i+16))) = J
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(D+i))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	i = i + 4
	o = ad & o
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = G + 1
q:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < I {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = I + 1
	goto a
}
func Fn2482(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 37525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+37481, 189, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+37525, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 37525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+37525, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 33828
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+33784, 194, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+33828, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 33828
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+33828, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 35258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+35214, 199, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+35258, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 35258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+35258, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2485(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+81505, 201, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+81993, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+81993, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+83210, 203, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+84038, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+84038, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+55871, 209, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+56059, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+56059, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 4201
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+4160, 218, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+4201, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 4201
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+4201, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 45109
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+45068, 223, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+45109, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 45109
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+45109, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+59717, 228, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+59841, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+59841, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 66448
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+66407, 233, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+66448, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 66448
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+66448, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, d, o, i, p, j, z, A, k, B, C, D, e int32
	var E, F, G, l, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == n {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2362(m, w+55931, 238, w+2486)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto d
f:
	k = 0
	B = m.G1
	C = Fn2467(m, l3, o, b+64, k, b+76, l2, d, B+56059, k)
	a = m.M
	if C < k {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	j = 0
	z = m.G1
	A = Fn2467(m, l3, o, b+64, j, b+76, l2, d, z+56059, j)
	a = m.M
	if j <= A {
		goto d
	}
	goto c
	goto c
}
func Fn2624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[15])))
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
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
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
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+56026, 359, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+56026, 362, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+56059)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+53378, 373, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+53378, 376, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+53411)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 53411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+55983, 459, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+55983, 464, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[19])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+56059)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 56059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+55683, 466, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+55683, 469, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[20])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+55715)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 55666
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+55634, 471, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+55634, 476, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+55666)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 55666
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10329
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+10297, 478, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+10297, 484, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+10329)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 10329
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 45683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+45651, 486, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+45651, 491, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+45683)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 45683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 404
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+372, 493, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+372, 498, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[24])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+404)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 404
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2952(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 53411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn2794(m, w+53333, 500, w+779)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn2794(m, t+53333, 503, t+779)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[18])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn2901(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+53411)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 53411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn2984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn2794(m, u+50984, 722, u+779)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn2901(m, l3, l, b+64, b+76, l2, d, z+51614)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn2901(m, l3, l, b+64, b+76, l2, d, x+51614)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn2985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn2794(m, u+45895, 725, u+779)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn2901(m, l3, l, b+64, b+76, l2, d, z+46123)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn2901(m, l3, l, b+64, b+76, l2, d, x+46123)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn3029(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, h, q, N, r, s, d, O, P, t, u, v, w, c, x, e int32
	var i, j, k, l, Q, b, R, y, n, z, A, B, C, D, E, f int32
	var F, G, H, I, J, K, g int32
	var o, L int64
	_ = O
	p = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[26])))
	if q < 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if N != 28 {
		goto c
	}
	r = m.G1
	s = q + -1
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[26]))) = s
	d = *(*int32)(unsafe.Add(a, uint32(r+860340+s<<2)+3424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
	o = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(d))) = o
	O = m.Env.PyObject_Init(m, d, h)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
j:
	e = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	b = m.Env.X_PyObject_GC_New(m, Q)
	a = m.M
	if b == 0 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	R = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R + 1534
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
k:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(n)
	L = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	if j == n {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = z + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	if k == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if i == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < B {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = B + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	if l == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < C {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = C + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		g = b
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = b
		K = c
		goto h
	}
	g = b
a:
	return g
h:
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	g = J
	goto a
b:
	F = m.G1
	Fn2794(m, F+24587, 1424, F+779)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		g = 0
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	I = 0
	if H != 0 {
		g = I
		goto a
	}
	J = I
	K = f
	goto h
c:
	P = *(*int32)(unsafe.Add(a, uint32(h)+152))
	t = m.T0[P].(func(*base.Module, int32, int32) int32)(m, h, 0)
	a = m.M
	if t != 0 {
		c = t
		goto i
	}
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		f = u
		goto b
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	f = w
	goto b
}
func Fn3078(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[32])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[33])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn3764(m, u+50876, 177, u+1116)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn3804(m, l3, l, b+64, b+76, l2, d, z+51614)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 51614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn3804(m, l3, l, b+64, b+76, l2, d, x+51614)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn3854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 34148
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn3764(m, w+34120, 276, w+1116)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn3764(m, t+34120, 277, t+1116)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[36])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn3804(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+34148)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 34148
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 14594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn3911(m, w+14582, 66, w+720)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn3911(m, t+14582, 68, t+720)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[38])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn3990(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+14594)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 14594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn4469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[39])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn4639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn4474(m, w+59825, 797, w+858)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn4474(m, t+59825, 799, t+858)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn4553(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+59841)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn4880(m, u+58258, 53, u+1518)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn5020(m, l3, l, b+64, b+76, l2, d, z+58275)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn5020(m, l3, l, b+64, b+76, l2, d, x+58275)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58275
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn4880(m, u+58258, 57, u+1518)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn5020(m, l3, l, b+64, b+76, l2, d, z+58275)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58275
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn5020(m, l3, l, b+64, b+76, l2, d, x+58275)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn5041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, c, H, I, J, l, K, L, N, O, n, g, P, o, Q int32
	var R, b, h, p, q, S, T, e, r, i, s, t, u, v, w, x int32
	var j, y, z, f, A, B, d, U, C, D, E, V, W, F int32
	k = 0
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch I {
	case 0:
		goto h
	case 1:
		goto i
	default:
		F = k
	}
j:
	m.G0 = c + 16
	return F
f:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = W
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4893(m, l0)
	a = m.M
	goto f
c:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(V))) = E + 1
	goto b
a:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if U == 0 {
		goto b
	}
	Fn5032(m, 0)
	a = m.M
	C = m.G1
	Fn4880(m, C+70985, d, C+1518)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto c
	}
	d = 97
	goto a
h:
	J = m.G5
	if l2 == J {
		goto k
	}
	l = 96
	if l2 == 0 {
		d = l
		goto a
	}
	K = m.G1
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+54604)
	a = m.M
	d = l
	goto a
k:
	O = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[43])))
	g = *(*int32)(unsafe.Add(a, uint32(H)+12))
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	o = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if o == 0 {
		goto l
	}
	Q = m.T0[o].(func(*base.Module, int32, int32) int32)(m, g, n)
	a = m.M
	b = Q
m:
	h = 97
	if b == 0 {
		d = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
n:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
	e = m.Env.PyObject_VectorcallMethod(m, T, c+4, int32(-2147483647), q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto d
	}
	i = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		t = i
		goto o
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto d
	}
	t = s
o:
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	if e == 0 {
		d = h
		goto a
	}
	v = Fn5038(m, l0, e, c+12)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto g
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
g:
	if v == 1 {
		goto p
	}
	if v != 0 {
		d = h
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
l:
	R = m.Env.PyObject_GetAttr(m, g, n)
	a = m.M
	b = R
	goto m
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto e
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
}
func Fn5183(m *base.Module) int32 {
	a := m.M
	var x, b, l, c, h, y, z, A, B, C, n, f, D, E, F, G int32
	var H, I, o, e, J, K, L, N, O, P, Q, R, p, g, S, T int32
	var U, V, W, X, q, d, Y, Z, aa, ab, ac, ad, ae, af, ag, r int32
	var s, t, j, u, k, v, w, i int32
	x = m.G0
	b = x - 64
	m.G0 = b
	l = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		i = l
		goto a
	}
	h = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = z
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	C = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	n = Fn5197(m, b+28, b+32, A, B, C, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
	o = Fn5197(m, b+24, b+32, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = o
	if o == 0 {
		goto b
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	P = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	R = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
	p = Fn5197(m, b+20, b+32, P, Q, R, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = p
	if p == 0 {
		goto b
	}
	g = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[47])))
	W = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[58])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[63])))
	q = Fn5197(m, b+16, b+32, V, W, X, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[64]))) = q
	if q == 0 {
		goto b
	}
	d = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	r = Fn5197(m, b+12, b+32, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68]))) = r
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
	m.G0 = b + 64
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
func Fn5586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn5423(m, x+81946, 185, x+1681)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn5423(m, u+81946, 186, u+1681)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[70])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn5541(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+81993, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn5593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn5423(m, x+81365, 242, x+1681)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn5423(m, u+81365, 243, u+1681)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[71])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn5541(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+81993, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 3951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn5423(m, x+3874, 651, x+1681)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn5423(m, u+3874, 653, u+1681)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[72])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn5541(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+3951, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 3951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn5932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 62576
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn5784(m, u+62459, 230, u+1243)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G5
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G5
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G5
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn5888(m, l3, l, b+64, b+76, l2, d, z+62576)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 62576
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn5888(m, l3, l, b+64, b+76, l2, d, x+62576)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn7067(m *base.Module) int32 {
	a := m.M
	var B, b, d, C, D, j, k, E, l, n, F, o, e, G, H, p int32
	var I, q, J, r, f, K, s, c, L, N, O, t, g, P, Q, u int32
	var h, R, S, v, w, x, i, T, U, y, V, W, z, A int32
	var X, Y int64
	B = m.G0
	b = B - 16
	m.G0 = b
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = p
	if p == 0 {
		goto a
	}
	I = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	q = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[85]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	X = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	s = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = s
	if s == 0 {
		goto a
	}
	c = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	t = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = t
	if t == 0 {
		goto a
	}
	g = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Q
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[95]))) = u
	if u == 0 {
		goto a
	}
	h = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	i = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101]))) = y
	if y == 0 {
		goto a
	}
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	W = m.G1
	z = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102]))) = z
	if z != 0 {
		A = 0
		goto b
	}
a:
	A = -1
b:
	m.G0 = b + 16
	return A
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 46649
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn7086(m, x+46517, 231, x+964)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn7086(m, u+46517, 233, u+964)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[104])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn7271(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+46649, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 46649
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn7339(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[111]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[112])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = c + 899512
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = c + 899188
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = c + 899044
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G16
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+64351, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[116]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G16
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+64351, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G16
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+64351, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[109]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G16
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+64351, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[107]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn8079(m *base.Module) int32 {
	a := m.M
	var C, b, d, D, E, h, i, F, j, k, G, l, n, H, o, p int32
	var I, q, e, J, K, r, f, L, N, s, O, t, P, u, g, Q int32
	var R, v, c, S, T, U, V, w, x, y, z, W, A, B int32
	var X, Y int64
	C = m.G0
	b = C - 32
	m.G0 = b
	d = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	h = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[127]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	q = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129]))) = q
	if q == 0 {
		goto a
	}
	e = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	K = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = r
	if r == 0 {
		goto a
	}
	f = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = N
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = s
	if s == 0 {
		goto a
	}
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	t = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	u = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136]))) = u
	if u == 0 {
		goto a
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	v = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[137]))) = v
	if v == 0 {
		goto a
	}
	c = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T
	U = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	w = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = w
	if w == 0 {
		goto a
	}
	x = m.G1
	Y = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[144])))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[145]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147]))) = A
	if A != 0 {
		B = 0
		goto b
	}
a:
	B = -1
b:
	m.G0 = b + 32
	return B
}
func Fn9162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84951
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn8917(m, w+84704, 1046, w+2374)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn8917(m, t+84704, 1047, t+2374)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[149])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn9042(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+84951)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84951
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, g, E, F, G, h int32
	var p, c, q, H, I, J, r, i, K, L, N, s, t, u, v, w int32
	var e, x, y, z, f int32
	var O int64
	_, _ = G, N
	n = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 56777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, i+99579, b)
	a = m.M
a:
	z = m.G1
	Fn9343(m, z+56767, 77, z+2269)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
d:
	if c == 0 {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		f = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
i:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		e = u
		goto d
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	e = w
	goto d
j:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	J = m.Env.PyDict_SetItem(m, H, I, c)
	a = m.M
	if -1 < J {
		goto i
	}
	r = m.G1
	Fn9343(m, r+56767, 84, r+2269)
	a = m.M
	e = 0
	goto d
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
f:
	l = 0
	C = m.G1
	D = Fn9435(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, C+56777, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < l {
		goto j
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 56777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
}
func Fn9443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, g, E, F, G, h int32
	var p, c, q, H, I, J, r, i, K, L, N, s, t, u, v, w int32
	var e, x, y, z, f int32
	var O int64
	_, _ = G, N
	n = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	B = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 60315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, i+99579, b)
	a = m.M
a:
	z = m.G1
	Fn9343(m, z+60305, 100, z+2269)
	a = m.M
	f = 0
b:
	m.G0 = b + 80
	return f
d:
	if c == 0 {
		f = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		f = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = e
	goto b
i:
	u = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < v {
		e = u
		goto d
	}
	w = m.G5
	*(*int32)(unsafe.Add(a, uint32(w))) = v + 1
	e = w
	goto d
j:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[150])))
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	J = m.Env.PyDict_SetItem(m, H, I, c)
	a = m.M
	if -1 < J {
		goto i
	}
	r = m.G1
	Fn9343(m, r+60305, 107, r+2269)
	a = m.M
	e = 0
	goto d
e:
	if l2 != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < p {
		c = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = p + 1
	c = h
	goto c
f:
	l = 0
	C = m.G1
	D = Fn9435(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, C+60315, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < l {
		goto j
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 60315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, g+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto f
}
func Fn9524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9327
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn9343(m, x+9311, 610, x+2269)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9343(m, u+9311, 612, u+2269)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[155])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9435(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+9327, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9327
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn9540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 19413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn9343(m, x+19395, 823, x+2269)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn9343(m, u+19395, 826, u+2269)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn9435(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+19413, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 19413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn9711(m, w+81689, 366, w+1923)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[158])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn9813(m, l3, o, b+64, b+76, l2, e, B+81993)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 81993
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn9813(m, l3, o, b+64, b+76, l2, e, z+81993)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn9849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn9711(m, w+83427, 369, w+1923)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[159])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn9813(m, l3, o, b+64, b+76, l2, e, B+84038)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 84038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn9813(m, l3, o, b+64, b+76, l2, e, z+84038)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10256(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, f, B, l int32
	var C, n, D, E, F, G, H, I, g, J, o, K, p, L, N, O int32
	var P, Q, R, h, S, q, T, r, U, V, W, X, Y, Z, c, e int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
		l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[164]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
			o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				h = m.G1
				*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
				q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[167])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					e = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[168]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[169]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = e
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = c + 928024
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = c + 927776
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = c + 927656
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = c + 927648
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G16
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+64351, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[172]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G16
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+64351, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[166]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G16
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+64351, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[164]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G16
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+64351, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn10264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, W, b, u, X, v, q, w, Y, x, y, r, z, A, B, g int32
	var C, D, o, Z, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, f, L, aa, N, O, P, Q, c, ab, k, R, S, e, T int32
	var U, l, n int32
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[177])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	X = m.Env.PyErr_Occurred(m)
	a = m.M
	if X != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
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
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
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
	L = l2 << 2
	if L == 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, aa, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = f
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
	c = f
d:
	if d != 0 {
		k = d
		goto n
	}
	ab = m.Env.PyImport_ImportModuleLevelObject(m, l0, W, j, c, int32(0))
	a = m.M
	k = ab
n:
	if c == 0 {
		e = k
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = k
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		l = e
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
o:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto b
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto p
	}
	return 0
i:
	if l1 == 0 {
		goto q
	}
	if l2 == 0 {
		n = b
		goto c
	}
	q = l1
	w = l2
r:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, Y)
	a = m.M
	if x != 0 {
		goto s
	}
	y = 6
t:
	if x == -1 {
		goto u
	}
	r = y
v:
	if r == 0 {
		goto w
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto o
	}
j:
	v = -1
	goto k
q:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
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
		goto x
	}
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto y
	}
	E = 0
z:
	p = E
x:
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
w:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto r
	}
	n = b
	goto c
s:
	y = 0
	goto t
u:
	r = 5
	goto v
y:
	E = -1
	goto z
p:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn10447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 70664
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10278(m, w+70654, 322, w+2424)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10278(m, t+70654, 323, t+2424)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[179])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn10378(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+70664)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 70664
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn10487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10278(m, w+92178, 604, w+2424)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[181])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[181])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn10378(m, l3, o, b+64, b+76, l2, e, B+92196)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 92196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn10378(m, l3, o, b+64, b+76, l2, e, z+92196)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 92059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10278(m, w+92037, 624, w+2424)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[182])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[182])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn10378(m, l3, o, b+64, b+76, l2, e, B+92059)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 92059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn10378(m, l3, o, b+64, b+76, l2, e, z+92059)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn10597(m *base.Module) int32 {
	a := m.M
	var t, b, i, u, j, v, k, w, x, y, z, A, B, e, C, l int32
	var D, n, E, F, G, H, I, J, f, K, o, L, p, N, O, P int32
	var Q, R, S, g, T, q, U, r, V, W, X, Y, Z, aa, c, ab int32
	var h, s, d int32
	_, _, _, _, _, _, _, _ = v, A, D, I, L, R, U, Z
	t = m.G0
	b = t - 64
	m.G0 = b
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[184])))
	v = m.Env.PyObject_GetOptionalAttr(m, u, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = k
		C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
		D = m.Env.PyObject_GetOptionalAttr(m, C, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = n
			K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
			L = m.Env.PyObject_GetOptionalAttr(m, K, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[189]))) = p
				T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[183])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[190])))
				U = m.Env.PyObject_GetOptionalAttr(m, T, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					ab = m.G31
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = ab
					h = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = r
					s = c + 930520
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = c + 930612
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))) = s
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199]))) = c + 930440
					d = 0
				} else {
					V = m.Env.PyErr_Occurred(m)
					a = m.M
					if V != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						W = m.G1
						X = m.G16
						Y = *(*int32)(unsafe.Add(a, uint32(X)))
						Z = m.Env.PyErr_Format(m, Y, W+64351, b+48)
						a = m.M
					}
					aa = m.G1
					*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[195]))) = 0
					d = -1
				}
			} else {
				N = m.Env.PyErr_Occurred(m)
				a = m.M
				if N != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					O = m.G1
					P = m.G16
					Q = *(*int32)(unsafe.Add(a, uint32(P)))
					R = m.Env.PyErr_Format(m, Q, O+64351, b+32)
					a = m.M
				}
				S = m.G1
				*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[189]))) = 0
				d = -1
			}
		} else {
			E = m.Env.PyErr_Occurred(m)
			a = m.M
			if E != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				F = m.G1
				G = m.G16
				H = *(*int32)(unsafe.Add(a, uint32(G)))
				I = m.Env.PyErr_Format(m, H, F+64351, b+16)
				a = m.M
			}
			J = m.G1
			*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[187]))) = 0
			d = -1
		}
	} else {
		w = m.Env.PyErr_Occurred(m)
		a = m.M
		if w != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			x = m.G1
			y = m.G16
			z = *(*int32)(unsafe.Add(a, uint32(y)))
			A = m.Env.PyErr_Format(m, z, x+64351, b)
			a = m.M
		}
		B = m.G1
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[185]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
func Fn10881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[200])))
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
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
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
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41426
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+41410, 488, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+41410, 490, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[202])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+41426)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 41426
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+41057, 910, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+41057, 911, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[203])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+41100)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 41100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41100
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+41082, 954, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+41082, 955, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[204])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+41100)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 41100
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, x, b, y, e, o, j, p, z, A, B, C, D, f, E, F int32
	var G, k, q, H, l, r, I, J, c, g, s, t, h, K, L, N int32
	var i, u, v, w, d int32
	var O int64
	_, _ = G, N
	n = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	y = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == n {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e < 0 {
		goto a
	}
	if e == 0 {
		goto e
	}
	o = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	K = m.G15
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+59798, 1344, w+2805)
	a = m.M
	d = 0
b:
	m.G0 = b + 80
	return d
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
d:
	H = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[205])))
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < r {
		c = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = r + 1
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[205])))
	c = J
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if g == 0 {
		d = c
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		d = c
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	goto b
e:
	if l2 != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto d
f:
	B = m.G1
	C = Fn11038(m, l3, o, b+64, b+76, l2, e, B+59841)
	a = m.M
	if C < 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 59841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, f+99579, b+32)
	a = m.M
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < p {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = p + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	z = m.G1
	A = Fn11038(m, l3, o, b+64, b+76, l2, e, z+59841)
	a = m.M
	if 0 <= A {
		goto d
	}
	goto c
	goto c
}
func Fn11203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, v, b, w, d, l, i, n, x, y, z, A, B, e, C, D int32
	var E, j, o, F, p, G, H, f, q, I, r, J, K, g, L, N int32
	var O, h, s, t, u, c int32
	var P int64
	_, _ = E, O
	k = 0
	v = m.G0
	b = v - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	w = m.G1
	P = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 58118
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 100125
	L = m.G15
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, g+99579, b)
	a = m.M
a:
	u = m.G1
	Fn10885(m, u+58071, 1348, u+2805)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	F = m.G9
	p = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < p {
		goto i
	}
	G = m.G9
	*(*int32)(unsafe.Add(a, uint32(G))) = p + 1
i:
	H = m.G9
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = H
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	I = m.G9
	if 1073741823 < q {
		c = I
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	J = m.G9
	if r != 0 {
		c = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	K = m.G9
	c = K
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < o {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	z = m.G1
	A = Fn11038(m, l3, l, b+64, b+76, l2, d, z+58118)
	a = m.M
	if A < 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 58118
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+99579, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	x = m.G1
	y = Fn11038(m, l3, l, b+64, b+76, l2, d, x+58118)
	a = m.M
	if 0 <= y {
		goto d
	}
	goto c
	goto c
}
func Fn11217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 93001
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+92953, 1638, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+92953, 1638, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[207])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+93001)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 93001
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5223
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+5207, 1646, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+5207, 1649, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[208])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+5223)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5223
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, x, b, y, j, k, n, z, A, d, f, B, C, D, g, o int32
	var c, E, p, F, q, G, h, H, I, J, r, s, K, e, t, u int32
	var v, w, i int32
	var L int64
	_, _ = D, J
	l = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	y = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[201])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 7217
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	H = m.G15
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+99579, b)
	a = m.M
a:
	w = m.G1
	Fn10885(m, w+7201, 1694, w+2805)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	t = m.G1
	Fn10885(m, t+7201, 1697, t+2805)
	a = m.M
i:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = e
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	K = m.Env.PyObject_GetAttr(m, c, p)
	a = m.M
	e = K
	goto f
k:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	E = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[209])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(F)+72))
	if q == 0 {
		goto j
	}
	G = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, p)
	a = m.M
	e = G
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	z = m.G1
	A = Fn11038(m, l3, l1+l2<<2, b+64, b+76, l2, j, z+7217)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A < 0 {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 7217
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	B = m.G15
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, f+99579, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
}
func Fn11278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var W, X, o, b, v, Y, w, r, x, Z, y, z, s, A, B, C int32
	var g, D, E, p, aa, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, f, N, ab, O, P, Q, R, c, ac, k, S, T, e int32
	var U, V, l, n int32
	W = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[210])))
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
	v = 0
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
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
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f)+12))
	base.MemoryCopy(m, ab, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = f
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
	c = f
d:
	if d != 0 {
		k = d
		goto p
	}
	ac = m.Env.PyImport_ImportModuleLevelObject(m, l0, X, j, c, l4)
	a = m.M
	k = ac
p:
	if c == 0 {
		e = k
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < S {
		e = k
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	if T != 0 {
		e = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = k
e:
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		l = e
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		l = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = e
	goto a
q:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto b
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto r
	}
	return 0
k:
	if l1 == 0 {
		goto s
	}
	if l2 == 0 {
		n = b
		goto c
	}
	r = l1
	x = l2
t:
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, Z)
	a = m.M
	if y != 0 {
		goto u
	}
	z = 6
v:
	if y == -1 {
		goto w
	}
	s = z
x:
	if s == 0 {
		goto y
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto q
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
s:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto c
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto z
	}
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto A
	}
	F = 0
B:
	q = F
z:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
y:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto t
	}
	n = b
	goto c
u:
	z = 0
	goto v
w:
	s = 5
	goto x
A:
	F = -1
	goto B
r:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 5427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn11290(m, x+5377, 182, x+2615)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11290(m, u+5377, 183, u+2615)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[212])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11373(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+5427, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 5427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn11402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, y, b, z, j, k, o, l, A, B, d, f, C, D, E, g int32
	var p, c, F, q, G, r, H, h, I, J, K, s, t, L, e, u int32
	var v, w, x, i int32
	var N int64
	_, _ = E, K
	n = 0
	y = m.G0
	b = y - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	z = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 9418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 100125
	I = m.G15
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, h+99579, b)
	a = m.M
a:
	x = m.G1
	Fn11290(m, x+9393, 189, x+2615)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if e != 0 {
		goto i
	}
	u = m.G1
	Fn11290(m, u+9393, 190, u+2615)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = e
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
j:
	L = m.Env.PyObject_GetAttr(m, c, q)
	a = m.M
	e = L
	goto f
k:
	if d == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	F = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[213])))
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = *(*int32)(unsafe.Add(a, uint32(G)+72))
	if r == 0 {
		goto j
	}
	H = m.T0[r].(func(*base.Module, int32, int32) int32)(m, c, q)
	a = m.M
	e = H
	goto f
d:
	if l2 != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	A = m.G1
	B = Fn11373(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, A+9418, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B < l {
		goto k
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
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 9418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 100125
	C = m.G15
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, f+99579, b+32)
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
	goto e
}
func Fn11841(m *base.Module) int32 {
	a := m.M
	var s, b, i, t, j, u, k, v, w, x, y, z, A, e, B, l int32
	var C, n, D, E, F, G, H, I, f, J, o, K, p, L, N, O int32
	var P, Q, R, g, S, q, T, r, U, V, W, X, Y, Z, c, h int32
	var d int32
	_, _, _, _, _, _, _, _ = u, z, C, H, K, Q, T, Y
	s = m.G0
	b = s - 64
	m.G0 = b
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[214])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[215])))
	u = m.Env.PyObject_GetOptionalAttr(m, t, j, b+60)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if k != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = k
		B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
		l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
		C = m.Env.PyObject_GetOptionalAttr(m, B, l, b+60)
		a = m.M
		n = *(*int32)(unsafe.Add(a, uint32(b)+60))
		if n != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = n
			J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
			o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[219])))
			K = m.Env.PyObject_GetOptionalAttr(m, J, o, b+60)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+60))
			if p != 0 {
				g = m.G1
				*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[220]))) = p
				S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[214])))
				q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[221])))
				T = m.Env.PyObject_GetOptionalAttr(m, S, q, b+60)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(b)+60))
				if r != 0 {
					c = m.G1
					h = m.G11
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = h
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = r
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = c + 941308
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = c + 941172
					*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = c + 941108
					d = 0
				} else {
					U = m.Env.PyErr_Occurred(m)
					a = m.M
					if U != 0 {
					} else {
						*(*int32)(unsafe.Add(a, uint32(b)+48)) = q
						V = m.G1
						W = m.G16
						X = *(*int32)(unsafe.Add(a, uint32(W)))
						Y = m.Env.PyErr_Format(m, X, V+64351, b+48)
						a = m.M
					}
					Z = m.G1
					*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[225]))) = 0
					d = -1
				}
			} else {
				L = m.Env.PyErr_Occurred(m)
				a = m.M
				if L != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
					N = m.G1
					O = m.G16
					P = *(*int32)(unsafe.Add(a, uint32(O)))
					Q = m.Env.PyErr_Format(m, P, N+64351, b+32)
					a = m.M
				}
				R = m.G1
				*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[220]))) = 0
				d = -1
			}
		} else {
			D = m.Env.PyErr_Occurred(m)
			a = m.M
			if D != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
				E = m.G1
				F = m.G16
				G = *(*int32)(unsafe.Add(a, uint32(F)))
				H = m.Env.PyErr_Format(m, G, E+64351, b+16)
				a = m.M
			}
			I = m.G1
			*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218]))) = 0
			d = -1
		}
	} else {
		v = m.Env.PyErr_Occurred(m)
		a = m.M
		if v != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			w = m.G1
			x = m.G16
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			z = m.Env.PyErr_Format(m, y, w+64351, b)
			a = m.M
		}
		A = m.G1
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[216]))) = 0
		d = -1
	}
	m.G0 = b + 64
	return d
}
