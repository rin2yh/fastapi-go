//go:build !arm64 && !amd64

package p144

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p143"
	"unsafe"
)

func Fn283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn284(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn285(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn312(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn361(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn365(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn293(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn293(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn293(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn414(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn440(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn404(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn459(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+156016+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn373(m, b)
	a = m.M
	Fn373(m, i)
	a = m.M
	Fn373(m, j)
	a = m.M
	Fn373(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn558(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn561(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, n, A, c, f, B, o, g, p, q, r, s, d, C, t int32
	var h, i, j, D, E, k, u, F, G, H, I, J, e, K, v, w int32
	var L, N, b, x, l int32
	y = m.G5
	if l0 == y {
		goto c
	}
	z = m.G31
	if l0 == l1 {
		l = z
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = m.G36
	if n != A {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != f {
		goto f
	}
	d = int32(uint32(c) >> 3)
g:
	C = m.G31
	if d == 0 {
		b = C
		goto a
	}
	if d == 1 {
		goto h
	}
	t = d<<2 + 8
	h = l1 + t
	i = l0 + t
	j = d
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	k = D - E
	if uint32(j) < 2 {
		e = k
		goto d
	}
	u = -4
	if k == 0 {
		h = h + u
		i = i + u
		j = j + -1
		goto i
	}
	e = k
d:
	K = m.G31
	if e == 0 {
		b = K
		goto a
	}
	if c&2 != 0 {
		goto j
	}
	v = e
k:
	w = v
l:
	L = m.G31
	if w < 1 {
		b = L
		goto a
	}
m:
	N = m.G30
	b = N
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		l = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
	return b
b:
	return l
h:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e = I - J
	goto d
c:
	H = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	l = H
	goto b
e:
	F = m.G35
	if n != F {
		goto c
	}
	G = Fn592(m, l0, l1)
	a = m.M
	return G
f:
	B = m.G31
	o = 3
	g = c & o
	p = f & o
	if uint32(p) < uint32(g) {
		b = B
		goto a
	}
	if uint32(g) < uint32(p) {
		goto m
	}
	q = 3
	r = int32(uint32(c) >> (uint(q) % 32))
	s = (r - int32(uint32(f)>>(uint(q)%32))) * (1 - g)
	if s != 0 {
		w = s
		goto l
	}
	d = r
	goto g
j:
	v = 0 - e
	goto k
}
func Fn800(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn394(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn373(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn373(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn373(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn943(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn966(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1073(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1075(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1076(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1083(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1084(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn917(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn917(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn917(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn1188(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn1189(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn1203(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[1])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = c + 782240
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = c + 782164
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = c + 782112
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[7]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn1228(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1247(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn1212(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1331(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1225(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1200(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1200(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1200(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+236304+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn1377(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1392(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn1367(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn1344(m, b)
	a = m.M
	Fn1344(m, i)
	a = m.M
	Fn1344(m, j)
	a = m.M
	Fn1344(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn1525(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn1531(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn1549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+246720+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn1569(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1518(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1344(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1344(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1344(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1641(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1656(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn1637(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn1794(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+262464+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn1800(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1792(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1613(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1613(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1613(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn1975(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn1968(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2290(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn1959(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn1910(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn1910(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn1910(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2311(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+281888+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn1910(m, b)
	a = m.M
	Fn1910(m, i)
	a = m.M
	Fn1910(m, j)
	a = m.M
	Fn1910(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn2340(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2343(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn2391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, t, u, v, e, f, g, w, x, h, y, i, z, j, A int32
	var k, l, n, B, o, C, D, p, E, q, b, F, G, H int32
	var r, c, I float64
	s = m.G5
	if l1 == s {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = base.F64_convert_i32_s(t * (1 - d&3))
b:
	I = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_mul(c, I))
	a = m.M
	return H
f:
	v = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	w = m.G41
	x = m.G5
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, x)
	a = m.M
	if w != h {
		q = h
		goto c
	}
	y = m.G41
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto a
	}
	z = m.G41
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if j != 0 {
		goto a
	}
	A = m.G41
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B * (1 - n&3)
e:
	F = m.G5
	G = m.T0[l].(func(*base.Module, int32, int32) int32)(m, F, b)
	a = m.M
	return G
g:
	r = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(r, float64(-1)) != 0 {
		c = r
		goto b
	}
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		c = float64(-1)
		goto b
	}
	return 0
c:
	return q
d:
	D = m.G1
	p = 0
	E = m.G5
	Fn2379(m, l0, E, D+98238, p)
	a = m.M
	q = p
	goto c
h:
	o = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if o != -1 {
		b = o
		goto e
	}
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		b = -1
		goto e
	}
	return 0
}
func Fn2540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2541(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2542(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+293328+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2588(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn2609(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn2590(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn2722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn2564(m, b)
	a = m.M
	Fn2564(m, i)
	a = m.M
	Fn2564(m, j)
	a = m.M
	Fn2564(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn2720(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn2723(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn2750(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn2702(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2564(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2564(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2564(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2830(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2831(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+298576+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, c, s, t, u, d, h, i, j, k, v, w, l, x, y, f int32
	var n, o, z, A, b, g, B, C, D, E, F, G, p, q, e int32
	_ = u
	r = m.G0
	c = r - 16
	m.G0 = c
	if l0 == 0 {
		goto c
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	u = m.Env.PyObject_GetOptionalAttr(m, l0, t, c+4)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h
	i = 8
	j = c + i
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+85)))
	if v&i == h {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(k)+28))
	l = *(*int32)(unsafe.Add(a, uint32(d+w)))
	if l == 0 {
		goto d
	}
	x = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, d, j, -2147483646, 0)
	a = m.M
	f = x
f:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		b = f
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		b = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = f
b:
	if b != 0 {
		goto g
	}
	e = 0
a:
	m.G0 = c + 16
	return e
c:
	A = m.Env.PyDict_New(m)
	a = m.M
	b = A
	goto b
e:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto c
	}
	e = 0
	goto a
d:
	y = m.Env.PyObject_VectorcallDict(m, d, j, int32(-2147483646), int32(0))
	a = m.M
	f = y
	goto f
g:
	g = 0
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[11])))
	D = m.Env.PyObject_SetItem(m, b, C, l4)
	a = m.M
	if D < g {
		goto h
	}
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	G = m.Env.PyObject_SetItem(m, b, F, l3)
	a = m.M
	if !(G <= -1) {
		e = b
		goto a
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		e = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = g
	goto a
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2910(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2911(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+300736+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn2987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn2988(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn2989(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3002(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = c + 798660
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 798580
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = c + 798540
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn3035(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3056(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3032(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3208(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3209(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3213(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3215(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn2999(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn2999(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn2999(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+307120+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn3425(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3426(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3427(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3472(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3492(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3467(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3577(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3578(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3586(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+320768+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn3609(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3605(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3447(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3447(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3447(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3652(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3738(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3739(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3762(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3745(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3634(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3634(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3634(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3805(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, q, c, r, g, s, t, u, e, h, v, w, i, x, f, j int32
	var y, z, k, A, l, B, C, d, D, n, E, F, o, p int32
	b = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if b == 0 {
		goto a
	}
	q = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c < 1073741824 {
		goto c
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r
b:
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	i = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	f = *(*int32)(unsafe.Add(a, uint32(x)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		k = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	k = z
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	A = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < l {
		goto f
	}
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(B))) = l + 1
f:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	D = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < n {
		goto g
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = n + 1
g:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = F
	return d
a:
	Fn3770(m, b)
	a = m.M
	o = 0
	Fn3770(m, o)
	a = m.M
	p = m.G1
	Fn3792(m, p+82360, 219, p+969)
	a = m.M
	return o
c:
	g = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = c + 1
	if c == 1073741823 {
		goto b
	}
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(s))) = c + 2
	goto b
}
func Fn3810(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn3833(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn3797(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn3958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn3960(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn3961(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn3993(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn3793(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn3770(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn3770(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn3770(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn3997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+338064+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn4130(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn4190(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn4191(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+347984+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, d, t, u, v, e, f, g, w, x, h, y, i, z, j, A int32
	var k, l, n, B, o, C, D, p, E, q, b, F, G, H int32
	var r, c, I float64
	s = m.G5
	if l1 == s {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = base.F64_convert_i32_s(t * (1 - d&3))
b:
	I = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	H = m.Env.PyFloat_FromDouble(m, base.F64_mul(c, I))
	a = m.M
	return H
f:
	v = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	w = m.G41
	x = m.G5
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, x)
	a = m.M
	if w != h {
		q = h
		goto c
	}
	y = m.G41
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto a
	}
	z = m.G41
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if j != 0 {
		goto a
	}
	A = m.G41
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B * (1 - n&3)
e:
	F = m.G5
	G = m.T0[l].(func(*base.Module, int32, int32) int32)(m, F, b)
	a = m.M
	return G
g:
	r = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(r, float64(-1)) != 0 {
		c = r
		goto b
	}
	u = m.Env.PyErr_Occurred(m)
	a = m.M
	if u == 0 {
		c = float64(-1)
		goto b
	}
	return 0
c:
	return q
d:
	D = m.G1
	p = 0
	E = m.G5
	Fn4229(m, l0, E, D+98238, p)
	a = m.M
	q = p
	goto c
h:
	o = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if o != -1 {
		b = o
		goto e
	}
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C == 0 {
		b = -1
		goto e
	}
	return 0
}
func Fn4320(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = c + 808772
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = c + 808628
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = c + 808572
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[32]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[27]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn4346(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4367(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn4341(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	b = 0
a:
	return b
}
func Fn4495(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4497(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4317(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4317(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4317(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn4519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn4317(m, b)
	a = m.M
	Fn4317(m, i)
	a = m.M
	Fn4317(m, j)
	a = m.M
	Fn4317(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn4512(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn4511(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn4533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, B, k, b, C, l, n, o, p, q, g, r, s, D, h, f int32
	var d, E, i, t, j, u, v, e, w, x, y, z, c int32
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[36])))
	if l2 != 0 {
		goto e
	}
	k = l0
f:
	b = m.Env.PyImport_GetModule(m, k)
	a = m.M
	if b == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = m.Env.PyObject_HasAttrWithError(m, b, C)
	a = m.M
	if l != 0 {
		goto h
	}
	n = 6
i:
	if l == -1 {
		goto j
	}
	o = n
k:
	switch o {
	default:
		c = b
	case 1, 2, 3, 4:
		goto l
	case 5:
		goto m
	case 6:
		goto n
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	c = z
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto o
	}
	e = 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		c = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		c = e
		goto a
	}
	y = f
	z = e
	goto d
g:
	D = m.Env.PyErr_Occurred(m)
	a = m.M
	if D != 0 {
		c = 0
		goto a
	}
	goto b
e:
	k = l2
	goto f
l:
	base.Wasm_trap_unreachable()
	for {
	}
n:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = 0
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	g = 0
	if q == g {
		y = b
		z = g
		goto d
	}
	c = g
	goto a
h:
	n = 0
	goto i
j:
	o = 5
	goto k
o:
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(E))) = i
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
p:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, B, f, d, int32(1))
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		e = j
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn4540(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn4564(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+357488+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn4651(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4653(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4525(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4525(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4525(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn4711(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn4735(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn4697(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn4784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	b = 0
a:
	return b
}
func Fn4824(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, f, g, w, h, i, c, j, k, x, l, n, d, o, p, y int32
	var q, r, e, s, t, z, u, v int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		w = m.G5
		*(*int32)(unsafe.Add(a, uint32(w))) = g + 1
	}
	if b == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < k {
	} else {
		x = m.G5
		*(*int32)(unsafe.Add(a, uint32(x))) = k + 1
	}
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
	} else {
		y = m.G5
		*(*int32)(unsafe.Add(a, uint32(y))) = p + 1
	}
	if d == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < t {
	} else {
		z = m.G5
		*(*int32)(unsafe.Add(a, uint32(z))) = t + 1
	}
	if e == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+368912+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn4925(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn4888(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn4672(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn4672(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn4672(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5020(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5091(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[37])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = c + 813788
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = c + 813712
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = c + 813700
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[44]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[39]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn5108(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn5128(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn5105(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5200(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5201(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5202(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+380416+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5223(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn5224(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5088(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5088(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5088(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5289(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5290(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+390544+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5431(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[48])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = c + 817720
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = c + 817412
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = c + 817296
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[55]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn5458(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn5479(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn5445(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn5612(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn5593(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn5428(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn5428(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn5428(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn5616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn5428(m, b)
	a = m.M
	Fn5428(m, i)
	a = m.M
	Fn5428(m, j)
	a = m.M
	Fn5428(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn5614(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn5617(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn5710(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[59])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[60])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = c + 819260
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = c + 819160
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = c + 819096
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[66]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[61]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn5719(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, o, f, p, q, r, e, g, s, t, h, b, u, v, w, x int32
	var y, z, A, B, C, D, E, F, G, d, i, j, k, l, n int32
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
d:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
e:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	w = m.G31
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = m.Env.PyDict_SetItem(m, b, z, B)
	a = m.M
	if C < 0 {
		goto b
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	F = m.G30
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	n = m.G1
	Fn5725(m, n+82884, 70, n+2436)
	a = m.M
	return 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn5771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5775(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5776(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+407328+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn5884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn5885(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn5886(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn5914(m *base.Module) int32 {
	a := m.M
	var r, b, f, s, g, d, t, h, i, u, j, v, w, k, c, x int32
	var y, z, l, n, A, o, e, B, C, p, q int32
	var D int64
	r = m.G0
	b = r - 16
	m.G0 = b
	f = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = g
	if g == 0 {
		goto a
	}
	d = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79]))) = j
	if j == 0 {
		goto a
	}
	v = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[80]))) = k
	if k == 0 {
		goto a
	}
	c = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	l = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = l
	if l == 0 {
		goto a
	}
	n = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[85]))) = o
	if o == 0 {
		goto a
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = p
	if p != 0 {
		q = 0
		goto b
	}
a:
	q = -1
b:
	m.G0 = b + 16
	return q
}
func Fn6039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6043(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6044(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6216(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn6204(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn6370(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn6345(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn6185(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn6185(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn6185(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn6439(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = c + 824332
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = c + 824256
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = c + 824236
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[94]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[89]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn6504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+439392+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6560(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[100]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[98])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = c + 824912
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = c + 824872
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = c + 824844
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[105]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6617(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6618(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+442992+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn6648(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[109])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[111]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = c + 825728
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = c + 825640
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = c + 825616
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[116]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn6714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn6715(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn6716(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn6776(m *base.Module) int32 {
	a := m.M
	var q, b, c, r, d, e, s, f, g, t, h, i, u, j, k, v int32
	var l, w, x, n, y, z, o, p int32
	var A int64
	q = m.G0
	b = q - 16
	m.G0 = b
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	A = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	d = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	j = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	l = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127]))) = l
	if l == 0 {
		goto a
	}
	w = m.G31
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[128]))) = n
	if n == 0 {
		goto a
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = m.G1
	o = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129]))) = o
	if o != 0 {
		p = 0
		goto b
	}
a:
	p = -1
b:
	m.G0 = b + 16
	return p
}
func Fn6819(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn6896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, w, e, x, f, y, z, A, B, g, C int32
	var h, i, j, d, D, E, c, F, G, H, k, l, n, o, I, p int32
	var q int32
	_ = A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch s {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = l1
	d = t
e:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+70)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	E = Fn6833(m, d, j, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch E {
	case 0:
		goto f
	case 1:
		o = c
		goto g
	default:
	}
a:
	o = 0
g:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = Fn6859(m, I, o, l2)
	a = m.M
	if p != 0 {
		q = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
b:
	q = 0
h:
	m.G0 = b + 16
	return q
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e)+70)))
	if x == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 5180
	y = m.G6
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, f+53355, b)
	a = m.M
	goto b
d:
	u = m.G1
	v = m.G6
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	m.Env.PyErr_SetString(m, w, u+98490)
	a = m.M
	goto b
i:
	if l1 == 0 {
		goto j
	}
	B = m.G5
	if l1 != B {
		i = l1
		goto k
	}
j:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = m.G5
	if g != 0 {
		goto l
	}
	h = C
m:
	i = h
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	j = i
	d = e
	goto e
l:
	h = g
	goto m
f:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	H = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[130])))
	k = 0
	Fn6840(m, c, base.B2i32(G == H), k)
	a = m.M
	if c == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn6943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	b = 0
a:
	return b
}
func Fn6953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, b int32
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
	b = 0
a:
	return b
}
func Fn7160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, p, c, h, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l2 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+456912+g<<2)))
	b = m.Env.PyUnicode_New(m, l1, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l1 {
		goto c
	}
	p = 0
	c = p
	h = p
k:
	d = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = h + 4
	if v != 20 {
		c = u
		h = v
		goto k
	}
	return b
a:
	return 0
e:
	g = l2
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn7302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn7203(m, b)
	a = m.M
	Fn7203(m, i)
	a = m.M
	Fn7203(m, j)
	a = m.M
	Fn7203(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn7295(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn7294(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn7313(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = c + 830852
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = c + 830804
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = c + 830736
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn7360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7362(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7363(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+465056+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+52967)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn7468(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn7424(m, b)
	a = m.M
	Fn7424(m, i)
	a = m.M
	Fn7424(m, j)
	a = m.M
	Fn7424(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn7469(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn7596(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn7488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn7449(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn7662(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn7610(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7424(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7424(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7424(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn7808(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7824(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn7798(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn7891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn7892(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn7893(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn7908(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn7909(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7785(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7785(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7785(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn7968(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn7983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn7958(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn8125(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn8126(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn7932(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn7932(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn7932(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn7932(m, b)
	a = m.M
	Fn7932(m, i)
	a = m.M
	Fn7932(m, j)
	a = m.M
	Fn7932(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn8220(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn8223(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
func Fn8419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8422(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8423(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn8511(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn8694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8696(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8697(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8775(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn8776(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn8831(m *base.Module) int32 {
	a := m.M
	var l, b, g, n, h, o, i, p, q, r, s, t, u, d, v, j int32
	var w, k, x, y, z, A, B, C, c, e, f int32
	_, _, _, _ = o, t, w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[142])))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[143])))
	o = m.Env.PyObject_GetOptionalAttr(m, n, h, b+28)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[144]))) = i
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
		j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
		w = m.Env.PyObject_GetOptionalAttr(m, v, j, b+28)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		if k != 0 {
			c = m.G1
			e = m.G9
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = e
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = k
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = c + 846140
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = c + 846028
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = c + 845920
			f = 0
		} else {
			x = m.Env.PyErr_Occurred(m)
			a = m.M
			if x != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = j
				y = m.G1
				z = m.G15
				A = *(*int32)(unsafe.Add(a, uint32(z)))
				B = m.Env.PyErr_Format(m, A, y+73342, b+16)
				a = m.M
			}
			C = m.G1
			*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149]))) = 0
			f = -1
		}
	} else {
		p = m.Env.PyErr_Occurred(m)
		a = m.M
		if p != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h
			q = m.G1
			r = m.G15
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			t = m.Env.PyErr_Format(m, s, q+73342, b)
			a = m.M
		}
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144]))) = 0
		f = -1
	}
	m.G0 = b + 32
	return f
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn8999(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9000(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9100(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9090(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9185(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9186(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var v, e, k, g, w, x, h, b, l, y, z, i, A, B, C, D int32
	var E, n, o, c, F, d, p, q, r, s, G, j, t, u, f int32
	_ = E
	v = m.G0
	e = v - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(k)+56))
	if g == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if w == 0 {
		goto e
	}
	x = m.G5
	if l4 != 0 {
		goto f
	}
	b = 0
	l = x
g:
	if l3 == 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)))
	n = y
i:
	o = n
	c = 0
j:
	F = m.G5
	d = m.Env.PySlice_New(m, l, o, F)
	a = m.M
	if b == 0 {
		goto b
	}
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
	if c == 0 {
		goto c
	}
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
	if d == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)+4))
	j = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = j
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = j
d:
	m.G0 = e + 16
	return f
a:
	f = 0
	goto d
e:
	A = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+67404, e)
	a = m.M
	goto a
f:
	h = m.Env.PyLong_FromSsize_t(m, l1)
	a = m.M
	if h == 0 {
		goto a
	}
	b = h
	l = h
	goto g
h:
	z = m.G5
	if l5 == 0 {
		n = z
		goto i
	}
	i = m.Env.PyLong_FromSsize_t(m, l2)
	a = m.M
	if i != 0 {
		o = i
		c = i
		goto j
	}
	Fn9077(m, b)
	a = m.M
	goto a
}
func Fn9256(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9246(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9345(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9346(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9408(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9361(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9232(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9232(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9232(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9450(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9465(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, f, b, g, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn9439(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(g)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9569(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9570(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9425(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9425(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9425(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9637(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9651(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9657(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var w, b, x, y, n, d, e, f, g, o, p, h, i, z, q, r int32
	var s, j, t, A, k, u, v, l, B, C, D, E, F, c int32
	_ = E
	w = m.G0
	b = w - 16
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x)+87)))
	if y&4 == 0 {
		goto b
	}
	n = l4 << 2
	d = l2 + n
	e = 0
c:
	f = e << 2
	g = *(*int32)(unsafe.Add(a, uint32(l0+16+f)))
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o == 0 {
		goto d
	}
	p = o
	h = d + 4
	i = l3 + n
e:
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	if z == g {
		goto f
	}
	q = 4
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != 0 {
		p = r
		h = h + q
		i = i + q
		goto e
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	s = Fn9727(m, g, l2, d, b+12, l6)
	a = m.M
	if s != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l3+A<<2))) = j
i:
	v = e + 1
	if v != l5 {
		e = v
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	F = Fn9728(m, l0, l2, l3, l4, l5, l6)
	a = m.M
	c = F
	goto a
g:
	l = -1
	if s == l {
		c = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	B = m.G1
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+98852, b)
	a = m.M
	c = l
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = u + 1
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	goto i
}
func Fn9732(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9734(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9621(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9621(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9621(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9773(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, f, p, h, q, d, i, r, s, t, j, u, g, k, e int32
	var v, w, x, y, z, A, B, C, D, E, F, G, l, H, I, n int32
	var J, K, c int32
	_, _, _ = A, G, K
	o = m.G0
	b = o - 32
	m.G0 = b
	if l0 == 0 {
		goto c
	}
	f = l0
d:
	p = *(*int32)(unsafe.Add(a, uint32(f)+168))
	if p != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if h != 0 {
		f = h
		goto d
	}
c:
	q = m.Env.PyType_Ready(m, l0)
	a = m.M
	c = q
a:
	m.G0 = b + 32
	return c
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if d == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+144))
	if r != 0 {
		j = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+16))
	t = *(*int32)(unsafe.Add(a, uint32(s)+144))
	j = base.B2i32(t == 0)
f:
	if i < 2 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = d + 20
	k = i + -1
g:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if v&2 != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	x = m.G1
	y = m.G10
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = m.Env.PyErr_Format(m, z, x+63191, b)
	a = m.M
	c = -1
	goto a
b:
	H = m.Env.PyGC_Disable(m)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I | 768
	n = m.Env.PyType_Ready(m, l0)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = J & -513
	if H == 0 {
		c = n
		goto a
	}
	K = m.Env.PyGC_Enable(m)
	a = m.M
	c = n
	goto a
h:
	if j == 0 {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+144))
	if B != 0 {
		C = *(*int32)(unsafe.Add(a, uint32(e)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
		D = m.G1
		E = m.G10
		F = *(*int32)(unsafe.Add(a, uint32(E)))
		G = m.Env.PyErr_Format(m, F, D+63230, b+16)
		a = m.M
		c = -1
		goto a
	}
i:
	l = k + -1
	if l != 0 {
		g = g + 4
		k = l
		goto g
	}
	goto b
	goto b
}
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, w, c, g, b, f, x, y, h, z, A, e int32
	var i, j, k, l, n, o, p, q, r int32
	_ = A
	s = m.G0
	d = s - 16
	m.G0 = d
	if l0 != 0 {
		goto b
	}
	t = m.G5
	if l1 != t {
		goto f
	}
	if l2 != 0 {
		goto d
	}
	u = m.G22
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetNone(m, v)
	a = m.M
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
b:
	m.G0 = d + 16
	return
f:
	w = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1
	g = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	b = Fn9763(m, c, d+12, -2147483647)
	a = m.M
	if b == g {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if z == 0 {
		goto i
	}
	A = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
i:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l == 0 {
		p = c
		goto e
	}
a:
	if l1 == 0 {
		goto b
	}
	goto d
e:
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
g:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	p = b
	goto e
}
func Fn9940(m *base.Module) {
	a := m.M
	var R, d, w, x, S, b, T, c, U, V, W, X, y, Y, z, j int32
	var A, k, l, B, C, n, D, Z, g, E, o, p, F, aa, G, q int32
	var e, ab, ac, ad, i, r, H, s, I, ae, J, t, K, af, L, h int32
	var u, ag, v, ah, ai, N, aj, ak, f, O, al, am, P, Q int32
	R = m.G0
	d = R - 16
	m.G0 = d
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(w)+88))
	if x != 0 {
		goto i
	}
	b = 0
j:
	T = m.G22
	c = *(*int32)(unsafe.Add(a, uint32(T)))
	if b == c {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)+84))
	if -1 < V {
		goto e
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(X)+84))
	if -1 < y {
		goto f
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if Y&64 == 0 {
		goto f
	}
	z = 1
	if b == c {
		g = z
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if j == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= A {
		goto m
	}
	E = 0
n:
	v = E
g:
	if v == 0 {
		goto d
	}
k:
	Fn9884(m, w, d+12, d+8, d+4)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn9747(m, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fn9747(m, ai)
	a = m.M
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 42082
	aj = m.G6
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	f = m.Env.PyObject_CallFunction(m, ak, N+24710, d)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if f != 0 {
		goto o
	}
	Fn9747(m, O)
	a = m.M
d:
	m.G0 = d + 16
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(x)+4))
	b = S
	goto j
e:
	ag = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	v = ag
	goto g
f:
	if y&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= o {
		goto p
	}
	u = 0
h:
	v = u
	goto g
a:
	E = g
	goto n
l:
	n = b
q:
	if n == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if D != c {
		n = D
		goto q
	}
	g = z
	goto a
m:
	k = j + 16
	l = A + -1
s:
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	C = base.B2i32(B == c)
	if B == c {
		g = C
		goto a
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto s
	}
	g = C
	goto a
r:
	Z = m.G14
	g = base.B2i32(c == Z)
	goto a
p:
	p = c + 16
	F = o
t:
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == aa {
		goto u
	}
	G = F + -1
	if G != 0 {
		p = p + 4
		F = G
		goto t
	}
	q = 0
v:
	e = *(*int32)(unsafe.Add(a, uint32(c+16+q<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+84))
	if -1 < ac {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if ad&64 == 0 {
		goto b
	}
	i = 1
	if b == e {
		h = i
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto w
	}
	H = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if H < 1 {
		goto b
	}
	s = r + 16
	I = H
x:
	ae = *(*int32)(unsafe.Add(a, uint32(s)))
	if ae == e {
		h = i
		goto c
	}
	J = I + -1
	if J == 0 {
		goto b
	}
	s = s + 4
	I = J
	goto x
u:
	u = 1
	goto h
c:
	u = h
	goto h
y:
	h = 0
	goto c
b:
	L = q + 1
	if L != o {
		q = L
		goto v
	}
	goto y
w:
	t = b
z:
	if t == 0 {
		goto A
	}
	K = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if K != e {
		t = K
		goto z
	}
	h = i
	goto c
A:
	af = m.G14
	if e == af {
		h = i
		goto c
	}
	goto b
o:
	m.Env.PyException_SetCause(m, f, O)
	a = m.M
	al = m.G6
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	m.Env.PyErr_SetObject(m, am, f)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
}
func Fn9951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn9747(m, b)
	a = m.M
	Fn9747(m, i)
	a = m.M
	Fn9747(m, j)
	a = m.M
	Fn9747(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn9908(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24710
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+49421, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn9907(m, A, 2)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 98896
	goto k
}
