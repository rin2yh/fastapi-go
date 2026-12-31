//go:build !arm64 && !amd64

package p59

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p58"
	"unsafe"
)

func Fn190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, c, d, b, j, k, l, n, o, p, q, r, e, f, s, t int32
	var g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	m.T0[l2].(func(*base.Module, int32, int32))(m, c+8, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l1 == 0 {
		goto d
	}
	m.Env.Free(m, l0)
	a = m.M
d:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if -1 < k {
		goto e
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if l&64 != 0 {
		goto f
	}
e:
	n = m.G1
	o = m.G7
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	m.Env.PyErr_SetString(m, p, n+28438)
	a = m.M
g:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	if 0 < r {
		goto h
	}
	Fn224(m, d)
	a = m.M
b:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if 0 < t {
		goto c
	}
	Fn224(m, b)
	a = m.M
a:
	m.G0 = c + 16
	return
f:
	m.Env.PyErr_SetObject(m, b, d)
	a = m.M
	goto g
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, c, e, k, b, l, n, u, f, o, v, p, q, w, x, y int32
	var d, g, r, h, i, j int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	e = 1
	k = 4
	s = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(s)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(s)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = 4
	if uint32(l) < uint32(l4) {
		goto h
	}
	n = l
i:
	u = m.Env.Posix_memalign(m, c+12, n, b)
	a = m.M
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	o = l5 * l1
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, f, l2, o)
j:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = 0
k:
	h = b
	i = r
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	r = e
	goto k
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto l
	}
	g = l4
	goto d
g:
	v = m.Env.Realloc(m, l2, b)
	a = m.M
	d = v
	goto b
h:
	n = l4
	goto i
l:
	if uint32(l4) <= uint32(b) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 4
	if uint32(p) < uint32(l4) {
		goto n
	}
	q = p
o:
	w = m.Env.Posix_memalign(m, c+8, q, b)
	a = m.M
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
m:
	y = m.Env.Malloc(m, b)
	a = m.M
	d = y
	goto b
n:
	q = l4
	goto o
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, o, c, i, d, j, k, e, p, q, r, s, t, f, l, u int32
	var n, b, v, g int32
	var w, x, y, z, A, B, C, D int64
	h = 0
	o = m.G0
	c = o - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	i = m.Env.PyDict_GetItemRef(m, l2, l3, c+12)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn281(m, l0, l1, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = c + 64
	return
d:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto e
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if r == 2 {
		goto f
	}
	Fn187(m, c+63)
	a = m.M
f:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if q == t {
		goto d
	}
	f = c + 24
	l = 0
	u = m.G0
	n = 48
	b = u - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	m.G0 = b + n
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	g = c + 24
	A = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	goto a
e:
	Fn189(m, c+24)
	a = m.M
	goto g
}
func Fn297(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, b, h, d, l, n, o, p, q, r, e, i, s, j, c int32
	var t, f, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G int64
	g = 0
	k = m.G0
	b = k - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = m.Env.PyIter_NextItem(m, l1, b+8)
	a = m.M
	if h < g {
		goto c
	}
	if h != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
a:
	m.G0 = b + 96
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	f = b + 56
	z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = G
	u = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	goto a
e:
	Fn189(m, b+56)
	a = m.M
	goto b
f:
	e = b + 56
	i = 0
	s = m.G0
	j = 48
	c = s - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(i)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(t)
	Fn3039(m, c+36, c+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	m.G0 = c + j
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1])))
	if o == 2 {
		goto g
	}
	Fn187(m, b+95)
	a = m.M
g:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
	if n != q {
		goto f
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn301(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, g, e, o, p, q, r, f, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+203277, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	h = m.G2
	s = Fn302(m, b+8, e+203283, f, g+f, h+39)
	a = m.M
	t = Fn302(m, s, e+203287, 5, b+f, h+40)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, e, b, n, o, p, f, q, g, c, r, h, i, s, d, j int32
	var t, k int32
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&e != 0 {
		goto a
	}
	p = m.G6
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f {
		goto b
	}
	q = m.G6
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
c:
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto d
	}
	r = m.G6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 526372
e:
	m.G0 = b + 16
	return
d:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+12)
	a = m.M
	if j == d {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = d
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	goto e
f:
	Fn239(m, l0+8)
	a = m.M
	k = 1
	goto g
}
func Fn361(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, i, e, s, t, u, v, w, f, j, x, k, b, y, g int32
	var h, z, d, l, n, A, o, p int32
	var B, C, D, E, F, G, H, I, q int64
	r = m.G0
	c = r - 80
	m.G0 = c
	i = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if i != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if u == 2 {
		goto d
	}
	Fn187(m, c+79)
	a = m.M
d:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if t == w {
		goto e
	}
	f = c + 40
	j = 0
	x = m.G0
	k = 48
	b = x - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	m.G0 = b + k
f:
	g = c + 40
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	h = m.G1
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 205232
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	l = m.G2
	q = 32
	n = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(l+28)<<(uint(q)%64) | base.I64_extend_i32_u(d+n)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(l+n)<<(uint(q)%64) | base.I64_extend_i32_u(d)
	A = m.G1
	Fn217(m, A+3518, d+16, h+525884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a:
	m.G0 = c + 80
	return i
c:
	Fn189(m, c+40)
	a = m.M
	goto f
}
func Fn366(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, i, j, e, t, u, v, w, x, f, k, y, l, b, z int32
	var g, h, A, d, n, o, B, p, q int32
	var C, D, E, F, G, H, I, J, r int64
	s = m.G0
	c = s - 80
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
b:
	j = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if j != 0 {
		goto c
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto d
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[1])))
	if v == 2 {
		goto e
	}
	Fn187(m, c+79)
	a = m.M
e:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if u == x {
		goto f
	}
	f = c + 40
	k = 0
	y = m.G0
	l = 48
	b = y - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = b + l
g:
	g = c + 40
	G = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	h = m.G1
	A = m.G0
	d = A - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 35
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 205261
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 525444
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	n = m.G2
	r = 32
	o = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(n+28)<<(uint(r)%64) | base.I64_extend_i32_u(d+o)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(n+o)<<(uint(r)%64) | base.I64_extend_i32_u(d)
	B = m.G1
	Fn217(m, B+3518, d+16, h+525900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a:
	m.G0 = c + 80
	return j
d:
	Fn189(m, c+40)
	a = m.M
	goto g
}
func Fn412(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, g, d, h, o, i, j, f, k, x, p, l, n, q int32
	var y, z, r, A, B, c, C, D, s, t, E, F, e, G, u int32
	v = m.G0
	b = v - 48
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = m.Env.PyTuple_New(m, d)
	a = m.M
	if h == 0 {
		goto b
	}
	if d == 0 {
		goto c
	}
	o = d << 2
	i = o
	j = h + 16
	f = 0
	k = g
d:
	if i != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	s = f
f:
	if d != s {
		goto g
	}
c:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	if w == t {
		goto h
	}
	m.Env.Free(m, g)
	a = m.M
h:
	m.G0 = b + 48
	return
g:
	E = m.G1
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	G = m.G1
	u = G + 595048
	Fn781(m, 0, e+8, u, e+12, u, E+40357, 223, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = m.G1
	Fn167(m, D+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	if n == g+o {
		s = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	z = m.G1
	r = b + 8
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if A == 2 {
		goto i
	}
	Fn437(m, r)
	a = m.M
i:
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 221
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z + 40247
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	p = 4
	l = f + 1
	n = k + p
	q = i + -4
	if q != 0 {
		i = q
		j = j + p
		f = l
		k = n
		goto d
	}
	goto a
	goto a
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, e, d, p, g, q, f, r, h, s, i, t int32
	var j, c, u int32
	var v, w, x, y, z, A, B, C int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if n&64 != 0 {
		goto c
	}
	o = m.G29
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	p = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < g {
		goto d
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
d:
	f = m.Env.Malloc(m, int32(8))
	a = m.M
	if f == 0 {
		goto e
	}
	r = m.G15
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s + 525964
b:
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 32
	return
e:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	i = 0
	t = m.G0
	j = 48
	c = t - j
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(i)
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(u)
	Fn3039(m, c+36, c+47)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	m.G0 = c + j
	goto b
	goto b
}
func Fn467(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, c, h, e, q, r, s, t, u, f, i, v, j, b, w, x int32
	var g, k, l, y, d, z, n, A, B, C, o int32
	var D, E, F, G int64
	p = m.G0
	c = p - 48
	m.G0 = c
	h = m.Env.PyObject_LengthHint(m, l1, int32(0))
	a = m.M
	if -1 < h {
		o = h
		goto a
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if s == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if r == u {
		goto d
	}
	f = c + 8
	i = 0
	v = m.G0
	j = 48
	b = v - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	m.G0 = b + j
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if x != 1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+32))
	k = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if k != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
h:
	m.Env.PyErr_WriteUnraisable(m, l1)
	a = m.M
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = c + 48
	return
d:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn189(m, c+8)
	a = m.M
	goto e
g:
	B = *(*int32)(unsafe.Add(a, uint32(g+4)))
	C = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, k, B, C)
	a = m.M
	goto h
f:
	l = m.G1
	y = m.G0
	d = y - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 205095
	z = m.G2
	n = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(z+n)<<32 | base.I64_extend_i32_u(d)
	A = m.G1
	Fn217(m, A+3861, d+n, l+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, z, d, A, h, P, B, C, Q, l, D, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, i, E, e, n, o, p, F, ac, ad int32
	var s, ae, af, t, G, H, ag, q, u, I, ah, v, ai, w, aj, x int32
	var j, r, ak, J, k, al, y, am, g, K, L, an, ao, ap, aq, ar int32
	var as, at int32
	var f, c, au, N int64
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 3256155501228994608
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	d = 10
	A = base.I32_div_u_s(z, d)
	h = 48
	P = A + h
	*(*uint8)(unsafe.Add(a, uint32(b)+5)) = uint8(P)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	C = base.I32_div_u_s(B, d)
	Q = C + h
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(Q)
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	D = base.I32_div_u_s(l, d)
	R = base.I32_rem_u_s(D, d)
	S = R | h
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(S)
	T = base.I32_div_u_s(l, int32(100))
	U = base.I32_rem_u_s(T, d)
	V = U | h
	*(*uint8)(unsafe.Add(a, uint32(b)+1)) = uint8(V)
	W = base.I32_div_u_s(l, int32(1000))
	X = base.I32_rem_u_s(W, d)
	Y = X | h
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = l - D*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(Z)
	aa = z - A*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+6)) = uint8(aa)
	ab = B - C*d | h
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(ab)
	i = b + 12
	E = 3
	e = 0
g:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+e))))
	o = base.I32_extend8_s(n)
	if o < 0 {
		goto h
	}
	if ((b+3)&-4-b-e)&3 != 0 {
		goto i
	}
	if uint32(E) <= uint32(e) {
		j = e
		goto f
	}
	p = e
j:
	F = b + p
	ac = *(*int32)(unsafe.Add(a, uint32(F+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if (ac|ad)&-2139062144 != 0 {
		j = p
		goto f
	}
	s = p + 8
	if uint32(s) < uint32(E) {
		p = s
		goto j
	}
	j = s
f:
	if uint32(d) <= uint32(j) {
		k = j
		goto b
	}
	r = j
k:
	ak = int32(*(*int8)(unsafe.Add(a, uint32(b+r))))
	if ak < 0 {
		k = r
		goto b
	}
	J = r + 1
	if d != J {
		r = J
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
m:
	al = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if al != 1 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	y = m.G1
	am = m.G0
	g = am - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(g))) = y + 475794
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 594924
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = b + 24
	K = m.G2
	N = 32
	L = 8
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = base.I64_extend_i32_u(K+28)<<(uint(N)%64) | base.I64_extend_i32_u(g+L)
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = base.I64_extend_i32_u(K+L)<<(uint(N)%64) | base.I64_extend_i32_u(g)
	an = m.G1
	Fn217(m, an+3518, g+16, y+594940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto l
b:
	if uint32(k) < uint32(d) {
		e = k
		goto g
	}
	goto o
i:
	k = e + 1
	goto b
h:
	f = 1103806595072
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+76202+n))))
	switch af + -2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	default:
		c = f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto m
d:
	k = x + 1
	goto b
c:
	w = e + 2
	if uint32(d) <= uint32(w) {
		c = 0
		goto a
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(b+w))))
	if aj <= -65 {
		x = w
		goto d
	}
	c = 2203318222848
	goto a
s:
	u = int32(*(*int8)(unsafe.Add(a, uint32(b+H))))
	switch n + -240 {
	case 0:
		goto t
	default:
	case 4:
		goto u
	}
	if 2 < uint32((o+15)&255) {
		c = f
		goto a
	}
	if u < -64 {
		goto e
	}
	c = f
	goto a
v:
	q = int32(*(*int8)(unsafe.Add(a, uint32(b+G))))
	switch n + -224 {
	case 0:
		goto w
	default:
	case 13:
		goto x
	}
	if uint32((o+31)&255) < 12 {
		goto y
	}
	if o&-2 != -18 {
		c = f
		goto a
	}
	if q < -64 {
		goto c
	}
	c = f
	goto a
z:
	ag = int32(*(*int8)(unsafe.Add(a, uint32(b+t))))
	if -65 < ag {
		c = f
		goto a
	}
	x = t
	goto d
r:
	H = e + 1
	if uint32(H) < uint32(d) {
		goto s
	}
	c = 0
	goto a
q:
	G = e + 1
	if uint32(G) < uint32(d) {
		goto v
	}
	c = 0
	goto a
p:
	t = e + 1
	if uint32(t) < uint32(d) {
		goto z
	}
	c = 0
	goto a
x:
	if -97 < q {
		c = f
		goto a
	}
	goto c
w:
	if q&-32 == -96 {
		goto c
	}
	c = f
	goto a
y:
	if q < -64 {
		goto c
	}
	c = f
	goto a
e:
	I = e + 2
	if uint32(I) < uint32(d) {
		goto A
	}
	c = 0
	goto a
u:
	if -113 < u {
		c = f
		goto a
	}
	goto e
t:
	if uint32((u+112)&255) < 48 {
		goto e
	}
	c = f
	goto a
A:
	ah = int32(*(*int8)(unsafe.Add(a, uint32(b+I))))
	if !(ah <= -65) {
		c = 2203318222848
		goto a
	}
	v = e + 3
	if uint32(d) <= uint32(v) {
		c = 0
		goto a
	}
	ai = int32(*(*int8)(unsafe.Add(a, uint32(b+v))))
	if ai < -64 {
		x = v
		goto d
	}
	c = 3302829850624
	goto a
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, ao, ap, aq)
	a = m.M
	m.G0 = b + 32
	return at
}
func Fn472(m *base.Module, l0 int32) int64 {
	e := m.M
	var d, k, l, f, a, c, n, b, g, o, p int32
	var h, i, j int64
	d = int32(*(*uint16)(unsafe.Add(e, uint32(l0))))
	k = base.I32_rem_u_s(d, int32(100))
	if k == 0 {
		l = base.I32_rem_u_s(d, int32(400))
		f = l
	} else {
		f = d & 3
	}
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+3)))
	c = base.B2i32(f == 0)
	n = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+2)))
	switch n + -1 {
	case 0:
		b = a
	case 1:
		b = a + 31
	case 2:
		b = c + a + 59
	case 3:
		b = c + a + 90
	case 4:
		b = c + a + 120
	case 5:
		b = c + a + 151
	case 6:
		b = c + a + 181
	case 7:
		b = c + a + 212
	case 8:
		b = c + a + 243
	case 9:
		b = c + a + 273
	case 10:
		b = c + a + 304
	default:
		b = c + a + 334
	}
	h = base.I64_extend_i32_u(d)
	if d != 0 {
		i = h + -1
		g = base.I32_wrap_i64(i) & 65535
		o = base.I32_div_u_s(g, int32(100))
		p = base.I32_div_u_s(g, int32(400))
		j = int64(uint64(i)>>2) - base.I64_extend_i32_u(o) + base.I64_extend_i32_u(p) + 1
	} else {
		j = 0
	}
	return (h*365+base.I64_extend_i32_u(b+-1)&65535+j)*86400 + -62167219200
}
func Fn484(m *base.Module, l0 int32) {
	a := m.M
	var n, d, o, e, f, g, h, p, q, b, r, s, i, j, c, t int32
	var u, k, l int32
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if 0 < o {
		goto d
	}
	Fn224(m, d)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+228))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
	if h != 1 {
		goto e
	}
	Fn486(m, l0+228)
	a = m.M
e:
	Fn487(m, l0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)+216))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+220))
	Fn488(m, p, q)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto f
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if c == 0 {
		goto b
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	Fn224(m, c)
	a = m.M
	return
d:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto c
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	return
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn492(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, x, b, y, r int32
	var s, t, u, z int32
	var A, j, B, v, w, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			A = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (A ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -128
						B = *(*int64)(unsafe.Add(a, uint32(h)))
						v = -9187201950435737472
						w = B & v
						if w == v {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = w ^ -9187201950435737472
				}
				x = m.G1
				b = *(*int32)(unsafe.Add(a, uint32(i-base.I32_wrap_i64(base.I64_ctz(c))<<1&240+-16)))
				y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
				if 0 < y {
					r = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < r {
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = s
						if s != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, b)
							a = m.M
						}
					}
				} else {
					Fn224(m, b)
					a = m.M
				}
				t = l + -1
				if t != 0 {
					l = t
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		u = d << 4
		if u+d == -25 {
		} else {
			z = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, z-u+-16)
			a = m.M
		}
	}
	return
}
func Fn497(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, e, l, f, n, g, o, p, h, q, w, c, x, r int32
	var s, t int32
	var y, i, z, u, v, d int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			y = *(*int64)(unsafe.Add(a, uint32(b)))
			e = b
			l = k
			f = b + 8
			i = (y ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					q = f
					d = i
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -128
						z = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = z & u
						if v == u {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					d = v ^ -9187201950435737472
				}
				w = m.G1
				c = *(*int32)(unsafe.Add(a, uint32(h-base.I32_wrap_i64(base.I64_ctz(d))<<1&240+-4)))
				x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
				if 0 < x {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
				t = l + -1
				if t != 0 {
					e = h
					l = t
					f = q
					i = (d + -1) & d
					continue
				}
				break
				break
			}
		}
		m.Env.Free(m, b-j<<4+-16)
		a = m.M
	}
	return
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, c, k, l, f, g, d, e, h, i int32
	j = m.G0
	b = j - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	k = m.G15
	if l4 == k {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	if l&255 != 0 {
		goto e
	}
	if c != 0 {
		goto f
	}
	f = 0
g:
	Fn591(m, l1+144, f, l2, l3, l4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
b:
	m.G0 = b + 48
	return
h:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if l3 != 0 {
		goto i
	}
	e = 1
c:
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= h {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = h + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l3
	i = b + 12
	Fn545(m, l0+8, i)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	Fn418(m, i)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g < 1073741824 {
		goto k
	}
	goto a
f:
	f = l1 + 212
	goto g
i:
	d = m.Env.Malloc(m, l3)
	a = m.M
	if d == 0 {
		goto h
	}
	if l3 == 0 {
		e = d
		goto c
	}
	base.MemoryCopy(m, d, l2, l3)
	e = d
	goto c
}
func Fn536(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, g, o, p, q, e, d, r, f, s, c, h, i, t, j int32
	var k int32
	var u, v, w, x, l int64
	n = m.G0
	b = n - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn335(m, g)
	a = m.M
	if o != 0 {
		goto b
	}
	Fn447(m, b+8)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if p == 1 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = -1
	j = 8
	k = b + j
	Fn545(m, l0+j, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	Fn418(m, k)
	a = m.M
d:
	m.G0 = b + 80
	return
c:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	f = m.G1
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 205864
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 525444
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	h = m.G2
	l = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(l)%64) | base.I64_extend_i32_u(c)
	t = m.G1
	Fn217(m, t+3518, c+16, f+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = Fn334(m, g)
	a = m.M
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto d
}
func Fn544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, p, d, q, r, s, t, u, e, g, v, h, b, w, f int32
	var i, j, k, l int32
	var x, y, z, A, B, C, D, E, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	p = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if -1 < p {
		n = 0
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if s == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if r == u {
		goto f
	}
	e = c + 8
	g = 0
	v = m.G0
	h = 48
	b = v - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	Fn3039(m, b+36, b+47)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	m.G0 = b + h
g:
	f = c + 8
	B = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	n = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 48
	return
f:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto g
}
func Fn566(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, e, h, b, o, p, i, f, g, d, c, q, r, j, k int32
	var s int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l != 1 {
		goto d
	}
	i = l1 + 4
e:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(d) < uint32(c) {
		goto a
	}
	if uint32(f) < uint32(d) {
		goto a
	}
	if c == f {
		goto c
	}
	if c == 0 {
		goto f
	}
	q = int32(*(*int8)(unsafe.Add(a, uint32(g+c))))
	if q <= -65 {
		goto a
	}
f:
	if d == f {
		goto c
	}
	r = int32(*(*int8)(unsafe.Add(a, uint32(g+d))))
	if r <= -65 {
		goto a
	}
c:
	j = d - c
	k = g + c
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
a:
	s = m.G1
	Fn2784(m, g, f, c, d, s+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n != 0 {
		i = l1 + 12
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if b == 0 {
		goto b
	}
	if uint32(b) < uint32(e) {
		goto h
	}
	if e == b {
		goto b
	}
i:
	p = m.G1
	Fn2784(m, h, e, b, e, p+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = e - b
	k = h + b
	goto g
h:
	o = int32(*(*int8)(unsafe.Add(a, uint32(h+b))))
	if o < -64 {
		goto i
	}
	goto b
	goto b
}
func Fn600(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, c, f, p, g, q, r, s, t, h, u, i, v, j int32
	var w, x, d, y, k, e, l, z int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if c <= -1 {
		x = m.G0
		d = x - 16
		m.G0 = d
		if c != -1 {
			l = m.G1
			Fn217(m, l+205296, 125, l+525932)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			y = m.G2
			k = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(y+k)<<32 | base.I64_extend_i32_u(e+525684)
			Fn217(m, e+3861, d+k, e+525916)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		g = b + 12
		Fn415(m, g, l0+36)
		a = m.M
		q = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(q+33)<<32 | base.I64_extend_i32_u(g)
		r = m.G1
		Fn214(m, b, r+32677, b+24)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if s == 0 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+16))
			m.Env.Free(m, t)
			a = m.M
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, u)
		a = m.M
		if i == 0 {
			z = m.G1
			Fn167(m, z+525396)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			if v == 0 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			j = m.G1
			w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = w + -1
			m.G0 = b + 32
			return i
		}
	}
}
func Fn640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, C, D, b, E, F, h, e, G, c, i, s, t, H, u, v int32
	var j, k, I, J, K, L, N, l, O, P, Q, R, S, n, f, T int32
	var d, o, w, x, U, y, z, p, q, V, W, X, Y, Z, r, aa int32
	var ab, ac, ad, ae, af, ag, A, ah, ai, g, aj, ak int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B == 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if E == 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != h {
		l = h
		goto b
	}
	e = 1
	G = m.G0
	c = G - 16
	m.G0 = c
	i = e + h
	if uint32(e) <= uint32(i) {
		goto f
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G1
	ai = m.G0
	g = ai - 16
	m.G0 = g
	aj = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aj+68)<<32 | base.I64_extend_i32_u(g+15)
	ak = m.G1
	Fn217(m, ak+3861, g, ah+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = m.G1
	Fn217(m, A+211140, 81, A+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(Q)
	Fn644(m, l0, b, D, C)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != -1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != n {
		r = n
		goto d
	}
	f = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	o = f + n
	if uint32(f) <= uint32(o) {
		goto h
	}
	w = 0
	Fn257(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = 44
	*(*uint8)(unsafe.Add(a, uint32(O+l))) = uint8(P)
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = N
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 8
	v = t << 1
	if uint32(i) < uint32(v) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(u) {
		goto l
	}
	k = j
m:
	Fn259(m, c+4, t, H, k, e, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 1 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, J, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = v
	goto k
l:
	k = u
	goto m
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	m.G0 = c + 16
	goto i
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 58
	*(*uint8)(unsafe.Add(a, uint32(aa+r))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn615(m, l0, ad, ae, b, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ag + 1
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = Z
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 8
	z = x << 1
	if uint32(o) < uint32(z) {
		goto p
	}
	p = o
q:
	if uint32(p) < uint32(y) {
		goto r
	}
	q = p
s:
	Fn259(m, d+4, x, U, q, f, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = z
	goto q
r:
	q = y
	goto s
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	m.G0 = d + 16
	goto o
}
func Fn642(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, e, p, f, b, q, g, h, r, i, c, j, d, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if n&4 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if i != 2 {
			Fn586(m, l0+8, i, 2)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			return
		}
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	o = m.G16
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < e {
	} else {
		p = m.G16
		*(*int32)(unsafe.Add(a, uint32(p))) = e + 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	}
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b == 0 {
		Fn2746(m, 8, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = m.G16
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = b
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r + 526372
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		return
	}
}
func Fn657(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, e, f, p, q, g, r, d, s, c, h, i, t int32
	var u int32
	var j, k, v int64
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if n != 1 {
		goto b
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(o)
	e = m.G2
	j = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(e+32)<<(uint(j)%64) | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(e+63)<<(uint(j)%64) | base.I64_extend_i32_u(b+23)
	f = m.G1
	p = Fn421(m, b+8, f+517956, f+594, b+24)
	a = m.M
	if p != 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 48
	return
a:
	d = m.G1
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	h = m.G2
	k = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(k)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(k)%64) | base.I64_extend_i32_u(c)
	t = m.G1
	Fn217(m, t+3518, c+16, d+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(q+32)<<32 | base.I64_extend_i32_u(l1)
	g = m.G1
	r = Fn421(m, b+8, g+517956, g+643, b+24)
	a = m.M
	if r == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn659(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, e, f, d, s, c, g, h int32
	var t int32
	var u, i int64
	j = m.G0
	b = j - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 517956
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 8
	l = Fn777(m, b+16, b+40)
	a = m.M
	if l != 0 {
		d = m.G1
		s = m.G0
		c = s - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = d + 461777
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495332
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		t = m.G1
		Fn217(m, t+3518, c+16, d+594476)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
		u = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
		o = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(o+33)<<32 | base.I64_extend_i32_u(b+16)
		p = m.G1
		Fn214(m, l0, p+3861, b+40)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if q == 0 {
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b)+20))
			m.Env.Free(m, r)
			a = m.M
		}
		e = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l2)
				a = m.M
			}
		}
		m.G0 = b + 64
		return
	}
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, C, D, b, E, F, h, e, G, c, i, s, t, H, u, v int32
	var j, k, I, J, K, L, N, l, O, P, Q, R, S, n, f, T int32
	var d, o, w, x, U, y, z, p, q, V, W, X, Y, Z, r, aa int32
	var ab, ac, ad, ae, af, ag, A, ah, ai, g, aj, ak int32
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if B == 1 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if E == 1 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if F != h {
		l = h
		goto b
	}
	e = 1
	G = m.G0
	c = G - 16
	m.G0 = c
	i = e + h
	if uint32(e) <= uint32(i) {
		goto f
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	ah = m.G1
	ai = m.G0
	g = ai - 16
	m.G0 = g
	aj = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(aj+68)<<32 | base.I64_extend_i32_u(g+15)
	ak = m.G1
	Fn217(m, ak+3861, g, ah+494096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	A = m.G1
	Fn217(m, A+211140, 81, A+494208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(Q)
	Fn673(m, l0, b, D, C)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R != -1 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if S != n {
		r = n
		goto d
	}
	f = 1
	T = m.G0
	d = T - 16
	m.G0 = d
	o = f + n
	if uint32(f) <= uint32(o) {
		goto h
	}
	w = 0
	Fn257(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = 44
	*(*uint8)(unsafe.Add(a, uint32(O+l))) = uint8(P)
	goto a
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = N
	goto b
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = 8
	v = t << 1
	if uint32(i) < uint32(v) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(u) {
		goto l
	}
	k = j
m:
	Fn259(m, c+4, t, H, k, e, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 1 {
		goto n
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, J, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	j = v
	goto k
l:
	k = u
	goto m
n:
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	m.G0 = c + 16
	goto i
c:
	return
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + 1
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ab = 58
	*(*uint8)(unsafe.Add(a, uint32(aa+r))) = uint8(ab)
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = -1
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)))
	af = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn617(m, l0, ad, ae, b, af)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ag + 1
	goto c
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = Z
	goto d
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = 8
	z = x << 1
	if uint32(o) < uint32(z) {
		goto p
	}
	p = o
q:
	if uint32(p) < uint32(y) {
		goto r
	}
	q = p
s:
	Fn259(m, d+4, x, U, q, f, f)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	p = z
	goto q
r:
	q = y
	goto s
t:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y
	m.G0 = d + 16
	goto o
}
func Fn747(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, e, f, c, n, o, g, h, d, p, q, i, j, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
	} else {
		k = m.G1
		l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
		if 0 < l {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = f
				if f != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		} else {
			Fn224(m, b)
			a = m.M
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
	} else {
		n = m.G1
		o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
		if 0 < o {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		} else {
			Fn224(m, c)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		p = m.G1
		q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
		if 0 < q {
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
		} else {
			Fn224(m, d)
			a = m.M
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r < 1 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, s)
		a = m.M
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t < 1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, u)
		a = m.M
	}
	return
}
func Fn751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, f, o, p, g, c, d, q, r, s, h, t, u, v, i int32
	var j, k, e, l, w int32
	var x, y, z, A int64
	n = m.G0
	b = n - 48
	m.G0 = b
	f = m.G1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))))
	if o != 3 {
		goto a
	}
	h = f + 512728
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = m.G8
	Fn222(m, b+8, u, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 1 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + -1
	if k != i {
		goto d
	}
	Fn486(m, l1+216)
	a = m.M
d:
	Fn487(m, l1)
	a = m.M
e:
	m.G0 = b + 48
	return
f:
	w = m.G1
	Fn225(m, b+16, w+40902, 21)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 513376
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 67804
	q = m.G2
	Fn196(m, b+8, d+512688, q+134, d+40902, 21, c+4)
	a = m.M
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = s
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, e+8, l1, int32(224))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+232)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto e
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, k, W, X, Y, l, g, Z, b, n, C, D, aa, E, F, o int32
	var p, ab, ac, ad, ae, af, q, h, G, ag, c, ah, ai, r, H, i int32
	var I, J, aj, d, s, K, L, ak, N, O, t, u, al, am, an, ao int32
	var ap, aq, ar, P, v, w, x, Q, f, as, j, at, e, y, R, S int32
	var au, T, U, z, A, av, aw, ax, ay, az, B, aA, aB, aC int32
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = X
a:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != f {
		B = f
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	y = j + f
	if uint32(j) <= uint32(y) {
		goto f
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y != l {
		q = l
		goto c
	}
	g = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	n = g + l
	if uint32(g) <= uint32(n) {
		goto g
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(G+q))) = uint8(ag)
	if k == 0 {
		f = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = ai
	H = k
	i = h
	I = G
h:
	if uint32(c) <= uint32(r-i) {
		P = r
		v = i
		w = I
		goto d
	}
	J = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = c + i
	if uint32(c) <= uint32(s) {
		goto i
	}
	K = 0
	Fn257(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = af
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = 8
	F = D << 1
	if uint32(n) < uint32(F) {
		goto k
	}
	o = n
l:
	if uint32(o) < uint32(E) {
		goto m
	}
	p = o
n:
	Fn259(m, b+4, D, aa, p, g, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = F
	goto l
m:
	p = E
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto j
p:
	f = x
	goto a
d:
	if c == 0 {
		goto q
	}
	base.MemoryCopy(m, w+v, ah, c)
q:
	x = v + c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	Q = H + -1
	if Q != 0 {
		r = P
		H = Q
		i = x
		I = w
		goto h
	}
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = aq
	v = ar
	w = ap
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = 8
	O = L << 1
	if uint32(s) < uint32(O) {
		goto s
	}
	t = s
t:
	if uint32(t) < uint32(N) {
		goto u
	}
	u = t
v:
	Fn259(m, d+4, L, ak, u, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = O
	goto t
u:
	u = N
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao
	m.G0 = d + 16
	goto r
b:
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = 125
	*(*uint8)(unsafe.Add(a, uint32(aB+B))) = uint8(aC)
	return
x:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = az
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(y) < uint32(U) {
		goto y
	}
	z = y
z:
	if uint32(z) < uint32(T) {
		goto A
	}
	A = z
B:
	Fn259(m, e+4, S, au, A, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	z = U
	goto z
A:
	A = T
	goto B
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ay
	m.G0 = e + 16
	goto x
}
func Fn753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, n, d, e, o, p, q, r, f, s, g, t, u, v int32
	var w, x, h, y, z, A, i, B, C, D, E, c int32
	var j int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch l {
	default:
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
		d = m.G2
		e = b + 8
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
		j = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(d+65)<<(uint(j)%64) | base.I64_extend_i32_u(e)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(d+66)<<(uint(j)%64) | base.I64_extend_i32_u(b+12)
		o = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn421(m, p, q, o+33121, b+16)
		a = m.M
		c = r
	case 1:
		f = m.G1
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
		t = *(*int32)(unsafe.Add(a, uint32(f+602940+g<<2)))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(f+491496+g))))
		v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		w = *(*int32)(unsafe.Add(a, uint32(v)+12))
		x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, s, t, u)
		a = m.M
		c = x
	case 2:
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		z = *(*int32)(unsafe.Add(a, uint32(h)+4))
		A = Fn436(m, l1, y, z)
		a = m.M
		c = A
	case 3:
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		B = *(*int32)(unsafe.Add(a, uint32(i)))
		C = *(*int32)(unsafe.Add(a, uint32(i)+4))
		D = *(*int32)(unsafe.Add(a, uint32(C)+16))
		E = m.T0[D].(func(*base.Module, int32, int32) int32)(m, B, l1)
		a = m.M
		c = E
	}
	m.G0 = b + 32
	return c
}
func Fn754(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, c, d, i, e, q, r, s, t, u, f, j, v, k, b int32
	var w, g, l, n, o, x int32
	var y, z, A, B, C, D, E, F int64
	h = 0
	p = m.G0
	c = p - 48
	m.G0 = c
	d = m.Env.PyTuple_New(m, h)
	a = m.M
	if d == h {
		goto b
	}
	i = m.Env.PyObject_Call(m, l1, d, l2)
	a = m.M
	if i == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	l = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = c + 48
	return
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	x = m.G1
	Fn167(m, x+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if s == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if r == u {
		goto e
	}
	f = c + 8
	j = 0
	v = m.G0
	k = 48
	b = v - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	Fn3039(m, b+36, b+47)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	m.G0 = b + k
h:
	g = c + 8
	C = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	l = 1
	goto d
f:
	Fn189(m, c+8)
	a = m.M
	goto h
}
func Fn755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, j, s, t, u, g, c, e, v, w, x, k, y, l, z int32
	var A, h, d, f, B, C, D, n, i, o, p, E, q, F int32
	r = m.G0
	b = r - 48
	m.G0 = b
	j = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))))
	if t != 3 {
		goto a
	}
	k = j + 509068
b:
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if s == y {
		goto c
	}
	l = m.G1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[5]))))
	if z != 3 {
		goto d
	}
	n = l + 509068
e:
	i = *(*int32)(unsafe.Add(a, uint32(n)))
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < o {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
g:
	m.G0 = b + 48
	return
h:
	q = 16
	F = m.G1
	Fn225(m, b+q, F+40522, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	p = 16
	E = m.G1
	Fn225(m, b+p, E+40522, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G0
	g = 16
	c = u - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 509832
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 67804
	v = m.G2
	Fn196(m, b+8, e+509028, v+24, e+40522, g, c+4)
	a = m.M
	m.G0 = c + g
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = x
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
d:
	A = m.G0
	h = 16
	d = A - h
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + 509832
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 67804
	B = m.G2
	Fn196(m, b+8, f+509028, B+24, f+40522, h, d+4)
	a = m.M
	m.G0 = d + h
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = D
	goto e
}
func Fn761(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, J, b, h, k, v, K, c, l, w, x, L, y, z, n, o int32
	var N, O, P, Q, f, p, R, A, B, S, T, C, e, D, g, U int32
	var i, j, E, V, d, q, F, G, W, H, I, r, s, X, Y, Z int32
	var aa, ab, t, ac, ad, ae int32
	var af int64
	u = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	if l2 == u {
		goto a
	}
	h = b + 4
	k = 1
	v = l2 << (uint(k) % 32)
	K = m.G0
	c = K - 16
	m.G0 = c
	l = v + 0
	if uint32(v) <= uint32(l) {
		goto c
	}
	w = 0
	Fn257(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = l1
	p = -1
d:
	if p == -1 {
		goto e
	}
	C = f
	e = p
	D = -1
f:
	if uint32(e) < 128 {
		goto g
	}
	g = 2
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(g) <= uint32(U-i) {
		goto b
	}
	j = b + 4
	E = 1
	V = m.G0
	d = V - 16
	m.G0 = d
	q = g + i
	if uint32(g) <= uint32(q) {
		goto i
	}
	F = 0
	Fn257(m, F, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	L = *(*int32)(unsafe.Add(a, uint32(h)+4))
	y = 8
	z = x << 1
	if uint32(l) < uint32(z) {
		goto k
	}
	n = l
l:
	if uint32(n) < uint32(y) {
		goto m
	}
	o = n
n:
	Fn259(m, c+4, x, L, o, k, k)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if N != 1 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, O, P)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	n = z
	goto l
m:
	o = y
	goto n
o:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = Q
	m.G0 = c + 16
	goto j
p:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	m.G0 = b + 16
	return
e:
	if f == l1+l2 {
		goto p
	}
	R = m.G1
	A = R + 477012
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(A+B&15))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(B)>>4)))))
	C = f + 1
	e = T
	D = S
	goto f
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = ab + i
	if 127 < uint32(e) {
		goto q
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(e)
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + i
	f = C
	p = D
	goto d
g:
	g = 1
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	H = 8
	I = G << 1
	if uint32(q) < uint32(I) {
		goto s
	}
	r = q
t:
	if uint32(r) < uint32(H) {
		goto u
	}
	s = r
v:
	Fn259(m, d+4, G, W, s, E, E)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto w
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = I
	goto t
u:
	s = H
	goto v
w:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = aa
	m.G0 = d + 16
	goto b
q:
	ac = e&63 | 128
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(ac)
	ad = int32(uint32(e)>>6) | 192
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ad)
	goto r
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, k, W, X, Y, l, g, Z, b, n, C, D, aa, E, F, o int32
	var p, ab, ac, ad, ae, af, q, h, G, ag, c, ah, ai, r, H, i int32
	var I, J, aj, d, s, K, L, ak, N, O, t, u, al, am, an, ao int32
	var ap, aq, ar, P, v, w, x, Q, f, as, j, at, e, y, R, S int32
	var au, T, U, z, A, av, aw, ax, ay, az, B, aA, aB, aC int32
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = V + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if W != 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = X
a:
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	if as != f {
		B = f
		goto b
	}
	j = 1
	at = m.G0
	e = at - 16
	m.G0 = e
	y = j + f
	if uint32(j) <= uint32(y) {
		goto f
	}
	R = 0
	Fn257(m, R, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Y != l {
		q = l
		goto c
	}
	g = 1
	Z = m.G0
	b = Z - 16
	m.G0 = b
	n = g + l
	if uint32(g) <= uint32(n) {
		goto g
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = q + 1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = h
	G = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	ag = 10
	*(*uint8)(unsafe.Add(a, uint32(G+q))) = uint8(ag)
	if k == 0 {
		f = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if c == 0 {
		f = h
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	r = ai
	H = k
	i = h
	I = G
h:
	if uint32(c) <= uint32(r-i) {
		P = r
		v = i
		w = I
		goto d
	}
	J = 1
	aj = m.G0
	d = aj - 16
	m.G0 = d
	s = c + i
	if uint32(c) <= uint32(s) {
		goto i
	}
	K = 0
	Fn257(m, K, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = af
	goto c
g:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	E = 8
	F = D << 1
	if uint32(n) < uint32(F) {
		goto k
	}
	o = n
l:
	if uint32(o) < uint32(E) {
		goto m
	}
	p = o
n:
	Fn259(m, b+4, D, aa, p, g, g)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if ab != 1 {
		goto o
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	o = F
	goto l
m:
	p = E
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ae
	m.G0 = b + 16
	goto j
p:
	f = x
	goto a
d:
	if c == 0 {
		goto q
	}
	base.MemoryCopy(m, w+v, ah, c)
q:
	x = v + c
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = x
	Q = H + -1
	if Q != 0 {
		r = P
		H = Q
		i = x
		I = w
		goto h
	}
	goto p
r:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(l2)))
	ar = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = aq
	v = ar
	w = ap
	goto d
i:
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	N = 8
	O = L << 1
	if uint32(s) < uint32(O) {
		goto s
	}
	t = s
t:
	if uint32(t) < uint32(N) {
		goto u
	}
	u = t
v:
	Fn259(m, d+4, L, ak, u, J, J)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if al != 1 {
		goto w
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, am, an)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = O
	goto t
u:
	u = N
	goto v
w:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = u
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ao
	m.G0 = d + 16
	goto r
b:
	aA = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aA)
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = B + 1
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	aC = 93
	*(*uint8)(unsafe.Add(a, uint32(aB+B))) = uint8(aC)
	return
x:
	az = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = az
	goto b
f:
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	au = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	T = 8
	U = S << 1
	if uint32(y) < uint32(U) {
		goto y
	}
	z = y
z:
	if uint32(z) < uint32(T) {
		goto A
	}
	A = z
B:
	Fn259(m, e+4, S, au, A, j, j)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if av != 1 {
		goto C
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	z = U
	goto z
A:
	A = T
	goto B
C:
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = ay
	m.G0 = e + 16
	goto x
}
func Fn788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, v, b, g, n, w, o, p, x, y, z, c, d, A, h, q int32
	var B, f, i, r, s, C, t, u, j, k, D, E, F, G, H, l int32
	var I int32
	e = l1
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(e) < 128 {
		goto c
	}
	g = e&63 | -128
	n = int32(uint32(e) >> 6)
	if 2048 <= uint32(e) {
		goto d
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(g)
	w = n | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(w)
	c = 2
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c) <= uint32(A-h) {
		l = h
		goto b
	}
	q = 1
	B = m.G0
	f = B - 16
	m.G0 = f
	i = c + h
	if uint32(c) <= uint32(i) {
		goto e
	}
	r = 0
	Fn257(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(e)
	c = 1
	goto a
d:
	o = int32(uint32(e) >> 12)
	p = n&63 | -128
	if !(65535 < uint32(e)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(g)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
		x = o | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(x)
		c = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
	y = o&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(y)
	z = int32(uint32(e)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
	c = 4
	goto a
b:
	if c == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	base.MemoryCopy(m, I+l, b+12, c)
f:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l + c
	m.G0 = b + 16
	return 0
g:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = H
	goto b
e:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = 8
	u = s << 1
	if uint32(i) < uint32(u) {
		goto h
	}
	j = i
i:
	if uint32(j) < uint32(t) {
		goto j
	}
	k = j
k:
	Fn259(m, f+4, s, C, k, q, q)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if D != 1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+8))
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = u
	goto i
j:
	k = t
	goto k
l:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	m.G0 = f + 16
	goto g
}
func Fn790(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, d, c, i, j, k, e, f, g, h, l, n int32
	var p, q, r, s int64
	o = m.G0
	b = o - 64
	m.G0 = b
	d = m.Env.PyObject_Str(m, l1)
	a = m.M
	if d != 0 {
		goto c
	}
	Fn239(m, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	p = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
a:
	m.G0 = b + 64
	return
d:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn423(m, b+12, d)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j == -1 {
		goto e
	}
	f = c
	g = j
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
e:
	if c == 0 {
		k = 0
		f = k
		g = k
		h = 1
		goto b
	}
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto d
	}
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, e, i, c)
f:
	f = c
	g = c
	h = e
	goto b
}
func Fn822(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, p, q, f, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+461464, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 5
	g = m.G2
	r = Fn302(m, b+8, e+461477, f, l0, g+74)
	a = m.M
	s = Fn302(m, r, e+461482, f, b+4, g+75)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, e, p, h, q, r, s, i, t, u, j, k int32
	var l, c, v, w, x, y, z, A, B, C, D, E, F, d int32
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + g
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 9
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, e+473887, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = m.G2
	t = Fn302(m, b+8, e+473896, 11, f, i+39)
	a = m.M
	u = Fn302(m, t, e+473907, h, b+g, i+76)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		d = l
	} else {
		if k&1 != 0 {
			d = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208578, 1)
				a = m.M
				d = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75274, 2)
				a = m.M
				d = A
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, u, P, c, e, g, f, v, w, Q, x, y, h, z, A int32
	var B, C, D, R, S, E, i, d, F, T, G, H, I, U, j, k int32
	var J, V, W, l, K, X, Y, n, o, Z, aa, p, L, ab, ac, ad int32
	var q, r, ae, af, s, N, ag, ah, t int32
	O = m.G0
	b = O - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	Q = m.G1
	x = Q + 489720
	y = 10000
	h = base.I32_div_u_s(f, y)
	z = f - h*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(x+C<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x+(z-C*B)&A<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(S)
	E = g + w
	if 9999999 < uint32(f) {
		g = E
		f = h
		goto e
	}
	i = E
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	J = k + -1
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+489720+j<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(W)
	l = J
i:
	K = 1
	X = Fn786(m, l1, K, K, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = X
a:
	m.G0 = b + 16
	return t
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 9
	r = ad
j:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+-2))) = uint8(af)
	s = q + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		q = s
		r = N
		goto j
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+8+s+-1, 9-s)
	a = m.M
	t = ah
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = Y
k:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+-2))) = uint8(aa)
	p = n + -1
	L = int32(uint32(o) >> 4)
	if L != 0 {
		n = p
		o = L
		goto k
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, b+8+p+-1, 9-p)
	a = m.M
	t = ac
	goto a
f:
	F = i + -2
	T = m.G1
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+489720+(d-I*H)&G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(U)
	j = I
	k = F
	goto g
}
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, f, e, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+63735, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+62999, 15, l0, g+82)
	a = m.M
	s = Fn302(m, r, e+62901, 6, b+f, g+91)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, f, e, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+63160, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+51404, 5, l0, g+88)
	a = m.M
	s = Fn302(m, r, e+62723, 10, b+f, g+85)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn896(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+64691, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 7
	h = m.G2
	s = Fn302(m, b+8, e+52481, g, l0, h+109)
	a = m.M
	t = Fn302(m, s, e+52488, g, b+f, h+110)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, v, Q, c, e, h, f, w, x, R, y, z, i, A int32
	var B, C, D, E, S, T, F, j, d, G, U, H, I, J, V, k int32
	var l, K, W, X, n, L, Y, Z, o, p, aa, ab, q, N, ac, ad int32
	var ae, r, s, af, ag, t, O, ah, ai, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	R = m.G1
	y = R + 489720
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y+D<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+(A-D*C)&B<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(T)
	F = h + x
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+k<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(X)
	n = K
i:
	L = 1
	Y = Fn786(m, l1, L, L, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 9
	s = ae
j:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+s&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(ag)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ai
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 9
	p = Z
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ab)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ad
	goto a
f:
	G = j + -2
	U = m.G1
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(d-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(V)
	k = J
	l = G
	goto g
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, v, w, S, c, g, x, y, T, z, A, B, C, D, E int32
	var U, V, F, h, G, W, H, I, J, K, X, i, L, Y, Z, j int32
	var aa, k, ab, ac, l, ad, ae, n, af, ag, o, ah, ai, p int32
	var d, N, q, e, O, r, f, s, aj, t, P, u, Q int64
	R = m.G0
	b = R - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(v)))
	if w&67108864 != 0 {
		goto c
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	N = d >> 63
	q = d ^ N - N
	if uint64(q) < 1000 {
		h = 20
		f = q
		goto d
	}
	g = 20
	e = q
e:
	x = c + 12 + g
	y = -4
	T = m.G1
	z = T + 489720
	O = 10000
	r = base.I64_div_u_s(e, O)
	A = base.I32_wrap_i64(e - r*O)
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	U = int32(*(*uint16)(unsafe.Add(a, uint32(z+D<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(U)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(z+(A-D*C)&B<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(V)
	F = g + y
	if 9999999 < uint64(e) {
		g = F
		e = r
		goto e
	}
	h = F
	f = r
d:
	if uint64(f) <= 9 {
		i = h
		s = f
		goto f
	}
	G = h + -2
	W = m.G1
	H = base.I32_wrap_i64(f)
	I = 65535
	J = 100
	K = base.I32_div_u_s(H&I, J)
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+489720+(H-K*J)&I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+G))) = uint16(X)
	i = G
	s = base.I64_extend_i32_u(K)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		j = i
		goto h
	}
g:
	L = i + -1
	Y = m.G1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+489720+base.I32_wrap_i64(s)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+12+L))) = uint8(Z)
	j = L
h:
	aa = Fn786(m, l1, base.B2i32(-1 < d), 1, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = aa
a:
	m.G0 = b + 16
	return p
c:
	n = 17
	u = d
i:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+base.I32_wrap_i64(u)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+-2))) = uint8(ag)
	o = n + -1
	Q = int64(uint64(u) >> 4)
	if Q != 0 {
		n = o
		u = Q
		goto i
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+o+-1, 17-o)
	a = m.M
	p = ai
	goto a
b:
	aj = *(*int64)(unsafe.Add(a, uint32(v)))
	k = 17
	t = aj
j:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+477012+base.I32_wrap_i64(t)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+-2))) = uint8(ac)
	l = k + -1
	P = int64(uint64(t) >> 4)
	if P != 0 {
		k = l
		t = P
		goto j
	}
	ad = m.G1
	ae = Fn786(m, l1, 1, ad+476257, 2, b+l+-1, 17-l)
	a = m.M
	p = ae
	goto a
}
func Fn924(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, o, f, p, q, r, g, s, h, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 10
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+67438, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	s = Fn302(m, b+8, e+67448, f, l0+12, g+113)
	a = m.M
	h = 4
	t = Fn302(m, s, e+67458, h, b+h, g+114)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, t int32
	var u, h, v, w, x, y, z, A, B, C, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, k+67700, 14)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	g = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75101, g)
	a = m.M
	if p != 0 {
		c = g
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = Fn783(m, q, r, d, f)
	a = m.M
	if s == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	B = m.G1
	C = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, B+209096, 1)
	a = m.M
	c = C
	goto a
c:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75102, 2)
	a = m.M
	if u != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = Fn783(m, w, x, b, v+521756)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	z = m.G1
	A = Fn838(m, b, z+75099, 2)
	a = m.M
	if A != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn928(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, e, j, d, g, f, n, o, h, p, q, r, s, t int32
	var u, v, i, w, x, y, z, A, B, C, D, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, l+67700, 14)
	a = m.M
	if n != 0 {
		c = j
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	h = 1
	p = m.G1
	q = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75101, h)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	s = *(*int32)(unsafe.Add(a, uint32(e)+8))
	t = Fn783(m, r, s, d, g)
	a = m.M
	if t == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
b:
	C = m.G1
	D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, C+209096, 1)
	a = m.M
	c = D
	goto a
c:
	u = m.G1
	v = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75102, 2)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	z = Fn783(m, x, y, b, w+521756)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	A = m.G1
	B = Fn838(m, b, A+75099, 2)
	a = m.M
	if B != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32, l19 int32, l20 int32, l21 int32, l22 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, s, e, f, g, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn302(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn302(m, o, l7, l8, l9, l10)
	a = m.M
	q = Fn302(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn302(m, q, l15, l16, l17, l18)
	a = m.M
	s = Fn302(m, r, l19, l20, l21, l22)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+64691, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 7
	h = m.G2
	s = Fn302(m, b+8, e+52481, g, l0, h+115)
	a = m.M
	t = Fn302(m, s, e+52488, g, b+f, h+116)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, v, d, Q, c, w, g, h, f, x, y, R, z, A, i int32
	var B, C, D, E, F, S, T, G, j, e, H, U, I, J, K, V int32
	var k, l, L, W, X, n, Y, Z, o, p, aa, ab, q, N, ac, ad int32
	var r, s, ae, af, t, O, ag, ah, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	w = d >> 31
	g = d ^ w - w
	if uint32(g) < 1000 {
		j = 10
		e = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	R = m.G1
	z = R + 489720
	A = 10000
	i = base.I32_div_u_s(f, A)
	B = f - i*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z+E<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z+(B-E*D)&C<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	G = h + y
	if 9999999 < uint32(f) {
		h = G
		f = i
		goto e
	}
	j = G
	e = i
d:
	if 9 < uint32(e) {
		goto f
	}
	k = j
	l = e
g:
	if d == 0 {
		goto h
	}
	if l == 0 {
		n = k
		goto i
	}
h:
	L = k + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+l<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(X)
	n = L
i:
	Y = Fn786(m, l1, int32(uint32(d^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	r = d
	s = 9
j:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(af)
	t = s + -1
	O = int32(uint32(r) >> 4)
	if O != 0 {
		r = O
		s = t
		goto j
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ah
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = Z
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ab)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ad
	goto a
f:
	H = j + -2
	U = m.G1
	I = 65535
	J = 100
	K = base.I32_div_u_s(e&I, J)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(e-K*J)&I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(V)
	k = H
	l = K
	goto g
}
func Fn943(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, e, p, q, r, s, h, i, t, u, j, k int32
	var l, c, v, w, x, y, z, A, B, C, D, E, F, d int32
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + g
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, e+64691, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = 7
	i = m.G2
	t = Fn302(m, b+8, e+52481, h, f, i+109)
	a = m.M
	u = Fn302(m, t, e+52488, h, b+g, i+110)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		d = l
	} else {
		if k&1 != 0 {
			d = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208578, 1)
				a = m.M
				d = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75274, 2)
				a = m.M
				d = A
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn953(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+65694, 9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = m.G2
	q = Fn302(m, b+8, e+56076, 6, l0+48, f+121)
	a = m.M
	r = Fn302(m, q, e+53573, 7, b+4, f+122)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208578, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75274, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+125 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 125
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+125 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var k, f, l, h, i, n, g, j, o, p, q, r, s, t, u, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, a, b, bl, bm, bn, bo, bp, bq, br, bs int32
	var c, d int32
	k = m.G0
	f = k - 16
	m.G0 = f
	l = m.G1
	if l1 < 0 {
		h = l1 ^ -2147483648
	} else {
		h = 87
	}
	switch h + -12 {
	case 0, 1, 2, 24, 25, 26, 27:
		c = l + 44412
		d = 25
	default:
		i = f + 8
		n = m.G1
		g = 37
		if l1 < 0 {
			j = l1 ^ -2147483648
		} else {
			j = 87
		}
		switch j {
		default:
			a = n + 44578
			b = g
		case 1:
			o = m.G1
			a = o + 44615
			b = 21
		case 2:
			p = m.G1
			a = p + 44636
			b = 47
		case 3:
			q = m.G1
			a = q + 44683
			b = 92
		case 4:
			r = m.G1
			a = r + 44775
			b = 43
		case 5:
			s = m.G1
			a = s + 44818
			b = 51
		case 6:
			t = m.G1
			a = t + 44869
			b = 14
		case 7:
			u = m.G1
			a = u + 44883
			b = 15
		case 8:
			v = m.G1
			a = v + 44898
			b = 18
		case 9:
			w = m.G1
			a = w + 44916
			b = 30
		case 10:
			x = m.G1
			a = x + 44946
			b = 22
		case 11:
			y = m.G1
			a = y + 44968
			b = 35
		case 12:
			z = m.G1
			a = z + 45003
			b = 62
		case 13:
			A = m.G1
			a = A + 45065
			b = 67
		case 14:
			B = m.G1
			a = B + 45132
			b = 59
		case 15:
			C = m.G1
			a = C + 45191
			b = 43
		case 16:
			D = m.G1
			a = D + 45234
			b = 72
		case 17:
			E = m.G1
			a = E + 45306
			b = 83
		case 18:
			F = m.G1
			a = F + 45389
			b = 20
		case 19:
			G = m.G1
			a = G + 45409
			b = 33
		case 20:
			H = m.G1
			a = H + 45442
			b = 45
		case 21:
			I = m.G1
			a = I + 45487
			b = 30
		case 22:
			J = m.G1
			a = J + 45517
			b = 42
		case 23:
			K = m.G1
			a = K + 45559
			b = 43
		case 24:
			L = m.G1
			a = L + 45602
			b = 31
		case 25:
			N = m.G1
			a = N + 45633
			b = 106
		case 26:
			O = m.G1
			a = O + 45739
			b = 105
		case 27:
			P = m.G1
			a = P + 45844
			b = 24
		case 28:
			Q = m.G1
			a = Q + 45868
			b = 43
		case 29:
			R = m.G1
			a = R + 45911
			b = 30
		case 30:
			S = m.G1
			a = S + 45941
			b = 76
		case 31:
			T = m.G1
			a = T + 46017
			b = 67
		case 32:
			U = m.G1
			a = U + 46084
			b = 66
		case 33:
			V = m.G1
			a = V + 46150
			b = 39
		case 34:
			W = m.G1
			a = W + 46189
			b = 43
		case 35, 61:
			X = m.G1
			a = X + 46232
			b = 26
		case 36:
			Y = m.G1
			a = Y + 46258
			b = 34
		case 37:
			Z = m.G1
			a = Z + 46292
			b = 34
		case 38:
			aa = m.G1
			a = aa + 46326
			b = 35
		case 39:
			ab = m.G1
			a = ab + 46361
			b = 31
		case 40:
			ac = m.G1
			a = ac + 46392
			b = 47
		case 41:
			ad = m.G1
			a = ad + 46439
			b = 28
		case 42:
			ae = m.G1
			a = ae + 46467
			b = 29
		case 43:
			af = m.G1
			a = af + 46496
			b = 29
		case 44:
			ag = m.G1
			a = ag + 46525
			b = 27
		case 45:
			ah = m.G1
			a = ah + 46552
			b = 28
		case 46:
			ai = m.G1
			a = ai + 46580
			b = 31
		case 47:
			aj = m.G1
			a = aj + 46611
			b = 58
		case 48:
			ak = m.G1
			a = ak + 46669
			b = 31
		case 49:
			al = m.G1
			a = al + 46700
			b = 69
		case 50:
			am = m.G1
			a = am + 46769
			b = 65
		case 51:
			an = m.G1
			a = an + 46834
			b = 68
		case 52:
			ao = m.G1
			a = ao + 46902
			b = 30
		case 53:
			ap = m.G1
			a = ap + 46932
			b = 66
		case 54:
			aq = m.G1
			a = aq + 46998
			b = 29
		case 55:
			ar = m.G1
			a = ar + 47027
			b = 60
		case 56:
			as = m.G1
			a = as + 47087
			b = 59
		case 57:
			at = m.G1
			a = at + 47146
			b = 49
		case 58:
			au = m.G1
			a = au + 47195
			b = 20
		case 59:
			av = m.G1
			a = av + 47215
			b = 25
		case 60:
			a = 1
			b = 0
		case 62:
			aw = m.G1
			a = aw + 47240
			b = 38
		case 63:
			ax = m.G1
			a = ax + 47278
			b = 38
		case 64:
			ay = m.G1
			a = ay + 47316
			b = 28
		case 65:
			az = m.G1
			a = az + 47344
			b = 62
		case 66:
			aA = m.G1
			a = aA + 47406
			b = 49
		case 67:
			aB = m.G1
			a = aB + 47455
			b = 71
		case 68:
			aC = m.G1
			a = aC + 47526
			b = 26
		case 69:
			aD = m.G1
			a = aD + 47552
			b = 28
		case 70:
			aE = m.G1
			a = aE + 47580
			b = 28
		case 71:
			aF = m.G1
			a = aF + 47608
			b = 47
		case 72:
			aG = m.G1
			a = aG + 47655
			b = 32
		case 73:
			aH = m.G1
			a = aH + 47687
			b = 41
		case 74:
			aI = m.G1
			a = aI + 47728
			b = 36
		case 75:
			aJ = m.G1
			a = aJ + 47764
			b = 49
		case 76:
			aK = m.G1
			a = aK + 47813
			b = 27
		case 77:
			aL = m.G1
			a = aL + 47840
			b = 29
		case 78:
			aM = m.G1
			a = aM + 47869
			b = 35
		case 79:
			aN = m.G1
			a = aN + 47904
			b = 31
		case 80:
			aO = m.G1
			a = aO + 47935
			b = 58
		case 81:
			aP = m.G1
			a = aP + 47993
			b = 33
		case 82:
			aQ = m.G1
			a = aQ + 48026
			b = 42
		case 83:
			aR = m.G1
			a = aR + 48068
			b = 33
		case 84:
			aS = m.G1
			a = aS + 48101
			b = 38
		case 85:
			aT = m.G1
			a = aT + 48139
			b = g
		case 86:
			aU = m.G1
			a = aU + 48176
			b = 24
		case 87:
			aV = m.G1
			a = aV + 48200
			b = 102
		case 88:
			aW = m.G1
			a = aW + 48302
			b = 57
		case 89:
			aX = m.G1
			a = aX + 48359
			b = 47
		case 90:
			aY = m.G1
			a = aY + 48406
			b = 25
		case 91:
			aZ = m.G1
			a = aZ + 48431
			b = 27
		case 92:
			a0 = m.G1
			a = a0 + 48458
			b = 38
		case 93:
			a1 = m.G1
			a = a1 + 48496
			b = 30
		case 94:
			a2 = m.G1
			a = a2 + 48526
			b = 41
		case 95:
			a3 = m.G1
			a = a3 + 48567
			b = 32
		case 96:
			a4 = m.G1
			a = a4 + 48599
			b = 35
		case 97:
			a5 = m.G1
			a = a5 + 48634
			b = 36
		case 98:
			a6 = m.G1
			a = a6 + 48670
			b = 47
		case 99:
			a7 = m.G1
			a = a7 + 48717
			b = 63
		case 100:
			a8 = m.G1
			a = a8 + 48780
			b = 39
		case 101:
			a9 = m.G1
			a = a9 + 48819
			b = 51
		case 102:
			ba = m.G1
			a = ba + 48870
			b = g
		case 103:
			bb = m.G1
			a = bb + 48907
			b = 40
		case 104:
			bc = m.G1
			a = bc + 48947
			b = 67
		case 105:
			bd = m.G1
			a = bd + 49014
			b = 31
		case 106:
			be = m.G1
			a = be + 49045
			b = 83
		case 107:
			bf = m.G1
			a = bf + 49128
			b = 86
		case 108:
			bg = m.G1
			a = bg + 49214
			b = 101
		case 109:
			bh = m.G1
			a = bh + 49315
			b = 69
		case 110:
			bi = m.G1
			a = bi + 49384
			b = 29
		case 111:
			bj = m.G1
			a = bj + 49413
			b = 162
		case 112:
			bk = m.G1
			a = bk + 49575
			b = 118
		}
		*(*int32)(unsafe.Add(e, uint32(i)+4)) = b
		*(*int32)(unsafe.Add(e, uint32(i))) = a
		bl = *(*int32)(unsafe.Add(e, uint32(f)+12))
		bm = *(*int32)(unsafe.Add(e, uint32(f)+8))
		c = bm
		d = bl
	case 4:
		bn = m.G1
		c = bn + 44355
		d = 37
	case 6:
		bo = m.G1
		c = bo + 44392
		d = 20
	case 15, 29, 30, 31, 32, 71:
		bp = m.G1
		c = bp + 44510
		d = 29
	case 69:
		bq = m.G1
		c = bq + 44437
		d = 32
	case 70:
		br = m.G1
		c = br + 44469
		d = 41
	case 77:
		bs = m.G1
		c = bs + 44539
		d = 39
	}
	*(*int32)(unsafe.Add(e, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(e, uint32(l0))) = c
	m.G0 = f + 16
	return
}
func Fn1174(m *base.Module, l0 int32) {
	a := m.M
	var l, b, d, f, n, o, p, g, h, q, c, e, i, r, s, t int32
	var j, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f == 0 {
		goto d
	}
	m.T0[f].(func(*base.Module, int32))(m, d)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if q == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto f
	}
	m.T0[i].(func(*base.Module, int32))(m, e)
	a = m.M
f:
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if r == 0 {
		goto b
	}
	m.Env.Free(m, e)
	a = m.M
	return
c:
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if !(0 < p) {
		Fn224(m, b)
		a = m.M
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	return
e:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if !(0 < t) {
		Fn224(m, c)
		a = m.M
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn1190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, c, d, p, q, h, r, e, s, t, u, v, w, f, i, x int32
	var j, b, y, g, k, l, z int32
	var A, B, C, D, E, F, G, H, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto b
	}
	p = m.G31
	q = m.G19
	if l4 != 0 {
		goto c
	}
	h = p
d:
	r = m.Env.PyDict_SetItem(m, l1, d, h)
	a = m.M
	if -1 < r {
		n = 0
		goto e
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if t == w {
		goto h
	}
	f = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	m.G0 = b + j
i:
	g = c + 8
	E = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	n = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = c + 48
	return
h:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G1
	Fn167(m, z+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = q
	goto d
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+143 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 143
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+143 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, d, h, t, u, v, w, x, i, y, e, z, j, f int32
	var k, g, l, A, n, B, c, C, o, D, E, F, p, q, G int32
	var H int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if d <= -1 {
		goto b
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = d + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	if t == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	u = m.G1
	Fn232(m, b, u+496552, l1, l2, b+44, 0)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	if H == 1 {
		goto a
	}
	v = m.G36
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn222(m, b, w, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	p = i
d:
	q = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = G + -1
	m.G0 = b + 48
	return p
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 1 {
		goto e
	}
	if l != 0 {
		goto f
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
g:
	p = 0
	goto d
b:
	y = m.G0
	e = y - 16
	m.G0 = e
	if d != -1 {
		goto h
	}
	z = m.G2
	j = 8
	f = m.G1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(z+j)<<32 | base.I64_extend_i32_u(f+525684)
	Fn217(m, f+3861, e+j, f+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = m.G1
	Fn217(m, k+205296, 125, k+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, l, E, F)
	a = m.M
	goto g
e:
	n = m.G1
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 205095
	C = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(C+o)<<32 | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3861, c+o, n+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+154 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 154
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+154 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn1297(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, d, h, i, j, e, k, l, n, f, o, p, q, c, r int32
	var s, t, u int64
	g = m.G0
	b = g - 16
	m.G0 = b
	switch l0 & 255 {
	default:
		d = m.G1
		s = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if h != 2 {
			i = m.G1
			j = Fn272(m, i+506792, b)
			a = m.M
			c = j
		} else {
			c = d + 506796
		}
	case 1:
		e = m.G1
		t = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = t
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if k != 2 {
			l = m.G1
			n = Fn272(m, l+506760, b)
			a = m.M
			c = n
		} else {
			c = e + 506764
		}
	case 2:
		f = m.G1
		u = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
		*(*int64)(unsafe.Add(a, uint32(b)+4)) = u
		o = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
		*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
		if o != 2 {
			p = m.G1
			q = Fn272(m, p+506776, b)
			a = m.M
			c = q
		} else {
			c = f + 506780
		}
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	m.G0 = b + 16
	return r
}
func Fn1310(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, c, p, q, e, f, d, r int32
	var s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = m.G9
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn222(m, b+8, i, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		*(*int32)(unsafe.Add(a, uint32(d)+60)) = r
		w = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(d)+52)) = w
		x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+44)) = x
		y = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(d)+36)) = y
	} else {
		s = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
		u = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		if k == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			m.Env.Free(m, l)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		if n == 0 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
			m.Env.Free(m, o)
			a = m.M
		}
		c = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		if c == 0 {
		} else {
			p = m.G1
			q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
			if 0 < q {
				e = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < e {
				} else {
					f = e + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = f
					if f != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 48
	return
}
func Fn1344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, h, o, i, p, q, j, d, r, s, t, u, v, e, k int32
	var w, l, b, x, f, g int32
	var y, z, A, B, C, D, E, F, G, H, I, J int64
	n = m.G0
	c = n - 96
	m.G0 = c
	Fn447(m, c+8)
	a = m.M
	h = 1
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if o != h {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 96
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	p = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)+36))
	j = m.T0[q].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, l2, l3, 1, p)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		g = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[1])))
	if t == 2 {
		goto e
	}
	Fn187(m, c+95)
	a = m.M
e:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	if s == v {
		goto c
	}
	e = c + 56
	k = 0
	w = m.G0
	l = 48
	b = w - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = F
	m.G0 = b + l
f:
	f = c + 56
	G = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	g = 1
	goto a
d:
	Fn189(m, c+56)
	a = m.M
	goto f
}
func Fn1353(m *base.Module, l0 int32) {
	a := m.M
	var e, f, o, c, p, g, h, b, q, r, i, s, j, t, k, u int32
	var d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = f + -1
	if f != 1 {
		goto e
	}
	Fn1372(m, l0+52)
	a = m.M
e:
	o = m.G1
	Fn1373(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if 0 < p {
		goto f
	}
	Fn224(m, c)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	if 0 < r {
		goto g
	}
	Fn224(m, b)
	a = m.M
b:
	t = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		d = k
		goto c
	}
	Fn224(m, k)
	a = m.M
d:
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return
g:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(i < 1073741824) {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
		d = s
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn1393(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, e, o, f, p, g, q, d, h, i, r, s, b, t int32
	var u, j, k int32
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if 0 < n {
		goto e
	}
	Fn224(m, c)
	a = m.M
c:
	p = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	if 0 < q {
		d = g
		goto d
	}
	Fn224(m, g)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r == 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, s)
	a = m.M
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	Fn224(m, b)
	a = m.M
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(e < 1073741824) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = o
		goto d
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
a:
	return
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1435(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, c, d, e, g, h, j int32
	i = m.G0
	f = 96
	a = i - f
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = c + 493248
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = c + 515140
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 20
	e = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = d + 34
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 33
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 516228
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 516212
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515172
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515212
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 516196
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 35
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	h = 10
	j = Fn945(m, l1, c+64505, 14, c+516244, h, a+g, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn1437(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 96
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = c + 516076
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = c + 515716
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 54
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = d + 52
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515228
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 48
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515700
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 53
	f = c + 515156
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 20
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515276
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 516468
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 44
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 516452
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = d + 55
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	g = 10
	i = Fn945(m, l1, c+64635, 22, c+516484, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 96
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = c + 515244
	f = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 41
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515156
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 516196
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 43
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 516228
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515956
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 516212
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515172
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515212
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 40
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = d + 42
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	h = 10
	j = Fn945(m, l1, c+65343, 18, c+517540, h, a+g, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, r, f, g, h, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+63801, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, e+53549, 6, b+4, q+89)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208578, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75274, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, r, f, g, h, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+62325, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, e+53549, 6, b+4, q+89)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208578, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75274, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1447(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, g, a, d, c, e, f, h, i, k int32
	j = m.G0
	g = 96
	a = j - g
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d + 515388
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = d + 515372
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	e = d + 515356
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 40
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	f = d + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 54
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 53
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 52
	h = 16
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + h
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + 92
	i = 10
	k = Fn945(m, l1, d+62555, h, d+515404, i, a+12, i)
	b = m.M
	m.G0 = a + g
	return k
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 80
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 516076
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515716
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 27
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515700
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 26
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 25
	f = c + 515228
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 20
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 516844
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 516468
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 516828
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 9
	i = Fn945(m, l1, c+65030, 18, c+516860, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, j, d, f, g, h, k int32
	i = m.G0
	e = 80
	a = i - e
	m.G0 = a
	c = m.G1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515244
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515156
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 72
	f = c + 517780
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 96
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 517796
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 108
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 84
	g = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 113
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517764
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515276
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 112
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 114
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 9
	k = Fn945(m, l1, c+65546, 12, c+517812, h, a+4, h)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, j, d, f, g, h, k int32
	i = m.G0
	e = 80
	a = i - e
	m.G0 = a
	c = m.G1
	j = *(*int32)(unsafe.Add(b, uint32(l0)))
	d = *(*int32)(unsafe.Add(b, uint32(j)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 515244
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 515156
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 72
	f = c + 517780
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 96
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 517796
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 108
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 84
	g = c + 515124
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 113
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 517764
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515276
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 112
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 114
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 9
	k = Fn945(m, l1, c+67346, 21, c+517812, h, a+4, h)
	b = m.M
	m.G0 = a + e
	return k
}
func Fn1492(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, r, f, g, h, c, s int32
	var t, u, v, w, x, y, z, A, B, C, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+64370, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = m.G2
	r = Fn302(m, b+8, e+64392, 10, b+4, q+252)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+208578, 1)
				a = m.M
				d = C
			} else {
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+75274, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, e, b, l, f, n, o, p, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f+62527, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = m.G2
	s = Fn302(m, b+8, f+53549, 6, b+4, r+89)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, e, b, l, f, n, o, p, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	f = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f+62639, 17)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = m.G2
	s = Fn302(m, b+8, f+62656, e, b+4, r+87)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != 1 {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, q, F, c, b, g, G, r, s, t, u, v, w, x, H int32
	var I, J, y, z, K, e, f, A, L, N, h, B, O, P, i, j int32
	var Q, R, k, C, S, T, U, l, n, V, W, o, D, X, Y, p int32
	E = m.G0
	d = E - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 != 0 {
		goto c
	}
	if q&67108864 != 0 {
		goto d
	}
	F = m.G0
	c = F - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto e
	}
	g = 1
	G = m.G1
	r = G + 489720
	s = 10000
	t = base.I32_div_u_s(b, s)
	u = b - t*s
	v = 65535
	w = 100
	x = base.I32_div_u_s(u&v, w)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r+x<<(uint(g)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(r+(u-x*w)&v<<(uint(g)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(I)
	e = g
	f = t
a:
	if b == 0 {
		goto f
	}
	if f == 0 {
		h = e
		goto g
	}
f:
	A = e + -1
	L = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+489720+f<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+A))) = uint8(N)
	h = A
g:
	B = 1
	O = Fn786(m, l1, B, B, 0, c+11+h, 5-h)
	a = m.M
	m.G0 = c + 16
	p = O
b:
	m.G0 = d + 16
	return p
d:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = 5
	n = U
h:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+85823+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+12+l+-2))) = uint8(W)
	o = l + -1
	D = int32(uint32(n)>>4) & 4095
	if D != 0 {
		l = o
		n = D
		goto h
	}
	X = m.G1
	Y = Fn786(m, l1, 1, X+476257, 2, d+12+o+-1, 5-o)
	a = m.M
	p = Y
	goto b
c:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = 5
	j = P
i:
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+477012+j&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+i+-2))) = uint8(R)
	k = i + -1
	C = int32(uint32(j)>>4) & 4095
	if C != 0 {
		i = k
		j = C
		goto i
	}
	S = m.G1
	T = Fn786(m, l1, 1, S+476257, 2, d+8+k+-1, 5-k)
	a = m.M
	p = T
	goto b
e:
	if uint32(b) < 10 {
		e = 5
		f = b
		goto a
	}
	J = m.G1
	y = 100
	z = base.I32_div_u_s(b, y)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+489720+(b-z*y)&65535<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(K)
	e = 3
	f = z
	goto a
}
func Fn1518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, v, Q, c, e, w, g, h, f, x, y, R, z, A, i int32
	var B, C, D, E, F, S, T, G, j, d, H, U, I, J, K, V int32
	var k, l, L, W, X, n, Y, Z, o, p, aa, ab, q, N, ac, ad int32
	var ae, r, s, af, ag, t, O, ah, ai, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	R = m.G1
	z = R + 489720
	A = 10000
	i = base.I32_div_u_s(f, A)
	B = f - i*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z+E<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z+(B-E*D)&C<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	G = h + y
	if 9999999 < uint32(f) {
		h = G
		f = i
		goto e
	}
	j = G
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	L = l + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+k<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(X)
	n = L
i:
	Y = Fn786(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9
	s = ae
j:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+s&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(ag)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ai
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = Z
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ab)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ad
	goto a
f:
	H = j + -2
	U = m.G1
	I = 65535
	J = 100
	K = base.I32_div_u_s(d&I, J)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(d-K*J)&I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(V)
	k = K
	l = H
	goto g
}
func Fn1519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, g, w, R, c, e, x, h, i, f, y, z, S, A, B int32
	var j, C, D, E, F, G, T, U, H, k, d, I, V, J, K, L int32
	var W, l, n, N, X, Y, o, Z, aa, p, q, ab, ac, r, O, ad int32
	var ae, af, s, t, ag, ah, u, P, ai, aj, v int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	if w&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	x = e >> 31
	h = e ^ x - x
	if uint32(h) < 1000 {
		k = 10
		d = h
		goto d
	}
	i = 10
	f = h
e:
	y = c + 6 + i
	z = -4
	S = m.G1
	A = S + 489720
	B = 10000
	j = base.I32_div_u_s(f, B)
	C = f - j*B
	D = 65535
	E = 100
	F = base.I32_div_u_s(C&D, E)
	G = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(A+F<<(uint(G)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+(C-F*E)&D<<(uint(G)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(y+-2))) = uint16(U)
	H = i + z
	if 9999999 < uint32(f) {
		i = H
		f = j
		goto e
	}
	k = H
	d = j
d:
	if 9 < uint32(d) {
		goto f
	}
	l = d
	n = k
g:
	if e == 0 {
		goto h
	}
	if l == 0 {
		o = n
		goto i
	}
h:
	N = n + -1
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+489720+l<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+N))) = uint8(Y)
	o = N
i:
	Z = Fn786(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+o, 10-o)
	a = m.M
	m.G0 = c + 16
	v = Z
a:
	m.G0 = b + 16
	return v
c:
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 9
	t = af
j:
	ag = m.G1
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+85823+t&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(ah)
	u = s + -1
	P = int32(uint32(t) >> 4)
	if P != 0 {
		s = u
		t = P
		goto j
	}
	ai = m.G1
	aj = Fn786(m, l1, 1, ai+476257, 2, b+8+u+-1, 9-u)
	a = m.M
	v = aj
	goto a
b:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 9
	q = aa
k:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+477012+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+p+-2))) = uint8(ac)
	r = p + -1
	O = int32(uint32(q) >> 4)
	if O != 0 {
		p = r
		q = O
		goto k
	}
	ad = m.G1
	ae = Fn786(m, l1, 1, ad+476257, 2, b+8+r+-1, 9-r)
	a = m.M
	v = ae
	goto a
f:
	I = k + -2
	V = m.G1
	J = 65535
	K = 100
	L = base.I32_div_u_s(d&J, K)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+489720+(d-L*K)&J<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+I))) = uint16(W)
	l = L
	n = I
	goto g
}
func Fn1520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, g, v, R, c, h, w, x, S, y, z, A, B, C, D int32
	var T, U, E, i, F, V, G, H, I, J, W, j, K, X, Y, k int32
	var L, Z, l, aa, ab, n, ac, ad, o, ae, af, p, ag, ah, q int32
	var d, e, N, r, f, s, ai, t, O, aj, u, P int64
	Q = m.G0
	b = Q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	S = m.G1
	y = S + 489720
	N = 10000
	r = base.I64_div_u_s(e, N)
	z = base.I32_wrap_i64(e - r*N)
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+C<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y+(z-C*B)&A<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	E = h + x
	if 9999999 < uint64(e) {
		h = E
		e = r
		goto e
	}
	i = E
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	F = i + -2
	V = m.G1
	G = base.I32_wrap_i64(f)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+489720+(G-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+F))) = uint16(W)
	j = F
	s = base.I64_extend_i32_u(J)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	K = j + -1
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+489720+base.I32_wrap_i64(s)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+12+K))) = uint8(Y)
	k = K
h:
	L = 1
	Z = Fn786(m, l1, L, L, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = Z
a:
	m.G0 = b + 16
	return q
c:
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 17
	u = aj
i:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+base.I32_wrap_i64(u)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+-2))) = uint8(af)
	p = o + -1
	P = int64(uint64(u) >> 4)
	if P != 0 {
		o = p
		u = P
		goto i
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+p+-1, 17-p)
	a = m.M
	q = ah
	goto a
b:
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 17
	t = ai
j:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+base.I32_wrap_i64(t)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+-2))) = uint8(ab)
	n = l + -1
	O = int64(uint64(t) >> 4)
	if O != 0 {
		l = n
		t = O
		goto j
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+n+-1, 17-n)
	a = m.M
	q = ad
	goto a
}
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, p, q, f, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+67826, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 8
	g = m.G2
	r = Fn302(m, b+f, e+53573, 7, l0+32, g+261)
	a = m.M
	s = Fn302(m, r, e+52495, f, b+4, g+262)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, o, f, p, q, r, g, s, h, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 10
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+67438, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	s = Fn302(m, b+8, e+67448, f, l0+12, g+113)
	a = m.M
	h = 4
	t = Fn302(m, s, e+67458, h, b+h, g+114)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, p, q, f, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+67826, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 8
	g = m.G2
	r = Fn302(m, b+f, e+53573, 7, l0+32, g+261)
	a = m.M
	s = Fn302(m, r, e+52495, f, b+4, g+262)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1547(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, b, e, p, h, q, r, s, f, i, t, u, j, k int32
	var l, c, v, w, x, y, z, A, B, C, D, E, F, d int32
	n = 0
	o = m.G0
	g = 16
	b = o - g
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 8
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, e+63754, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	i = m.G2
	t = Fn302(m, b+h, e+52679, f, l0+g, i+267)
	a = m.M
	u = Fn302(m, t, e+50978, f, b+f, i+268)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		d = l
	} else {
		if k&1 != 0 {
			d = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208578, 1)
				a = m.M
				d = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75274, 2)
				a = m.M
				d = A
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, q, F, c, b, g, G, r, s, t, u, v, w, x, H int32
	var I, J, y, z, K, e, f, A, L, N, h, B, O, P, i, j int32
	var Q, R, k, C, S, T, U, l, n, V, W, o, D, X, Y, p int32
	E = m.G0
	d = E - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 != 0 {
		goto c
	}
	if q&67108864 != 0 {
		goto d
	}
	F = m.G0
	c = F - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto e
	}
	g = 1
	G = m.G1
	r = G + 489720
	s = 10000
	t = base.I32_div_u_s(b, s)
	u = b - t*s
	v = 65535
	w = 100
	x = base.I32_div_u_s(u&v, w)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r+x<<(uint(g)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(H)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(r+(u-x*w)&v<<(uint(g)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(I)
	e = g
	f = t
a:
	if b == 0 {
		goto f
	}
	if f == 0 {
		h = e
		goto g
	}
f:
	A = e + -1
	L = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+489720+f<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+A))) = uint8(N)
	h = A
g:
	B = 1
	O = Fn786(m, l1, B, B, 0, c+11+h, 5-h)
	a = m.M
	m.G0 = c + 16
	p = O
b:
	m.G0 = d + 16
	return p
d:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = 5
	n = U
h:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+85823+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+12+l+-2))) = uint8(W)
	o = l + -1
	D = int32(uint32(n)>>4) & 4095
	if D != 0 {
		l = o
		n = D
		goto h
	}
	X = m.G1
	Y = Fn786(m, l1, 1, X+476257, 2, d+12+o+-1, 5-o)
	a = m.M
	p = Y
	goto b
c:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = 5
	j = P
i:
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+477012+j&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+i+-2))) = uint8(R)
	k = i + -1
	C = int32(uint32(j)>>4) & 4095
	if C != 0 {
		i = k
		j = C
		goto i
	}
	S = m.G1
	T = Fn786(m, l1, 1, S+476257, 2, d+8+k+-1, 5-k)
	a = m.M
	p = T
	goto b
e:
	if uint32(b) < 10 {
		e = 5
		f = b
		goto a
	}
	J = m.G1
	y = 100
	z = base.I32_div_u_s(b, y)
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J+489720+(b-z*y)&65535<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(K)
	e = 3
	f = z
	goto a
}
func Fn1573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	f = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f+63868, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+e, f+63879, 7, l0, g+108)
	a = m.M
	s = Fn302(m, r, f+63886, e, b+4, g+243)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1592(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, i, o, j, d, f, e, p, k, q, g, r, s, t int32
	var u, v, h, w, x, y, z, A, B, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = m.G1
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+209447, 5)
	a = m.M
	if p != 0 {
		c = j
		goto a
	}
	k = n + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	g = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75101, g)
	a = m.M
	if s != 0 {
		c = g
		goto a
	}
	t = Fn783(m, k, i, d, f)
	a = m.M
	if t == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	A = m.G1
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+209096, 1)
	a = m.M
	c = B
	goto a
c:
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75102, 2)
	a = m.M
	if v != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	x = Fn783(m, k, i, b, w+521756)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	y = m.G1
	z = Fn838(m, b, y+75099, 2)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn1602(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, g, p, q, r, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 15
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+67517, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = m.G2
	s = Fn302(m, b+8, e+67532, 11, l0, h+39)
	a = m.M
	t = Fn302(m, s, e+67543, g, b+f, h+284)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, d, l, n, o, e, p, f, q, g, r, s, t, c, h int32
	var i, j int32
	var u, v, w, x, y, z, A, B, C int64
	k = m.G0
	b = k - 96
	m.G0 = b
	d = m.G1
	u = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if l != 2 {
		goto b
	}
	e = d + 502348
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn971(m, b+48, p, f)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if q != 1 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
e:
	z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	j = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	m.G0 = b + 96
	return
b:
	n = m.G1
	o = Fn272(m, n+502344, b+48)
	a = m.M
	e = o
	goto c
d:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if g != 2 {
		c = g
		goto a
	}
	if l2 == 0 {
		c = 2
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn971(m, b+8, r, f)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if s != 0 {
		goto e
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = t
a:
	h = 0
	if c&255 == 2 {
		goto g
	}
	i = c
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	j = h
	goto f
g:
	i = h
	goto h
}
func Fn1715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, g, h, o, p, c, i, q, r, j, s, t, u, b, k, d int32
	var l, e, v, w, x, n int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	if f < 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h < 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	q = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if q != 1 {
		goto d
	}
	e = i + 20
a:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	x = Fn3226(m, w, c, v+533332)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
e:
	n = 4
	Fn2746(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2746(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[14])))
	if j != 0 {
		e = j
		goto a
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	u = m.T0[t].(func(*base.Module) int32)(m)
	a = m.M
	b = m.Env.Malloc(m, int32(4))
	a = m.M
	if b == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	k = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	if d != 0 {
		goto f
	}
	l = b
g:
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14]))) = l
	if d != 0 {
		goto h
	}
	e = b
	goto a
f:
	l = d
	goto g
h:
	m.Env.Free(m, b)
	a = m.M
	e = d
	goto a
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, h, g, i, d, q, r, s, t, u, e, j, v, k, b int32
	var w, f, l, n, o int32
	var x, y, z, A, B, C, D, E int64
	p = m.G0
	c = p - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	g = 0
	i = m.Env.PyObject_VectorcallMethod(m, l2, c+12, int32(-2147483647), g)
	a = m.M
	if i == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	l = g
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	m.G0 = c + 64
	return
c:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if s == 2 {
		goto f
	}
	Fn187(m, c+63)
	a = m.M
f:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if r == u {
		goto g
	}
	e = c + 24
	j = 0
	v = m.G0
	k = 48
	b = v - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	Fn3039(m, b+36, b+47)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	m.G0 = b + k
h:
	f = c + 24
	B = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	l = 1
	goto d
g:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+24)
	a = m.M
	goto h
}
func Fn1749(m *base.Module, l0 int32) {
	a := m.M
	var d, k, e, l, f, g, n, h, o, p, i, q, y, r, b, z int32
	var s, t, u, v, A int32
	var B, j, C, w, x, c int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)))
			B = *(*int64)(unsafe.Add(a, uint32(e)))
			l = k
			f = e
			g = e + 8
			j = (B ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					i = f
					q = g
					c = j
				} else {
					n = f
					h = g
					for {
						o = h + 8
						p = n + -96
						C = *(*int64)(unsafe.Add(a, uint32(h)))
						w = -9187201950435737472
						x = C & w
						if x == w {
							n = p
							h = o
							continue
						}
						break
						break
					}
					i = p
					q = o
					c = x ^ -9187201950435737472
				}
				y = m.G1
				r = 0
				b = *(*int32)(unsafe.Add(a, uint32(i+(r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(c)))>>3))*12+-12)))
				z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
				if r < z {
					s = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = t
						if t != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, b)
							a = m.M
						}
					}
				} else {
					Fn224(m, b)
					a = m.M
				}
				u = l + -1
				if u != 0 {
					l = u
					f = i
					g = q
					j = (c + -1) & c
					continue
				}
				break
				break
			}
		}
		v = d * 12 & -8
		if v+d == -25 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, A-v+-16)
			a = m.M
		}
	}
	return
}
func Fn1755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, e, f, g, s, h, i, j, t, k, l, n, u int32
	var o, p, c int32
	q = m.G0
	b = q - 16
	m.G0 = b
	if l0 != 0 {
		if l1 != 0 {
			n = m.G1
			u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[16]))))
			if u == 3 {
				c = n + 499952
			} else {
				o = m.G1
				p = o + 499952
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
				Fn1056(m, o+499956, b+12)
				a = m.M
				c = p
			}
		} else {
			j = m.G1
			t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))))
			if t == 3 {
				c = j + 499904
			} else {
				k = m.G1
				l = k + 499904
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
				Fn1056(m, k+499908, b+12)
				a = m.M
				c = l
			}
		}
	} else {
		if l1 != 0 {
			g = m.G1
			s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))))
			if s == 3 {
				c = g + 499944
			} else {
				h = m.G1
				i = h + 499944
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
				Fn1056(m, h+499948, b+12)
				a = m.M
				c = i
			}
		} else {
			d = m.G1
			r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[19]))))
			if r == 3 {
				c = d + 499896
			} else {
				e = m.G1
				f = e + 499896
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				Fn1056(m, e+499900, b+12)
				a = m.M
				c = f
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, d, r, e, f, g, s, h, i, j, t, k, l, n, u int32
	var o, p, c int32
	q = m.G0
	b = q - 16
	m.G0 = b
	if l0 != 0 {
		if l1 != 0 {
			n = m.G1
			u = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))))
			if u == 3 {
				c = n + 499968
			} else {
				o = m.G1
				p = o + 499968
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
				Fn1056(m, o+499972, b+12)
				a = m.M
				c = p
			}
		} else {
			j = m.G1
			t = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))))
			if t == 3 {
				c = j + 499936
			} else {
				k = m.G1
				l = k + 499936
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
				Fn1056(m, k+499940, b+12)
				a = m.M
				c = l
			}
		}
	} else {
		if l1 != 0 {
			g = m.G1
			s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))))
			if s == 3 {
				c = g + 499960
			} else {
				h = m.G1
				i = h + 499960
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
				Fn1056(m, h+499964, b+12)
				a = m.M
				c = i
			}
		} else {
			d = m.G1
			r = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
			if r == 3 {
				c = d + 499928
			} else {
				e = m.G1
				f = e + 499928
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
				Fn1056(m, e+499932, b+12)
				a = m.M
				c = f
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, i, j, b, k, d, e, l, n, c, f, g, o int32
	var p, q int64
	h = l4
	i = l5
	j = m.G0
	b = j - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(i)
	Fn1782(m, b+12, l2, l3, b+32)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k != 2 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	e = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(e+597840+d<<2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d+(e+490204)))))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
c:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = b + 48
	return
b:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
}
func Fn1794(m *base.Module, l0 int32, l1 int64, l2 int32) {
	d := m.M
	var ad, f, s, t, u, ae, v, w, h, g, af, x, i, y, ag, ah int32
	var z, A, B, C, j, D, ai, aj, k, E, l, ak, al, am, an, F int32
	var G, a, H, I, J, K, L, N, O, P, Q, R, S, b, c, ao int32
	var T, ap, aq, ar, as, at, n int32
	var U, V, W, o, p, au, e, X, Y, av, Z, q, aw, ax, aa, ab int64
	var r, ac int64
	ad = m.G0
	f = ad - 16
	m.G0 = f
	s = l2 & 255
	switch s {
	default:
		e = l1
		h = s
	case 1:
		goto g
	case 2:
		goto h
	}
b:
	g = f + 4
	if e < -62167219200 {
		goto i
	}
	if 253402300799 < e {
		goto j
	}
	X = e + 62167219200
	Y = base.I64_div_u_s(X, int64(31536000))
	av = base.I64_div_u_s(X, int64(86400))
	if e < -62135683200 {
		aa = 0
		goto k
	}
	Z = -1
	q = Y + Z
	aw = base.I64_div_u_s(q, int64(100))
	ax = base.I64_div_u_s(q, int64(400))
	aa = int64(uint64(q)>>2) - aw + ax ^ Z
k:
	af = base.I32_rem_u_s(base.I32_wrap_i64(av), int32(365))
	x = base.I32_wrap_i64(aa + base.I64_extend_i32_u(af))
	i = base.I32_wrap_i64(Y)
	y = i & 65535
	ag = base.I32_rem_u_s(y, int32(100))
	if ag == 0 {
		goto l
	}
	z = i & 3
m:
	A = x + 1
	if 32767 <= uint32(x&65535) {
		goto n
	}
	F = base.B2i32(z == 0)
	G = i
	a = A
o:
	if F != 0 {
		goto p
	}
	H = a & 65535
	if uint32(H) < 32 {
		goto q
	}
	if uint32(H) < 60 {
		goto r
	}
	I = a & 65535
	if uint32(I) < 91 {
		goto s
	}
	if uint32(I) < 121 {
		goto t
	}
	J = a & 65535
	if uint32(J) < 152 {
		goto u
	}
	if uint32(J) < 182 {
		goto v
	}
	K = a & 65535
	if uint32(K) < 213 {
		goto w
	}
	if uint32(K) < 244 {
		goto x
	}
	L = a & 65535
	if uint32(L) < 274 {
		goto y
	}
	if uint32(L) < 305 {
		goto z
	}
	if uint32(a&65535) < 335 {
		goto A
	}
	b = 786432
	c = a + -78
a:
	ab = 86400
	r = base.I64_rem_s(e, ab)
	if r < 0 {
		goto B
	}
	ac = r
C:
	*(*uint32)(unsafe.Add(d, uint32(g)+8)) = uint32(ac)
	*(*int32)(unsafe.Add(d, uint32(g)+4)) = c<<24 | b | G&65535
	ao = 0
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(ao)
c:
	T = 1
	ap = int32(*(*uint8)(unsafe.Add(d, uint32(f)+4)))
	if ap != T {
		goto D
	}
	aq = int32(*(*uint8)(unsafe.Add(d, uint32(f)+5)))
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(aq)
	n = T
d:
	*(*uint8)(unsafe.Add(d, uint32(l0))) = uint8(n)
	m.G0 = f + 16
	return
e:
	n = 1
	goto d
g:
	p = base.I64_rem_s(l1, int64(1000))
	v = base.I32_wrap_i64(p) * 1000
	if p < 0 {
		goto E
	}
	w = v
F:
	au = base.I64_div_s(l1, int64(1000))
	e = p>>63 + au
	h = w
	goto b
h:
	if -1 < l1 {
		U = l1
		goto G
	}
	if l1 == int64(-9223372036854775807-1) {
		goto H
	}
	U = 0 - l1
G:
	if uint64(U) < 20000000001 {
		e = l1
		h = 0
		goto b
	}
	V = 1000
	W = base.I64_div_s(l1, V)
	o = l1 - W*V
	t = base.I32_wrap_i64(o) * 1000
	if o < 0 {
		goto I
	}
	u = t
J:
	e = o>>63 + W
	h = u
	goto b
H:
	ae = 37
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(ae)
	goto e
I:
	u = t + 1000000
	goto J
E:
	w = v + 1000000
	goto F
j:
	am = 38
	*(*uint8)(unsafe.Add(d, uint32(g)+1)) = uint8(am)
	an = 1
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(an)
	goto c
i:
	ak = 37
	*(*uint8)(unsafe.Add(d, uint32(g)+1)) = uint8(ak)
	al = 1
	*(*uint8)(unsafe.Add(d, uint32(g))) = uint8(al)
	goto c
l:
	ah = base.I32_rem_u_s(y, int32(400))
	z = ah
	goto m
n:
	B = i
	C = A
K:
	j = B + -1
	D = j & 65535
	ai = base.I32_rem_u_s(D, int32(100))
	if ai == 0 {
		goto L
	}
	k = j & 3
M:
	if k != 0 {
		goto N
	}
	E = 366
O:
	l = base.I32_extend16_s(E + C)
	if l < 1 {
		B = j
		C = l
		goto K
	}
	F = base.B2i32(k == 0)
	G = j
	a = l
	goto o
L:
	aj = base.I32_rem_u_s(D, int32(400))
	k = aj
	goto M
N:
	E = 365
	goto O
P:
	b = 655360
	c = a + -18
	goto a
Q:
	b = 589824
	c = a + 12
	goto a
R:
	b = 524288
	c = a + 43
	goto a
S:
	b = 458752
	c = a + 74
	goto a
T:
	b = 393216
	c = a + 104
	goto a
U:
	b = 327680
	c = a + -121
	goto a
V:
	b = 262144
	c = a + -91
	goto a
W:
	b = 196608
	c = a + -60
	goto a
X:
	b = 131072
	c = a + -31
	goto a
Y:
	b = 65536
	c = a
	goto a
z:
	b = 655360
	c = a + -17
	goto a
y:
	b = 589824
	c = a + 13
	goto a
x:
	b = 524288
	c = a + 44
	goto a
w:
	b = 458752
	c = a + 75
	goto a
v:
	b = 393216
	c = a + 105
	goto a
u:
	b = 327680
	c = a + -120
	goto a
t:
	b = 262144
	c = a + -90
	goto a
s:
	b = 196608
	c = a + -59
	goto a
r:
	b = 131072
	c = a + -31
	goto a
q:
	b = 65536
	c = a
	goto a
f:
	b = 720896
	c = S
	goto a
p:
	N = a & 65535
	if uint32(N) < 32 {
		goto Y
	}
	if uint32(N) < 61 {
		goto X
	}
	O = a & 65535
	if uint32(O) < 92 {
		goto W
	}
	if uint32(O) < 122 {
		goto V
	}
	P = a & 65535
	if uint32(P) < 153 {
		goto U
	}
	if uint32(P) < 183 {
		goto T
	}
	Q = a & 65535
	if uint32(Q) < 214 {
		goto S
	}
	if uint32(Q) < 245 {
		goto R
	}
	R = a & 65535
	if uint32(R) < 275 {
		goto Q
	}
	if uint32(R) < 306 {
		goto P
	}
	if uint32(a&65535) < 336 {
		goto Z
	}
	b = 786432
	c = a + -79
	goto a
A:
	S = a + -48
	goto f
Z:
	S = a + -49
	goto f
B:
	ac = r + ab
	goto C
D:
	ar = *(*int32)(unsafe.Add(d, uint32(f)+12))
	if ar|h == 0 {
		as = *(*int32)(unsafe.Add(d, uint32(f)+8))
		*(*int32)(unsafe.Add(d, uint32(l0)+2)) = as
		n = 0
		goto d
	}
	at = 4
	*(*uint8)(unsafe.Add(d, uint32(l0)+1)) = uint8(at)
	goto e
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, b, p, q, r, s, d, t, c, e, u, f, g, h int32
	var i, j, v, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+28)))
	if p == 3 {
		goto e
	}
	q = Fn612(m, l1)
	a = m.M
	d = q
f:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
g:
	u = m.Env.PyErr_GivenExceptionMatches(m, c, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a:
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(u != h))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return
c:
	k = m.G1
	Fn217(m, k+211140, 81, k+525740)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G1
	Fn167(m, v+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if s != 0 {
		goto c
	}
	d = l1 + 24
	goto f
}
func Fn1831(m *base.Module) {
	d := m.M
	var ax, f, h, ay, az, q, j, r, g, aA int32
	var s, a, b, c, t, u, v, w, x, y, z, A, e, B, C, D int64
	var E, F, G, H, k, i, I, J, K, L, N, O, P, Q, l, R int64
	var S, T, U, V, W, X, Y, n, Z, aa, ab, ac, ad, ae, af, ag int64
	var o, ah, ai, aj, ak, al, am, an, ao, p, ap, aq, ar, as, at, au int64
	var av, aw, aB, aC, aD, aE, aF, aG int64
	ax = m.G0
	f = ax - 64
	m.G0 = f
	h = f + 8
	s = base.I64_extend_i32_u(f + 56)
	a = 3193202383
	b = 32
	c = 887688300
	t = base.I64_rotl(s*a, b) ^ s*c
	ay = m.G2
	u = base.I64_extend_i32_u(base.I32_wrap_i64(t) ^ (ay + 295))
	v = int64(uint64(t) >> (uint(b) % 64))
	w = u*c ^ v*a ^ base.I64_rotl(u*a^v*c, b)
	az = m.G1
	x = base.I64_extend_i32_u(base.I32_wrap_i64(w) ^ (az + 604560))
	y = int64(uint64(w) >> (uint(b) % 64))
	z = x*c ^ y*a ^ base.I64_rotl(x*a^y*c, b)
	A = int64(uint64(z) >> (uint(b) % 64))
	e = 4294967295
	B = z & e
	C = A*a ^ B*c ^ base.I64_rotl(A*c^B*a, b)
	D = int64(uint64(C) >> (uint(b) % 64))
	E = C & e
	F = D*a ^ E*c ^ base.I64_rotl(D*c^E*a, b)
	G = int64(uint64(F) >> (uint(b) % 64))
	H = F & e
	k = G*a ^ H*c ^ base.I64_rotl(G*c^H*a, b)
	i = -9223372034707292159
	*(*int64)(unsafe.Add(d, uint32(h))) = k | i
	I = int64(uint64(k) >> (uint(b) % 64))
	J = k & e
	K = I*a ^ J*c ^ base.I64_rotl(I*c^J*a, b)
	L = int64(uint64(K) >> (uint(b) % 64))
	N = K & e
	O = L*a ^ N*c ^ base.I64_rotl(L*c^N*a, b)
	P = int64(uint64(O) >> (uint(b) % 64))
	Q = O & e
	l = P*a ^ Q*c ^ base.I64_rotl(P*c^Q*a, b)
	*(*int64)(unsafe.Add(d, uint32(h)+8)) = l | i
	R = int64(uint64(l) >> (uint(b) % 64))
	S = l & e
	T = R*a ^ S*c ^ base.I64_rotl(R*c^S*a, b)
	U = int64(uint64(T) >> (uint(b) % 64))
	V = T & e
	W = U*a ^ V*c ^ base.I64_rotl(U*c^V*a, b)
	X = int64(uint64(W) >> (uint(b) % 64))
	Y = W & e
	n = X*a ^ Y*c ^ base.I64_rotl(X*c^Y*a, b)
	*(*int64)(unsafe.Add(d, uint32(h)+16)) = n | i
	Z = int64(uint64(n) >> (uint(b) % 64))
	aa = n & e
	ab = Z*a ^ aa*c ^ base.I64_rotl(Z*c^aa*a, b)
	ac = int64(uint64(ab) >> (uint(b) % 64))
	ad = ab & e
	ae = ac*a ^ ad*c ^ base.I64_rotl(ac*c^ad*a, b)
	af = int64(uint64(ae) >> (uint(b) % 64))
	ag = ae & e
	o = af*a ^ ag*c ^ base.I64_rotl(af*c^ag*a, b)
	*(*int64)(unsafe.Add(d, uint32(h)+24)) = o | i
	ah = int64(uint64(o) >> (uint(b) % 64))
	ai = o & e
	aj = ah*a ^ ai*c ^ base.I64_rotl(ah*c^ai*a, b)
	ak = int64(uint64(aj) >> (uint(b) % 64))
	al = aj & e
	am = ak*a ^ al*c ^ base.I64_rotl(ak*c^al*a, b)
	an = int64(uint64(am) >> (uint(b) % 64))
	ao = am & e
	p = an*a ^ ao*c ^ base.I64_rotl(an*c^ao*a, b)
	*(*int64)(unsafe.Add(d, uint32(h)+32)) = p | i
	ap = int64(uint64(p) >> (uint(b) % 64))
	aq = p & e
	ar = ap*a ^ aq*c ^ base.I64_rotl(ap*c^aq*a, b)
	as = int64(uint64(ar) >> (uint(b) % 64))
	at = ar & e
	au = as*a ^ at*c ^ base.I64_rotl(as*c^at*a, b)
	av = int64(uint64(au) >> (uint(b) % 64))
	aw = au & e
	*(*int64)(unsafe.Add(d, uint32(h)+40)) = av*a ^ aw*c ^ base.I64_rotl(av*c^aw*a, b) | i
a:
	q = m.G1
	j = int32(*(*uint8)(unsafe.Add(d, uint32(q)+uint32(_consts[24]))))
	if j != 0 {
		goto b
	}
	r = 1
c:
	*(*uint8)(unsafe.Add(d, uint32(q)+uint32(_consts[24]))) = uint8(r)
	if j == 0 {
		goto d
	}
	if j != 2 {
		goto a
	}
e:
	m.G0 = f + 64
	return
d:
	g = m.G1
	aB = *(*int64)(unsafe.Add(d, uint32(f)+48))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[25]))) = aB
	aC = *(*int64)(unsafe.Add(d, uint32(f)+40))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[26]))) = aC
	aD = *(*int64)(unsafe.Add(d, uint32(f)+32))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[27]))) = aD
	aE = *(*int64)(unsafe.Add(d, uint32(f)+24))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[28]))) = aE
	aF = *(*int64)(unsafe.Add(d, uint32(f)+16))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[29]))) = aF
	aG = *(*int64)(unsafe.Add(d, uint32(f)+8))
	*(*int64)(unsafe.Add(d, uint32(g)+uint32(_consts[30]))) = aG
	aA = 2
	*(*uint8)(unsafe.Add(d, uint32(g)+uint32(_consts[24]))) = uint8(aA)
	goto e
b:
	r = j
	goto c
}
func Fn1890(m *base.Module, l0 int32, l1 int32, l2 int64) {
	a := m.M
	var s, i, t, e, b, j, k, l, f, u, c, g, n, v, o, h int32
	var w, x, y, z, p, A, q, d, r int32
	var B, C, D, E, F int64
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto a
	}
	b = i + 56
	j = e * 72
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto f
	}
	l = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f != k {
		goto b
	}
	u = m.G0
	c = u - 16
	m.G0 = c
	g = 4
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	Fn259(m, c+g, n, v, h, 8, 16)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 1 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	r = j + -72
	if r != 0 {
		b = b + 72
		j = r
		goto e
	}
	goto a
f:
	d = m.Env.Malloc(m, int32(48))
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 1
	p = 4
	A = *(*int32)(unsafe.Add(a, uint32(b+p)))
	q = A + f<<(uint(p)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto c
g:
	h = o
	goto h
i:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.G0 = c + 16
	goto b
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, b, e, f, d, p, g, q, r int32
	var s, h, i, j, k, l int64
	n = m.G0
	c = n - 48
	m.G0 = c
	o = m.G15
	if l1 == o {
		goto a
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	s = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	d = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
d:
	m.G0 = c + 48
	return
b:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741824 <= g {
		goto e
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	r = m.G15
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	goto d
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, o, p, q, b, e, f, d, g int32
	var r, h, i, j, k, l int64
	n = m.G0
	c = n - 48
	m.G0 = c
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((o+-1)&255) {
		goto a
	}
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(p)
a:
	q = m.Env.PyCallable_Check(m, l1)
	a = m.M
	if q != 0 {
		goto b
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	f = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	d = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = c + 48
	return
c:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto e
}
func Fn1986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, k, g, s, t, u, v, w, h, l, x, n, b, y, i int32
	var z, e, j, o, A, f, B, C, p, q, d int32
	var D, E, F, G int64
	r = m.G0
	c = r - 48
	m.G0 = c
	k = m.Env.PyTuple_GetItem(m, l0, l1)
	a = m.M
	if k != 0 {
		d = k
		goto a
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if u == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if t == w {
		goto d
	}
	h = c + 8
	l = 0
	x = m.G0
	n = 48
	b = x - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = G
	m.G0 = b + n
e:
	i = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if z == i {
		d = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto g
	}
	m.T0[o].(func(*base.Module, int32))(m, j)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A == 0 {
		d = i
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	d = i
a:
	m.G0 = c + 48
	return d
d:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn189(m, c+8)
	a = m.M
	goto e
f:
	f = 0
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	if !(f < C) {
		Fn224(m, e)
		a = m.M
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		d = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = f
	goto a
}
func Fn1987(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, e, f, g, d, c, h, i int32
	var k, l, n, o, p, q, r int64
	j = m.G0
	b = j - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	}
	Fn1312(m, b, l2)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
	} else {
		g = f + -1
		*(*int32)(unsafe.Add(a, uint32(l2))) = g
		if g != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l2)
			a = m.M
		}
	}
	d = m.Env.Malloc(m, int32(48))
	a = m.M
	if d == 0 {
		Fn194(m, 8, 48)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(d))) = l
		c = m.G1
		n = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
		*(*int64)(unsafe.Add(a, uint32(l0)+48)) = n
		o = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
		*(*int64)(unsafe.Add(a, uint32(l0)+40)) = o
		p = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
		q = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		m.G0 = b + 16
		return
	}
}
func Fn2009(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, d, e, p, q, r, s, t, f, h, u, i, b, v, j int32
	var k, w, g, l, n int32
	var x, y, z, A, B, C, D, E int64
	o = m.G0
	c = o - 48
	m.G0 = c
	d = m.Env.PyObject_RichCompare(m, l1, l2, int32(2))
	a = m.M
	if d != 0 {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto d
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if r == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if q == t {
		goto f
	}
	f = c + 8
	h = 0
	u = m.G0
	i = 48
	b = u - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	m.G0 = b + i
b:
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if k != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
c:
	if d != 0 {
		goto g
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	g = c + 8
	B = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
a:
	m.G0 = c + 48
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto b
g:
	Fn602(m, l0, d)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2013(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, n, b, f, g, h, o, p, i, q, d, r, c, j, k, s int32
	var t int32
	var u, v, w, x, l, y int64
	e = 0
	n = m.G0
	b = n - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	f = Fn439(m)
	a = m.M
	g = m.Env.PyObject_Str(m, l1)
	a = m.M
	if g != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
		h = e
	} else {
		Fn239(m, b+72)
		a = m.M
		u = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
		h = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	o = m.G1
	p = Fn422(m, l1, b+24, b+12, o+517956)
	a = m.M
	if f == 2 {
	} else {
		m.Env.PyGILState_Release(m, f)
		a = m.M
	}
	i = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = q + -1
	if p == 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
		y = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0))) = y
		m.G0 = b + 112
		return
	}
	d = m.G1
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 111
	j = m.G2
	l = 32
	k = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
	s = m.G1
	Fn217(m, s+3518, c+16, d+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, b, e, d, f int32
	var n, g, h, i, j, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2746(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
		}
		d = m.Env.Malloc(m, int32(48))
		a = m.M
		if d == 0 {
			Fn194(m, 8, 48)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = 2
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
			*(*int32)(unsafe.Add(a, uint32(b))) = -1
			n = *(*int64)(unsafe.Add(a, uint32(c)))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l3)
			g = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
			h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
			i = *(*int64)(unsafe.Add(a, uint32(l1)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
			j = *(*int64)(unsafe.Add(a, uint32(l1)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
			k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = g
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = j
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
			f = 1
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
			*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			m.G0 = c + 48
			return
		}
	}
}
func Fn2030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var e, q, r, c, f, h, s, i, g, j, t, u, v, w, k, l int32
	var x, d, n, y, z, b, o, p int32
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e != q {
		goto a
	}
	r = m.G0
	c = r - 16
	m.G0 = c
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(l4)))
	s = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto b
	}
	g = f
c:
	j = 4
	Fn3040(m, c+f, h, s, g, j, j)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	k = 1
	l = e + k
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = l
	x = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(x+e<<2))) = l5
	if l1 != k {
		goto e
	}
	if uint32(l2) < uint32(l) {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
b:
	g = i
	goto c
d:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = w
	m.G0 = c + 16
	goto a
f:
	d = m.Env.Malloc(m, int32(5))
	a = m.M
	if d == 0 {
		goto g
	}
	n = m.G1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(y)
	z = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = o + 1
i:
	p = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l7
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
h:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, n, o, z, A, g, e, f, B, d, h, p, q, C int32
	var r, s, i, j, D, E, F, G, H, k, I, J, K, t, L, l int32
	var N, c, u, v, O, P int32
	var w, Q int64
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	y = m.G2
	n = 16
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(y+48)<<32 | base.I64_extend_i32_u(l1+n)
	o = m.G1
	z = Fn421(m, b+4, o+517956, o+3861, b+n)
	a = m.M
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A != g {
		k = g
		goto b
	}
	e = b + 4
	f = 1
	B = m.G0
	d = B - 16
	m.G0 = d
	h = f + g
	if uint32(f) <= uint32(h) {
		goto c
	}
	p = 0
	Fn257(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	m.G0 = b + 32
	return
a:
	l = m.G1
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 461777
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l + 495332
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	u = m.G2
	w = 32
	v = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(u+28)<<(uint(w)%64) | base.I64_extend_i32_u(c+v)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(u+v)<<(uint(w)%64) | base.I64_extend_i32_u(c)
	O = m.G1
	Fn217(m, O+3518, c+16, l+594476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	J = 84
	*(*uint8)(unsafe.Add(a, uint32(I+k))) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	K = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(K+49)<<32 | base.I64_extend_i32_u(l1)
	t = m.G1
	L = Fn421(m, b+4, t+517956, t+3861, b+16)
	a = m.M
	if L == 0 {
		goto d
	}
	goto a
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = H
	goto b
c:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = 8
	s = q << 1
	if uint32(h) < uint32(s) {
		goto f
	}
	i = h
g:
	if uint32(i) < uint32(r) {
		goto h
	}
	j = i
i:
	Fn259(m, d+4, q, C, j, f, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 1 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = s
	goto g
h:
	j = r
	goto i
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	m.G0 = d + 16
	goto e
}
func Fn2083(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, k, w, x, y, l, c, g, z, n, A, B, o, p, q int32
	var C, r, D, E, s, d, h, F, t, G, H, u, i, j, f, e int32
	var I, J int32
	v = m.G0
	b = v - 48
	m.G0 = b
	k = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[48]))))
	if x != 3 {
		goto b
	}
	o = k + 511584
c:
	p = *(*int32)(unsafe.Add(a, uint32(w)+4))
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == q {
		e = l0
		goto a
	}
	C = m.Env.PyType_IsSubtype(m, p, q)
	a = m.M
	if C != 0 {
		e = l0
		goto a
	}
	r = m.G1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[48]))))
	if D != 3 {
		goto d
	}
	u = r + 511584
e:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f + 1
	if f == 1073741823 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = i
a:
	m.G0 = b + 48
	return e
f:
	J = m.G1
	Fn225(m, b+16, J+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = m.G1
	Fn225(m, b+16, I+40646, 3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = m.G0
	l = 16
	c = y - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + 512436
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g + 67804
	z = m.G2
	n = 4
	Fn196(m, b+8, g+511544, z+n, g+40646, 3, c+n)
	a = m.M
	m.G0 = c + l
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	o = B
	goto c
d:
	E = m.G0
	s = 16
	d = E - s
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + 512436
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h + 67804
	F = m.G2
	t = 4
	Fn196(m, b+8, h+511544, F+t, h+40646, 3, d+t)
	a = m.M
	m.G0 = d + s
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if G != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = H
	goto e
}
func Fn2084(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, k, u, v, w, l, c, g, x, y, z, n, o, p, A int32
	var q, B, C, r, d, h, D, E, F, s, i, j, f, e, G, H int32
	t = m.G0
	b = t - 48
	m.G0 = b
	k = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))))
	if v != 3 {
		goto b
	}
	n = k + 513064
c:
	o = *(*int32)(unsafe.Add(a, uint32(u)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if o == p {
		e = l0
		goto a
	}
	A = m.Env.PyType_IsSubtype(m, o, p)
	a = m.M
	if A != 0 {
		e = l0
		goto a
	}
	q = m.G1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[49]))))
	if B != 3 {
		goto d
	}
	s = q + 513064
e:
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(s)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < f {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f + 1
	if f == 1073741823 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = i
a:
	m.G0 = b + 48
	return e
f:
	H = m.G1
	Fn225(m, b+16, H+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = m.G1
	Fn225(m, b+16, G+40634, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	w = m.G0
	l = 16
	c = w - l
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + 514036
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = g + 67804
	x = m.G2
	Fn196(m, b+8, g+513024, x+2, g+40634, 12, c+4)
	a = m.M
	m.G0 = c + l
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = z
	goto c
d:
	C = m.G0
	r = 16
	d = C - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + 514036
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h + 67804
	D = m.G2
	Fn196(m, b+8, h+513024, D+2, h+40634, 12, d+4)
	a = m.M
	m.G0 = d + r
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 0 {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = F
	goto e
}
func Fn2210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, c, e, d, f int32
	var g, h, i, j, k, l, n int64
	o = m.G0
	b = o - 80
	m.G0 = b
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		Fn2746(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = b + 8
		Fn2181(m, e, l2)
		a = m.M
		Fn2182(m, b+64, e)
		a = m.M
		d = m.Env.Malloc(m, int32(48))
		a = m.M
		if d == 0 {
			Fn194(m, 8, 48)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = 2
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l3)
			g = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
			h = *(*int64)(unsafe.Add(a, uint32(b)+72))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
			i = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
			j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
			k = *(*int64)(unsafe.Add(a, uint32(l1)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
			l = *(*int64)(unsafe.Add(a, uint32(l1)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+32))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
			*(*int64)(unsafe.Add(a, uint32(c)+48)) = n
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
			*(*int64)(unsafe.Add(a, uint32(c))) = g
			f = 1
			*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+60)) = d
			*(*int32)(unsafe.Add(a, uint32(c)+56)) = 3
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			m.G0 = b + 80
			return
		}
	}
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var r, b, e, s, t, c, f, i, u, j, g, k, v, w, x, y int32
	var l, n, z, d, o, A, B, h, p, q int32
	r = m.G0
	b = r - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l4)))
	if e != s {
		goto a
	}
	t = m.G0
	c = t - 16
	m.G0 = c
	f = 4
	i = *(*int32)(unsafe.Add(a, uint32(l4)))
	u = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	j = i << 1
	if uint32(f) < uint32(j) {
		goto b
	}
	g = f
c:
	k = 4
	Fn3040(m, c+f, i, u, g, k, k)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = 1
	n = e + l
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = n
	z = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(z+e<<2))) = l5
	if l1 != l {
		goto e
	}
	if uint32(l2) < uint32(n) {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
g:
	m.G0 = b + 96
	return
b:
	g = j
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = y
	m.G0 = c + 16
	goto a
h:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = m.Env.Malloc(m, int32(5))
	a = m.M
	if d == 0 {
		goto i
	}
	o = m.G1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[46]))))
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	h = m.Env.Malloc(m, int32(72))
	a = m.M
	if h == 0 {
		goto h
	}
	p = b + 80
	Fn2181(m, p, l3)
	a = m.M
	q = b + 8
	Fn2182(m, q, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 6442450970
	base.MemoryCopy(m, h, q, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, i, u, e, b, j, k, l, f, v, c, g, n, w, o, h int32
	var x, y, z, A, p, B, q, d, r int32
	var s, C, D, E, F, G int64
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e == 0 {
		goto a
	}
	s = base.I64_extend_i32_u(l2)
	b = i + 56
	j = e * 72
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == -1 {
		goto f
	}
	l = b + 8
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	if f != k {
		goto b
	}
	v = m.G0
	c = v - 16
	m.G0 = c
	g = 4
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	Fn259(m, c+g, n, w, h, 8, 16)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 1 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	r = j + -72
	if r != 0 {
		b = b + 72
		j = r
		goto e
	}
	goto a
f:
	d = m.Env.Malloc(m, int32(48))
	a = m.M
	if d == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = d
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = f + 1
	p = 4
	B = *(*int32)(unsafe.Add(a, uint32(b+p)))
	q = B + f<<(uint(p)%32)
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = 2
	goto c
g:
	h = o
	goto h
i:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	m.G0 = c + 16
	goto b
}
func Fn2253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, f, o, g, p, q, r, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 9
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, f+65524, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = m.G2
	s = Fn302(m, b+8, f+65533, e, l0, h+290)
	a = m.M
	t = Fn302(m, s, f+65537, g, b+e, h+305)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, b, s, d, h, t, u, v, w, x, i, y, e, z, j, f int32
	var k, g, l, A, n, B, c, C, o, D, E, F, p, q, G int32
	var H int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if d <= -1 {
		goto b
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = d + 1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	if t == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	u = m.G1
	Fn232(m, b, u+497312, l1, l2, b+44, 0)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	if H == 1 {
		goto a
	}
	v = m.G36
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Fn222(m, b, w, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = 0
	p = i
d:
	q = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = G + -1
	m.G0 = b + 48
	return p
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if A != 1 {
		goto e
	}
	if l != 0 {
		goto f
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
g:
	p = 0
	goto d
b:
	y = m.G0
	e = y - 16
	m.G0 = e
	if d != -1 {
		goto h
	}
	z = m.G2
	j = 8
	f = m.G1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(z+j)<<32 | base.I64_extend_i32_u(f+525684)
	Fn217(m, f+3861, e+j, f+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	k = m.G1
	Fn217(m, k+205296, 125, k+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	F = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, l, E, F)
	a = m.M
	goto g
e:
	n = m.G1
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 205095
	C = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(C+o)<<32 | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3861, c+o, n+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var o, c, p, f, q, a, r, g, d, h, s, i, j, t int32
	var e, k, l, n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l1
	p = m.G1
	f = p + 521628
	q = m.G0
	a = q - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	r = m.G1
	if l0&1 != 0 {
		g = 211880
	} else {
		g = 76198
	}
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = r + g
	if l3 == 0 {
		i = m.G2
		l = 32
		n = base.I64_extend_i32_u(i+28) << (uint(l) % 64)
		j = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = n | base.I64_extend_i32_u(a+j)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = n | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(i+j)<<(uint(l)%64) | base.I64_extend_i32_u(a+16)
		t = m.G1
		Fn217(m, t+2585, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l4
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l3
		d = m.G2
		e = 32
		k = base.I64_extend_i32_u(d+28) << (uint(e) % 64)
		h = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = k | base.I64_extend_i32_u(a+h)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(d+73)<<(uint(e)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(d+h)<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
		s = m.G1
		Fn217(m, s+2640, a+32, l5)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, p, d, q, r, s, t, u, e, g, v, h, b, w, f int32
	var i, j, k, l int32
	var x, y, z, A, B, C, D, E, n int64
	o = m.G0
	c = o - 48
	m.G0 = c
	p = m.Env.PyObject_GenericSetAttr(m, l1, l2, l3)
	a = m.M
	if p != -1 {
		n = 0
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[1])))
	if s == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if r == u {
		goto f
	}
	e = c + 8
	g = 0
	v = m.G0
	h = 48
	b = v - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(w)
	Fn3039(m, b+36, b+47)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	m.G0 = b + h
g:
	f = c + 8
	B = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	n = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 48
	return
f:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto g
}
func Fn2371(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, d, k, l, g, h, c, n, e, f, o, p, i, q, b int32
	var r, s int64
	j = m.G0
	d = j - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(g) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
d:
	m.G0 = d + 32
	return
e:
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto g
	}
	f = 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	Fn2181(m, i, q)
	a = m.M
	Fn2182(m, d, i)
	a = m.M
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483622
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto d
g:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto f
	}
	if c == 0 {
		f = e
		goto a
	}
	base.MemoryCopy(m, e, n, c)
	f = e
	goto a
}
func Fn2390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, g, h, c, n, d, e, o, f, i, p, q, b, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k != 1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = g
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(h) < uint32(g) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if c != 0 {
		goto d
	}
	e = 1
a:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < i {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i + 1
e:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b != 0 {
		j = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483622
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
	Fn2746(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto f
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, n, c)
	e = d
	goto a
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, g, o, d, p, q, r, s, t, e, h, u, i, b, v int32
	var f, j, k int32
	var w, x, y, z, A, B, C, D, l int64
	n = m.G0
	c = n - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
b:
	o = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if -1 < o {
		l = 0
		goto c
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	r = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[1])))
	if r == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if q == t {
		goto f
	}
	e = c + 8
	h = 0
	u = m.G0
	i = 48
	b = u - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	Fn3039(m, b+36, b+47)
	a = m.M
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = z
	m.G0 = b + i
g:
	f = c + 8
	A = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	l = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	m.G0 = c + 48
	return
f:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto g
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+315 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 315
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+224))
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+315 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn2560(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, f, E, l, s, F, b, n, o, G, t, H, I, g, p, c int32
	var J, K, u, j, k, e, d, L, N, v, w, O, P, Q, R, x int32
	var S, y, T, h, i, U, V, z, A, W, X, q, Y, B, r, C int32
	var Z int32
	_ = T
	D = m.G0
	f = D - 16
	m.G0 = f
	E = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if l <= -1 {
		goto e
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	F = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))))
	if F == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	b = l0 + 8
	n = 24
	o = 20
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if G != 1 {
		h = n
		i = o
		goto a
	}
	t = f + 8
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != 1 {
		goto g
	}
	u = l0 + 12
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto b
	}
	if uint32(j) < uint32(e) {
		goto b
	}
	if d == j {
		goto d
	}
	if d == 0 {
		goto i
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(k+d))))
	if L <= -65 {
		goto b
	}
i:
	if e == j {
		goto d
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(k+e))))
	if N <= -65 {
		goto b
	}
d:
	v = e - d
	w = k + d
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 1 {
		h = n
		i = o
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if R != 47 {
		h = n
		i = o
		goto a
	}
	x = 76
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if S == 3 {
		h = 80
		i = x
		goto a
	}
	y = 80
	T = Fn567(m, l0+y, l0+8)
	a = m.M
	h = y
	i = x
a:
	U = *(*int32)(unsafe.Add(a, uint32(b+i)))
	V = *(*int32)(unsafe.Add(a, uint32(b+h)))
	z = m.Env.PyUnicode_FromStringAndSize(m, U, V)
	a = m.M
	if z != 0 {
		A = m.G1
		W = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0]))) = W + -1
		m.G0 = f + 16
		return z
	}
	Z = m.G1
	Fn167(m, Z+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	X = m.G0
	q = X - 16
	m.G0 = q
	if l != -1 {
		goto k
	}
	Y = m.G2
	B = 8
	r = m.G1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(Y+B)<<32 | base.I64_extend_i32_u(r+525684)
	Fn217(m, r+3861, q+B, r+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G1
	Fn258(m, k, j, d, e, O+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I != 0 {
		u = l0 + 20
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(g) {
		goto l
	}
	if g == c {
		goto c
	}
m:
	K = m.G1
	Fn258(m, p, g, c, g, K+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = g - c
	w = p + c
	goto j
l:
	J = int32(*(*int8)(unsafe.Add(a, uint32(p+c))))
	if J < -64 {
		goto m
	}
	goto c
k:
	C = m.G1
	Fn217(m, C+205296, 125, C+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2575(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, g, j, k, l, n, o, i, p, h, q, r, s, d, e int32
	var f, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if b == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(b) < uint32(g) {
		goto e
	}
	if b == g {
		goto c
	}
f:
	t = m.G1
	Fn2784(m, c, g, 0, b, t+595832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(f)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(e)
	return
d:
	e = 1
	f = 80
	goto b
a:
	e = 0
	f = d
	goto b
c:
	switch b + -2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	default:
		d = b
		goto a
	}
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if j < -64 {
		goto f
	}
	goto c
h:
	i = 1
	p = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	h = c + 2
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (p^29559|(q^115))&65535 != 0 {
		goto k
	}
	e = i
	f = 443
	goto b
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if n^1886680168|(o^115) != 0 {
		d = b
		goto a
	}
	e = 1
	f = 443
	goto b
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if l == 29559 {
		goto d
	}
	d = b
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k != 1886680168 {
		d = b
		goto a
	}
	goto d
k:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if (r^29798|(s^112))&65535 != 0 {
		d = h
		goto a
	}
	e = i
	f = 21
	goto b
}
func Fn2582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, c, F, l, s, G, b, n, o, H, t, I, J, g, p, d int32
	var K, L, u, j, k, f, e, N, O, v, w, P, Q, R, S, x int32
	var T, y, U, h, i, V, W, z, X, A, Y, B, Z, aa, q, ab int32
	var C, r, D, ac int32
	_ = U
	E = m.G0
	c = E - 32
	m.G0 = c
	F = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if l <= -1 {
		goto e
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[3]))))
	if G == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	b = l0 + 8
	n = 24
	o = 20
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if H != 1 {
		h = n
		i = o
		goto a
	}
	t = c + 8
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto g
	}
	u = l0 + 12
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(f) < uint32(e) {
		goto b
	}
	if uint32(j) < uint32(f) {
		goto b
	}
	if e == j {
		goto d
	}
	if e == 0 {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(k+e))))
	if N <= -65 {
		goto b
	}
i:
	if f == j {
		goto d
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(k+f))))
	if O <= -65 {
		goto b
	}
d:
	v = f - e
	w = k + e
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q != 1 {
		h = n
		i = o
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S != 47 {
		h = n
		i = o
		goto a
	}
	x = 76
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if T == 3 {
		h = 80
		i = x
		goto a
	}
	y = 80
	U = Fn567(m, l0+y, l0+8)
	a = m.M
	h = y
	i = x
a:
	V = *(*int32)(unsafe.Add(a, uint32(b+i)))
	W = *(*int32)(unsafe.Add(a, uint32(b+h)))
	Fn2583(m, c+20, V, W, b)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	X = *(*int32)(unsafe.Add(a, uint32(c)+28))
	A = m.Env.PyUnicode_FromStringAndSize(m, z, X)
	a = m.M
	if A == 0 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Y < 1 {
		goto l
	}
	m.Env.Free(m, z)
	a = m.M
l:
	B = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0]))) = Z + -1
	m.G0 = c + 32
	return A
k:
	ac = m.G1
	Fn167(m, ac+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G0
	q = aa - 16
	m.G0 = q
	if l != -1 {
		goto m
	}
	ab = m.G2
	C = 8
	r = m.G1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ab+C)<<32 | base.I64_extend_i32_u(r+525684)
	Fn217(m, r+3861, q+C, r+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G1
	Fn258(m, k, j, e, f, P+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 0 {
		u = l0 + 20
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(g) {
		goto n
	}
	if g == d {
		goto c
	}
o:
	L = m.G1
	Fn258(m, p, g, d, g, L+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = g - d
	w = p + d
	goto j
n:
	K = int32(*(*int8)(unsafe.Add(a, uint32(p+d))))
	if K < -64 {
		goto o
	}
	goto c
m:
	D = m.G1
	Fn217(m, D+205296, 125, D+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, f, F, l, t, G, b, n, o, H, u, I, J, g, p, c int32
	var K, L, v, j, k, e, d, N, O, w, x, P, Q, R, S, y int32
	var T, z, U, h, i, V, W, A, q, B, X, Y, r, Z, C, s int32
	var D, aa, ab int32
	_ = U
	E = m.G0
	f = E - 16
	m.G0 = f
	F = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if l <= -1 {
		goto e
	}
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))) = l + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[3]))))
	if G == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	b = l0 + 8
	n = 24
	o = 20
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if H != 1 {
		h = n
		i = o
		goto a
	}
	u = f + 8
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I != 1 {
		goto g
	}
	v = l0 + 12
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto b
	}
	if uint32(j) < uint32(e) {
		goto b
	}
	if d == j {
		goto d
	}
	if d == 0 {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(k+d))))
	if N <= -65 {
		goto b
	}
i:
	if e == j {
		goto d
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(k+e))))
	if O <= -65 {
		goto b
	}
d:
	w = e - d
	x = k + d
j:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(u))) = x
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Q != 1 {
		h = n
		i = o
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(f)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S != 47 {
		h = n
		i = o
		goto a
	}
	y = 76
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if T == 3 {
		h = 80
		i = y
		goto a
	}
	z = 80
	U = Fn567(m, l0+z, l0+8)
	a = m.M
	h = z
	i = y
a:
	V = *(*int32)(unsafe.Add(a, uint32(b+i)))
	W = *(*int32)(unsafe.Add(a, uint32(b+h)))
	A = m.Env.PyUnicode_FromStringAndSize(m, V, W)
	a = m.M
	if A == 0 {
		goto k
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q != 0 {
		*(*int32)(unsafe.Add(a, uint32(q)+16)) = A
		B = m.G1
		X = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0]))) = X + -1
		m.G0 = f + 16
		return q
	}
	ab = m.G1
	Fn167(m, ab+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = m.G1
	Fn167(m, aa+525396)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Y = m.G0
	r = Y - 16
	m.G0 = r
	if l != -1 {
		goto l
	}
	Z = m.G2
	C = 8
	s = m.G1
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = base.I64_extend_i32_u(Z+C)<<32 | base.I64_extend_i32_u(s+525684)
	Fn217(m, s+3861, r+C, s+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G1
	Fn258(m, k, j, d, e, P+596536)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J != 0 {
		v = l0 + 20
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto c
	}
	if uint32(c) < uint32(g) {
		goto m
	}
	if g == c {
		goto c
	}
n:
	L = m.G1
	Fn258(m, p, g, c, g, L+595896)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	w = g - c
	x = p + c
	goto j
m:
	K = int32(*(*int8)(unsafe.Add(a, uint32(p+c))))
	if K < -64 {
		goto n
	}
	goto c
l:
	D = m.G1
	Fn217(m, D+205296, 125, D+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, l, u, v, b, e, f, w, n, d, o, g, p, x, q int32
	var y, c, z, r, A, h, i, j, k, B, C int32
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = u
	e = v
c:
	if b == 0 {
		goto d
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.I32_extend8_s(f) <= -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(f)>>3)&28)))
	if int32(uint32(w)>>(uint(f)%32))&1 != 0 {
		goto a
	}
	n = 1
	d = n
e:
	if b != d {
		goto f
	}
	h = b
	i = 0
	j = n
	k = e
b:
	B = *(*int32)(unsafe.Add(a, uint32(s)+12))
	C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, t, k, h)
	a = m.M
	if C == 0 {
		b = i
		e = j
		goto c
	}
d:
	return base.B2i32(b != 0)
a:
	r = 3
	A = m.G1
	h = r
	i = b + -1
	j = e + 1
	k = A + 203516 + f*r
	goto b
g:
	if uint32(b) <= uint32(d+-1) {
		goto h
	}
	h = d
	i = b - d
	j = o
	k = e
	goto b
f:
	o = e + d
	g = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if g <= -1 {
		goto i
	}
	p = 1
	x = *(*int32)(unsafe.Add(a, uint32(l+int32(uint32(g)>>3)&536870908)))
	if int32(uint32(x)>>(uint(g)%32))&p == 0 {
		d = d + p
		goto e
	}
i:
	goto g
h:
	q = m.G1
	y = m.G0
	c = y - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 19
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 210882
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + 525196
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+14 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 14
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+14 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn2606(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, c, f, p, g, q, r, s, t, h, u, i, v, j int32
	var w, x, d, y, k, e, l, z int32
	n = m.G0
	b = n - 32
	m.G0 = b
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if c <= -1 {
		x = m.G0
		d = x - 16
		m.G0 = d
		if c != -1 {
			l = m.G1
			Fn217(m, l+205296, 125, l+525932)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			y = m.G2
			k = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(y+k)<<32 | base.I64_extend_i32_u(e+525684)
			Fn217(m, e+3861, d+k, e+525916)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		g = b + 12
		Fn565(m, g, l0+8)
		a = m.M
		q = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(q+46)<<32 | base.I64_extend_i32_u(g)
		r = m.G1
		Fn214(m, b, r+32119, b+24)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if s < 1 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+16))
			m.Env.Free(m, t)
			a = m.M
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		u = *(*int32)(unsafe.Add(a, uint32(b)+8))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, u)
		a = m.M
		if i == 0 {
			z = m.G1
			Fn167(m, z+525396)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			if v == 0 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			j = m.G1
			w = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = w + -1
			m.G0 = b + 32
			return i
		}
	}
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, e, z, p, h, f, g, k, q, l, n, A, B, r, s, C int32
	var D, E, F, G, t, H, u, I, J, K, L, d, N, O, v, c int32
	var P, Q, R, i, S, b, T, U, V, W, X, Y, Z int32
	var w, j, x, y int64
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if uint32(o) <= uint32(l2) {
		goto c
	}
	if uint32(l4) < uint32(l5) {
		goto d
	}
	e = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	p = z + l2*12
	h = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(l4-l5) < uint32(h) {
		d = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(p)+4))
	g = l3 + l5
	if uint32(h) < 4 {
		goto e
	}
	k = h + -4
	q = g + k
	if k == 0 {
		goto f
	}
	l = f
	n = g
g:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if A != B {
		d = e
		goto a
	}
	r = 4
	s = n + r
	if uint32(s) < uint32(q) {
		l = l + r
		n = s
		goto g
	}
f:
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	D = *(*int32)(unsafe.Add(a, uint32(f+k)))
	if C == D {
		goto b
	}
	d = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
d:
	R = m.G1
	i = R + 519076
	S = m.G0
	b = S - 32
	m.G0 = b
	if uint32(l4) < uint32(l5) {
		goto h
	}
	if uint32(l4) < uint32(l4) {
		goto i
	}
	T = m.G2
	j = base.I64_extend_i32_u(T+32) << 32
	if uint32(l5) <= uint32(l4) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	U = m.G1
	Fn217(m, U+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = m.G1
	O = m.G0
	v = 32
	c = O - v
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	P = m.G2
	w = base.I64_extend_i32_u(P+v) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+12)
	Q = m.G1
	Fn217(m, Q+1375, c+16, N+519060)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l5
	d = 1
	goto a
e:
	switch h {
	default:
		goto b
	case 1:
	case 2:
		goto k
	case 3:
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if K != L {
		d = e
		goto a
	}
	goto b
l:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	t = 2
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g+t))))
	u = 16
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f+t))))
	if G|H<<(uint(u)%32) == I|J<<(uint(u)%32) {
		goto b
	}
	d = e
	goto a
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	if E == F {
		goto b
	}
	d = e
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Z = m.G1
	Fn217(m, Z+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	X = m.G2
	y = base.I64_extend_i32_u(X+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	Y = m.G1
	Fn217(m, Y+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	V = m.G2
	x = base.I64_extend_i32_u(V+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	W = m.G1
	Fn217(m, W+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, f, e, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+69034, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+69046, 5, l0, g+270)
	a = m.M
	s = Fn302(m, r, e+208979, 6, b+4, g+325)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != f {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+69107, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 5
	h = m.G2
	s = Fn302(m, b+8, e+69046, g, l0, h+270)
	a = m.M
	t = Fn302(m, s, e+69070, g, b+4, h+271)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != f {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, g, p, q, r, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 9
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+473887, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = m.G2
	s = Fn302(m, b+8, e+473896, 11, l0, h+39)
	a = m.M
	t = Fn302(m, s, e+473907, g, b+f, h+76)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn2773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, v, Q, c, e, h, f, w, x, R, y, z, i, A int32
	var B, C, D, E, S, T, F, j, d, G, U, H, I, J, V, k int32
	var l, K, W, X, n, L, Y, Z, o, p, aa, ab, q, N, ac, ad int32
	var ae, r, s, af, ag, t, O, ah, ai, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	R = m.G1
	y = R + 489720
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y+D<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+(A-D*C)&B<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(T)
	F = h + x
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+k<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(X)
	n = K
i:
	L = 1
	Y = Fn786(m, l1, L, L, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 9
	s = ae
j:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+s&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(ag)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ai
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 9
	p = Z
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ab)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ad
	goto a
f:
	G = j + -2
	U = m.G1
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(d-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(V)
	k = J
	l = G
	goto g
}
func Fn2778(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, g, v, R, c, h, w, x, S, y, z, A, B, C, D int32
	var T, U, E, i, F, V, G, H, I, J, W, j, K, X, Y, k int32
	var L, Z, l, aa, ab, n, ac, ad, o, ae, af, p, ag, ah, q int32
	var d, e, N, r, f, s, ai, t, O, aj, u, P int64
	Q = m.G0
	b = Q - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	S = m.G1
	y = S + 489720
	N = 10000
	r = base.I64_div_u_s(e, N)
	z = base.I32_wrap_i64(e - r*N)
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+C<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y+(z-C*B)&A<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	E = h + x
	if 9999999 < uint64(e) {
		h = E
		e = r
		goto e
	}
	i = E
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	F = i + -2
	V = m.G1
	G = base.I32_wrap_i64(f)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+489720+(G-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+F))) = uint16(W)
	j = F
	s = base.I64_extend_i32_u(J)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	K = j + -1
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+489720+base.I32_wrap_i64(s)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+12+K))) = uint8(Y)
	k = K
h:
	L = 1
	Z = Fn786(m, l1, L, L, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = Z
a:
	m.G0 = b + 16
	return q
c:
	aj = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 17
	u = aj
i:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+base.I32_wrap_i64(u)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+-2))) = uint8(af)
	p = o + -1
	P = int64(uint64(u) >> 4)
	if P != 0 {
		o = p
		u = P
		goto i
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+p+-1, 17-p)
	a = m.M
	q = ah
	goto a
b:
	ai = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 17
	t = ai
j:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+base.I32_wrap_i64(t)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+-2))) = uint8(ab)
	n = l + -1
	O = int64(uint64(t) >> 4)
	if O != 0 {
		l = n
		t = O
		goto j
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+n+-1, 17-n)
	a = m.M
	q = ad
	goto a
}
func Fn2783(m *base.Module, l0 int32) int64 {
	d := m.M
	var i, j, k, t, l, n, u, g, o, p, v, b, c int64
	var f, a, e, q, h, r, s, w, x int32
	i = 0
	f = *(*int32)(unsafe.Add(d, uint32(l0)))
	if f == 0 {
		c = i
		goto a
	}
	a = *(*int32)(unsafe.Add(d, uint32(l0)+4))
	if a < 0 {
		c = i
		goto a
	}
	if 18 < uint32(a) {
		c = -1
		goto a
	}
	if a != 0 {
		goto d
	}
	b = 0
c:
	if uint32(f) <= uint32(a) {
		c = b
		goto a
	}
	r = l0 + a
	s = int32(*(*uint8)(unsafe.Add(d, uint32(r)+8)))
	if a+1 != f {
		goto e
	}
	if s&255 == 5 {
		goto f
	}
e:
	if 4 < uint32(s&255) {
		goto b
	}
	c = b
a:
	return c
d:
	if a != 1 {
		goto g
	}
	o = 0
	h = 0
h:
	p = o * 10
	if uint32(f) <= uint32(h) {
		b = p
		goto c
	}
	v = int64(*(*uint8)(unsafe.Add(d, uint32(l0+8+h))))
	b = p + v
	goto c
g:
	j = 0
	e = 0
i:
	k = j * 10
	if uint32(f) <= uint32(e) {
		l = k
		goto j
	}
	t = int64(*(*uint8)(unsafe.Add(d, uint32(l0+e+8))))
	l = k + t
j:
	n = l * 10
	if uint32(f) <= uint32(e+1) {
		g = n
		goto k
	}
	u = int64(*(*uint8)(unsafe.Add(d, uint32(l0+e+9))))
	g = n + u
k:
	q = e + 2
	if q != a&30 {
		j = g
		e = q
		goto i
	}
	if a&1 == 0 {
		b = g
		goto c
	}
	o = g
	h = e + 2
	goto h
b:
	c = b + 1
	goto a
f:
	w = int32(*(*uint8)(unsafe.Add(d, uint32(l0)+776)))
	if w != 0 {
		goto b
	}
	if a == 0 {
		c = b
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(d, uint32(r+7))))
	if x&1 == 0 {
		c = b
		goto a
	}
	goto b
	goto b
}
func Fn2789(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, B, b, d, p, C, e, q, D, f, r, E, g, s, F, t int32
	var u, v, h, i, G, j, H, w, x, I, y, k, z, c, J, K int32
	var A, l, n int32
	o = 0
	B = m.G1
	b = B + 80776
	if uint32(l0) < 65024 {
		goto b
	}
	d = 6
c:
	p = d + 3
	C = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	if uint32(l0) < uint32(C&2097151) {
		goto d
	}
	e = p
e:
	q = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if uint32(l0) < uint32(D&2097151) {
		goto f
	}
	f = q
g:
	r = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(E&2097151) {
		goto h
	}
	g = r
i:
	s = 2
	F = *(*int32)(unsafe.Add(a, uint32(b+g<<(uint(s)%32))))
	t = 11
	u = F << (uint(t) % 32)
	v = l0 << (uint(t) % 32)
	h = base.B2i32(u == v) + base.B2i32(uint32(u) < uint32(v)) + g
	i = b + h<<(uint(s)%32)
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	j = int32(uint32(G) >> 21)
	if 10 < uint32(h) {
		x = 35
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = int32(uint32(H) >> 21)
	if h == 0 {
		y = o
		k = w
		goto k
	}
	x = w
j:
	I = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	y = I & 2097151
	k = x
k:
	if k+(j^-1) == 0 {
		n = j
		goto a
	}
	z = 0
	c = j
l:
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+74290+c))))
	A = z + K
	if uint32(l0-y) < uint32(A) {
		n = c
		goto a
	}
	l = c + 1
	if k+-1 != l {
		z = A
		c = l
		goto l
	}
	n = l
a:
	return n & 1
b:
	d = o
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
}
func Fn2790(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, B, b, d, p, C, e, q, D, f, r, E, g, s, F, t int32
	var u, v, h, i, G, j, H, w, x, I, y, k, z, c, J, K int32
	var A, l, n int32
	o = 0
	B = m.G1
	b = B + 80824
	if uint32(l0) < 69821 {
		goto b
	}
	d = 5
c:
	p = d + 3
	C = *(*int32)(unsafe.Add(a, uint32(b+p<<2)))
	if uint32(l0) < uint32(C&2097151) {
		goto d
	}
	e = p
e:
	q = e + 1
	D = *(*int32)(unsafe.Add(a, uint32(b+q<<2)))
	if uint32(l0) < uint32(D&2097151) {
		goto f
	}
	f = q
g:
	r = f + 1
	E = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(E&2097151) {
		goto h
	}
	g = r
i:
	s = 2
	F = *(*int32)(unsafe.Add(a, uint32(b+g<<(uint(s)%32))))
	t = 11
	u = F << (uint(t) % 32)
	v = l0 << (uint(t) % 32)
	h = base.B2i32(u == v) + base.B2i32(uint32(u) < uint32(v)) + g
	i = b + h<<(uint(s)%32)
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	j = int32(uint32(G) >> 21)
	if 9 < uint32(h) {
		x = 43
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = int32(uint32(H) >> 21)
	if h == 0 {
		y = o
		k = w
		goto k
	}
	x = w
j:
	I = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	y = I & 2097151
	k = x
k:
	if k+(j^-1) == 0 {
		n = j
		goto a
	}
	z = 0
	c = j
l:
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+74325+c))))
	A = z + K
	if uint32(l0-y) < uint32(A) {
		n = c
		goto a
	}
	l = c + 1
	if k+-1 != l {
		z = A
		c = l
		goto l
	}
	n = l
a:
	return n & 1
b:
	d = o
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
}
func Fn2807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, v, Q, c, e, w, g, h, f, x, y, R, z, A, i int32
	var B, C, D, E, F, S, T, G, j, d, H, U, I, J, K, V int32
	var k, l, L, W, X, n, Y, Z, o, p, aa, ab, q, N, ac, ad int32
	var ae, r, s, af, ag, t, O, ah, ai, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = e >> 31
	g = e ^ w - w
	if uint32(g) < 1000 {
		j = 10
		d = g
		goto d
	}
	h = 10
	f = g
e:
	x = c + 6 + h
	y = -4
	R = m.G1
	z = R + 489720
	A = 10000
	i = base.I32_div_u_s(f, A)
	B = f - i*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(z+E<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(z+(B-E*D)&C<<(uint(F)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	G = h + y
	if 9999999 < uint32(f) {
		h = G
		f = i
		goto e
	}
	j = G
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	L = l + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+k<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(X)
	n = L
i:
	Y = Fn786(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = 9
	s = ae
j:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+s&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(ag)
	t = r + -1
	O = int32(uint32(s) >> 4)
	if O != 0 {
		r = t
		s = O
		goto j
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ai
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 9
	p = Z
k:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ab)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ad
	goto a
f:
	H = j + -2
	U = m.G1
	I = 65535
	J = 100
	K = base.I32_div_u_s(d&I, J)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(d-K*J)&I<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(V)
	k = K
	l = H
	goto g
}
func Fn2819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, v, Q, c, e, h, f, w, x, R, y, z, i, A int32
	var B, C, D, E, S, T, F, j, d, G, U, H, I, J, V, k int32
	var l, K, W, X, n, L, Y, o, p, Z, aa, q, N, ab, ac, r int32
	var s, ad, ae, t, O, af, ag, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	R = m.G1
	y = R + 489720
	z = 10000
	i = base.I32_div_u_s(f, z)
	A = f - i*z
	B = 65535
	C = 100
	D = base.I32_div_u_s(A&B, C)
	E = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y+D<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+(A-D*C)&B<<(uint(E)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(T)
	F = h + x
	if 9999999 < uint32(f) {
		h = F
		f = i
		goto e
	}
	j = F
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	K = l + -1
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+489720+k<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+K))) = uint8(X)
	n = K
i:
	L = 1
	Y = Fn786(m, l1, L, L, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Y
a:
	m.G0 = b + 16
	return u
c:
	r = g
	s = 9
j:
	ad = m.G1
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+85823+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(ae)
	t = s + -1
	O = int32(uint32(r) >> 4)
	if O != 0 {
		r = O
		s = t
		goto j
	}
	af = m.G1
	ag = Fn786(m, l1, 1, af+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ag
	goto a
b:
	o = g
	p = 9
k:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+p+-2))) = uint8(aa)
	q = p + -1
	N = int32(uint32(o) >> 4)
	if N != 0 {
		o = N
		p = q
		goto k
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ac
	goto a
f:
	G = j + -2
	U = m.G1
	H = 65535
	I = 100
	J = base.I32_div_u_s(d&H, I)
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U+489720+(d-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+G))) = uint16(V)
	k = J
	l = G
	goto g
}
func Fn2828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var a, i, e, g, f, j, k, o, p, q, l, n, r, s, t, h int32
	var b, c int32
	a = 0
	if uint32(l3) < uint32(l2) {
		goto c
	}
	b = a
	c = a
a:
	*(*int32)(unsafe.Add(d, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(d, uint32(l0))) = b
	return
c:
	i = 1
	e = l3 + i
	g = int32(*(*int16)(unsafe.Add(d, uint32(l1+l3<<(uint(i)%32)))))
	if -1 < g {
		goto d
	}
	f = g & 32767
	if uint32(f) < 16384 {
		goto e
	}
	if f != 32767 {
		goto f
	}
	if uint32(e) < uint32(l2) {
		goto g
	}
	b = a
	c = f
	goto a
b:
	b = 3
	c = h
	goto a
h:
	h = (int32(uint32(g&65472)>>6) + -1) & 65535
	goto b
e:
	b = 2
	c = f
	goto a
d:
	if uint32(g) < 16448 {
		goto h
	}
	if uint32(g) < 32704 {
		goto i
	}
	if uint32(e) < uint32(l2) {
		goto j
	}
	b = a
	c = a
	goto a
f:
	if uint32(l2) <= uint32(e) {
		b = a
		c = f
		goto a
	}
	q = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	b = 2
	c = f<<16 | q + -1073741824
	goto a
g:
	j = l3 + 2
	if uint32(l2) <= uint32(j) {
		b = a
		c = f
		goto a
	}
	k = 1
	o = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(k)%32)))))
	p = int32(*(*uint16)(unsafe.Add(d, uint32(l1+j<<(uint(k)%32)))))
	b = 2
	c = o<<16 | p
	goto a
i:
	if uint32(l2) <= uint32(e) {
		b = a
		c = a
		goto a
	}
	t = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<1))))
	h = (g&32704+-16448)&65472<<10 | t
	goto b
j:
	l = l3 + 2
	if uint32(l2) <= uint32(l) {
		b = a
		c = a
		goto a
	}
	n = 1
	r = int32(*(*uint16)(unsafe.Add(d, uint32(l1+e<<(uint(n)%32)))))
	s = int32(*(*uint16)(unsafe.Add(d, uint32(l1+l<<(uint(n)%32)))))
	h = r<<16 | s
	goto b
}
func Fn2928(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, g, d, k, e, l, c, n, h, f, i int32
	var o, p, q, r, s, t, u, v int64
	j = m.G0
	b = j - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn2927(m, b+24, g, d, k, l2, 0)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	e = *(*int32)(unsafe.Add(a, uint32(b)+44))
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 1 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e
a:
	m.G0 = b + 48
	return
d:
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	if uint32(d) <= uint32(e) {
		f = e
		goto b
	}
	c = e
e:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+c))))
	switch n + -9 {
	case 0, 1, 4, 23:
		goto f
	default:
	case 49:
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	i = c
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	goto a
g:
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = c + 1
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	i = f
	goto h
c:
	f = d
	goto b
f:
	h = c + 1
	if d != h {
		c = h
		goto e
	}
	goto c
	goto c
}
func Fn2967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, c, e, k, b, l, n, u, f, o, v, p, q, w, x, y int32
	var d, g, r, h, i, j int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	e = 1
	k = 4
	s = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(s)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(s)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = 4
	if uint32(l) < uint32(l4) {
		goto h
	}
	n = l
i:
	u = m.Env.Posix_memalign(m, c+12, n, b)
	a = m.M
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	o = l5 * l1
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, f, l2, o)
j:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = 0
k:
	h = b
	i = r
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	r = e
	goto k
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto l
	}
	g = l4
	goto d
g:
	v = m.Env.Realloc(m, l2, b)
	a = m.M
	d = v
	goto b
h:
	n = l4
	goto i
l:
	if uint32(l4) <= uint32(b) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 4
	if uint32(p) < uint32(l4) {
		goto n
	}
	q = p
o:
	w = m.Env.Posix_memalign(m, c+8, q, b)
	a = m.M
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
m:
	y = m.Env.Malloc(m, b)
	a = m.M
	d = y
	goto b
n:
	q = l4
	goto o
}
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, k, d, u, v, l, w, e, x, b, y, n, o, h, p int32
	var z, f, q, A, c, r, g, s, B, i, C int32
	j = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = -1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = k
e:
	u = m.G2
	v = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if v != u+347 {
		goto f
	}
	l = d
g:
	w = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if e != 0 {
		goto h
	}
	n = 0
	o = w + 347
i:
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if n != 0 {
		f = h
		goto a
	}
	if h == 0 {
		p = o
		goto b
	}
	f = h
a:
	if f != 0 {
		i = f
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = A
j:
	r = 0
	if c == -1 {
		i = r
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == c {
		goto k
	}
	s = g
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s
	if g != c {
		c = g
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = B + -1
	i = r
c:
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[0]))) = t
	return i
f:
	q = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if q != 0 {
		d = q
		goto e
	}
	goto d
b:
	z = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = z
	goto a
m:
	if b == 0 {
		goto d
	}
	p = b
	goto b
n:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if y&2 != 0 {
		goto m
	}
	n = base.B2i32(b == 0)
	o = b
	goto i
h:
	x = m.G2
	b = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if b == x+347 {
		l = e
		goto g
	}
	goto n
k:
	s = c + 1
	goto l
}
func Fn2989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	f = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, f+209780, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, f+203322, e, l0, g+348)
	a = m.M
	s = Fn302(m, r, f+208611, 9, b+e, g+112)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3040(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, c, e, k, b, l, n, u, f, o, v, p, q, w, x, y int32
	var d, g, r, h, i, j int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	e = 1
	k = 4
	s = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(s)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(s)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = 4
	if uint32(l) < uint32(l4) {
		goto h
	}
	n = l
i:
	u = m.Env.Posix_memalign(m, c+12, n, b)
	a = m.M
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	o = l5 * l1
	if o == 0 {
		goto j
	}
	base.MemoryCopy(m, f, l2, o)
j:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = 0
k:
	h = b
	i = r
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	r = e
	goto k
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto l
	}
	g = l4
	goto d
g:
	v = m.Env.Realloc(m, l2, b)
	a = m.M
	d = v
	goto b
h:
	n = l4
	goto i
l:
	if uint32(l4) <= uint32(b) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 4
	if uint32(p) < uint32(l4) {
		goto n
	}
	q = p
o:
	w = m.Env.Posix_memalign(m, c+8, q, b)
	a = m.M
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
m:
	y = m.Env.Malloc(m, b)
	a = m.M
	d = y
	goto b
n:
	q = l4
	goto o
}
func Fn3046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, R, c, g, w, x, S, y, z, A, B, C, D, T int32
	var U, E, h, F, V, G, H, I, J, W, i, K, X, Y, j, L int32
	var Z, k, aa, ab, l, ac, ad, n, ae, af, o, ag, ah, p int32
	var q, d, e, N, r, f, s, t, O, u, P int64
	Q = m.G0
	b = Q - 32
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(b+8)))
	if uint64(d) < 1000 {
		h = 20
		f = d
		goto d
	}
	g = 20
	e = d
e:
	w = c + 12 + g
	x = -4
	S = m.G1
	y = S + 489720
	N = 10000
	r = base.I64_div_u_s(e, N)
	z = base.I32_wrap_i64(e - r*N)
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(y+C<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(y+(z-C*B)&A<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(U)
	E = g + x
	if 9999999 < uint64(e) {
		g = E
		e = r
		goto e
	}
	h = E
	f = r
d:
	if uint64(f) <= 9 {
		i = h
		s = f
		goto f
	}
	F = h + -2
	V = m.G1
	G = base.I32_wrap_i64(f)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+489720+(G-J*I)&H<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+F))) = uint16(W)
	i = F
	s = base.I64_extend_i32_u(J)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		j = i
		goto h
	}
g:
	K = i + -1
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+489720+base.I32_wrap_i64(s)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+12+K))) = uint8(Y)
	j = K
h:
	L = 1
	Z = Fn786(m, l1, L, L, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = Z
a:
	m.G0 = b + 32
	return p
c:
	n = 17
	u = q
i:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+base.I32_wrap_i64(u)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+16+n+-2))) = uint8(af)
	o = n + -1
	P = int64(uint64(u) >> 4)
	if P != 0 {
		n = o
		u = P
		goto i
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+16+o+-1, 17-o)
	a = m.M
	p = ah
	goto a
b:
	k = 17
	t = q
j:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+477012+base.I32_wrap_i64(t)&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+16+k+-2))) = uint8(ab)
	l = k + -1
	O = int64(uint64(t) >> 4)
	if O != 0 {
		k = l
		t = O
		goto j
	}
	ac = m.G1
	ad = Fn786(m, l1, 1, ac+476257, 2, b+16+l+-1, 17-l)
	a = m.M
	p = ad
	goto a
}
func Fn3064(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, g, r, s, t, j, u, c, d, k, e, h, l, n, f, v int32
	var w, x, y, b, o, p, q int32
	i = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	s = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = *(*int32)(unsafe.Add(a, uint32(g)+8))
	m.Env.PyEval_RestoreThread(m, t)
	a = m.M
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = s
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	if u == i {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < uint32(c) {
		goto a
	}
	d = c << 2
	if 2147483645 <= uint32(d) {
		goto a
	}
	if d != 0 {
		goto d
	}
	e = 4
e:
	if uint32(c) < 2 {
		goto f
	}
	h = d + -4
	if h == 0 {
		goto g
	}
	base.MemoryFill(m, e, int32(0), h)
g:
	l = h + e
h:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
i:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == 0 {
		b = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if w == 0 {
		b = f
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	m.Env.Free(m, x)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	b = y
b:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(o)
	p = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	return p
j:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G1
	Fn217(m, q+201954, 35, q+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = m.Env.Malloc(m, d)
	a = m.M
	if k == 0 {
		goto j
	}
	e = k
	goto e
f:
	if c == 0 {
		goto i
	}
	l = e
	goto h
}
func Fn3085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, e, f, l, n, g, d, o, h, i, p, j int32
	var q, r, s, t, u, v int64
	k = m.G0
	b = k - 64
	m.G0 = b
	c = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	if n != 2 {
		Fn3086(m, b+24, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if r != 1 {
			h = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			i = m.G1
			p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
			if p != 0 {
				j = i + 604704
			} else {
				j = h
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 604704
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = e
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
		if o == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn3087(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, c, e, f, l, n, g, d, o, h, i, p, j int32
	var q, r, s, t, u, v int64
	k = m.G0
	b = k - 64
	m.G0 = b
	c = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = 0
	f = m.Env.PyEval_SaveThread(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if n != 2 {
		Fn3088(m, b+24, b)
		a = m.M
		r = *(*int64)(unsafe.Add(a, uint32(b)+24))
		if r != 1 {
			h = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = h
			i = m.G1
			p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[53])))
			if p != 0 {
				j = i + 500372
			} else {
				j = h
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		} else {
			s = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = s
			t = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = t
			u = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
			v = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d + 500372
		m.Env.PyEval_RestoreThread(m, f)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = e
		o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[3]))))
		if o == g {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 64
	return
}
func Fn3101(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, d, h, u, i, v, w, e, j, x, y, k, z, c int32
	var A, l, B, n, C, o, p, D, E, f, F, q, g, r int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if d <= -1 {
		goto b
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = d + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	if u == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	m.T0[l1].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch v {
	case 0:
		o = i
		goto d
	default:
	case 2:
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if w != 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
a:
	o = 0
d:
	p = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = D + -1
	m.G0 = b + 48
	return o
b:
	E = m.G0
	f = E - 16
	m.G0 = f
	if d != -1 {
		goto h
	}
	F = m.G2
	q = 8
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(F+q)<<32 | base.I64_extend_i32_u(g+525684)
	Fn217(m, g+3861, f+q, g+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = b + 8
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3058(m, n, i, C)
	a = m.M
	Fn3036(m, n)
	a = m.M
	goto a
f:
	k = m.G1
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 205095
	A = m.G2
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(A+l)<<32 | base.I64_extend_i32_u(c)
	B = m.G1
	Fn217(m, B+3861, c+l, k+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = *(*int32)(unsafe.Add(a, uint32(e+4)))
	y = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, j, x, y)
	a = m.M
	goto a
h:
	r = m.G1
	Fn217(m, r+205296, 125, r+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3103(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, d, h, u, v, i, w, x, e, j, y, z, k, A int32
	var c, B, l, C, n, D, o, p, E, F, f, G, q, g, r int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if d <= -1 {
		goto b
	}
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = d + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	if u == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.T0[v].(func(*base.Module, int32, int32))(m, b+8, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	switch w {
	case 0:
		o = i
		goto d
	default:
	case 2:
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if x != 1 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
a:
	o = 0
d:
	p = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = E + -1
	m.G0 = b + 48
	return o
b:
	F = m.G0
	f = F - 16
	m.G0 = f
	if d != -1 {
		goto h
	}
	G = m.G2
	q = 8
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(G+q)<<32 | base.I64_extend_i32_u(g+525684)
	Fn217(m, g+3861, f+q, g+525916)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	n = b + 8
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn3058(m, n, i, D)
	a = m.M
	Fn3036(m, n)
	a = m.M
	goto a
f:
	k = m.G1
	A = m.G0
	c = A - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 205095
	B = m.G2
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(B+l)<<32 | base.I64_extend_i32_u(c)
	C = m.G1
	Fn217(m, C+3861, c+l, k+525788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(e+4)))
	z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, j, y, z)
	a = m.M
	goto a
h:
	r = m.G1
	Fn217(m, r+205296, 125, r+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3106(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, d, f, q, g, h, r, s, i, t, j, u, v, e int32
	var w, c, k, l, x, y int32
	var z, A, n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	p = m.G9
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	q = m.G2
	g = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(q+g)<<32 | base.I64_extend_i32_u(b+12)
	h = m.G1
	r = Fn421(m, b+20, h+526436, h+2825, b+g)
	a = m.M
	if r != 0 {
		e = m.G1
		w = m.G0
		c = w - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 461777
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 526060
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		k = m.G2
		n = 32
		l = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(n)%64) | base.I64_extend_i32_u(c+l)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(n)%64) | base.I64_extend_i32_u(c)
		x = m.G1
		Fn217(m, x+3518, c+16, e+594476)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+20))
		i = *(*int32)(unsafe.Add(a, uint32(b)+24))
		t = *(*int32)(unsafe.Add(a, uint32(b)+28))
		j = m.Env.PyUnicode_FromStringAndSize(m, i, t)
		a = m.M
		if j == 0 {
			y = m.G1
			Fn167(m, y+525396)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if s == 0 {
			} else {
				m.Env.Free(m, i)
				a = m.M
			}
			u = *(*int32)(unsafe.Add(a, uint32(b)))
			if u == 0 {
			} else {
				v = *(*int32)(unsafe.Add(a, uint32(b)+4))
				m.Env.Free(m, v)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 48
			return
		}
	}
}
func Fn3118(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var g, u, b, o, h, e, p, v, c, i, q, w, r, j, k, x int32
	var y, z, A, d, B, s, f, l, n int32
	var t int64
	g = 0
	u = m.G0
	b = u - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 4311744512
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 42949673210
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 17179869184
	o = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+82)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(b)+74)) = 144680345676153346
	*(*uint8)(unsafe.Add(a, uint32(b)+72)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(o)
	h = 2
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45035996273704961
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 9007199254740993
	e = b + 84
	p = 1
	v = m.G0
	c = v - 16
	m.G0 = c
	i = 4
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = q << 1
	if uint32(p) < uint32(r) {
		goto b
	}
	j = p
c:
	if uint32(j) < uint32(i) {
		goto d
	}
	k = j
e:
	Fn3120(m, c+i, q, w, k, 4, 12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x != 1 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = int64(uint64(l1) >> 32)
	d = base.I32_wrap_i64(t)
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == 0 {
		l = 1
		goto a
	}
	f = m.Env.Malloc(m, d)
	a = m.M
	if f == 0 {
		goto h
	}
	if d == 0 {
		l = f
		goto a
	}
	base.MemoryCopy(m, f, base.I32_wrap_i64(l1), d)
	l = f
a:
	n = B + s*12
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 1
	base.MemoryCopy(m, l0, b+8, int32(104))
	m.G0 = b + 112
	return
b:
	j = r
	goto c
d:
	k = i
	goto e
f:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	m.G0 = c + 16
	goto g
h:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, c, e, k, b, q, f, l, r, s, t, u, d, g, n, h int32
	var i, j int32
	var o int64
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	k = 4
	o = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(o)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(o)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = m.Env.Posix_memalign(m, c+12, int32(4), b)
	a = m.M
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	l = l5 * l1
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, f, l2, l)
h:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	n = 0
i:
	h = b
	i = n
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	n = e
	goto i
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto j
	}
	g = l4
	goto d
g:
	r = m.Env.Realloc(m, l2, b)
	a = m.M
	d = r
	goto b
j:
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	s = m.Env.Posix_memalign(m, c+8, int32(4), b)
	a = m.M
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t
	goto b
k:
	u = m.Env.Malloc(m, b)
	a = m.M
	d = u
	goto b
}
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, u, P, c, e, g, f, v, w, Q, x, y, h, z, A int32
	var B, C, D, R, S, E, i, d, F, T, G, H, I, U, j, k int32
	var J, V, W, l, K, X, Y, n, o, Z, aa, p, L, ab, ac, ad int32
	var q, r, ae, af, s, N, ag, ah, t int32
	O = m.G0
	b = O - 16
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u&33554432 != 0 {
		goto b
	}
	if u&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) < 1000 {
		i = 10
		d = e
		goto d
	}
	g = 10
	f = e
e:
	v = c + 6 + g
	w = -4
	Q = m.G1
	x = Q + 489720
	y = 10000
	h = base.I32_div_u_s(f, y)
	z = f - h*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(x+C<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32(x+(z-C*B)&A<<(uint(D)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(v+-2))) = uint16(S)
	E = g + w
	if 9999999 < uint32(f) {
		g = E
		f = h
		goto e
	}
	i = E
	d = h
d:
	if 9 < uint32(d) {
		goto f
	}
	j = d
	k = i
g:
	if e == 0 {
		goto h
	}
	if j == 0 {
		l = k
		goto i
	}
h:
	J = k + -1
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+489720+j<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(W)
	l = J
i:
	K = 1
	X = Fn786(m, l1, K, K, 0, c+6+l, 10-l)
	a = m.M
	m.G0 = c + 16
	t = X
a:
	m.G0 = b + 16
	return t
c:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = 9
	r = ad
j:
	ae = m.G1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85823+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+q+-2))) = uint8(af)
	s = q + -1
	N = int32(uint32(r) >> 4)
	if N != 0 {
		q = s
		r = N
		goto j
	}
	ag = m.G1
	ah = Fn786(m, l1, 1, ag+476257, 2, b+8+s+-1, 9-s)
	a = m.M
	t = ah
	goto a
b:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = Y
k:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+477012+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+n+-2))) = uint8(aa)
	p = n + -1
	L = int32(uint32(o) >> 4)
	if L != 0 {
		n = p
		o = L
		goto k
	}
	ab = m.G1
	ac = Fn786(m, l1, 1, ab+476257, 2, b+8+p+-1, 9-p)
	a = m.M
	t = ac
	goto a
f:
	F = i + -2
	T = m.G1
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T+489720+(d-I*H)&G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(U)
	j = I
	k = F
	goto g
}
func Fn3155(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, A, b, e, o, B, f, p, C, g, q, D, h, r, E, i int32
	var s, F, j, t, G, k, u, v, H, l, w, I, n, x, J, y int32
	var z, K, L, c int32
	if 255 < uint32(l0) {
		goto b
	}
	d = 1
	if uint32((l0+-97)&255) < 26 {
		c = d
		goto a
	}
	if l0 == 95 {
		c = d
		goto a
	}
	if uint32((l0+-48)&255) < 10 {
		c = d
		goto a
	}
	if uint32(l0+-65) < 26 {
		c = d
		goto a
	}
b:
	A = m.G1
	b = A + 341732
	if uint32(l0) < 63744 {
		goto c
	}
	e = 398
d:
	o = e + 199
	B = *(*int32)(unsafe.Add(a, uint32(b+o<<3)))
	if uint32(l0) < uint32(B) {
		goto e
	}
	f = o
f:
	p = f + 99
	C = *(*int32)(unsafe.Add(a, uint32(b+p<<3)))
	if uint32(l0) < uint32(C) {
		goto g
	}
	g = p
h:
	q = g + 50
	D = *(*int32)(unsafe.Add(a, uint32(b+q<<3)))
	if uint32(l0) < uint32(D) {
		goto i
	}
	h = q
j:
	r = h + 25
	E = *(*int32)(unsafe.Add(a, uint32(b+r<<3)))
	if uint32(l0) < uint32(E) {
		goto k
	}
	i = r
l:
	s = i + 12
	F = *(*int32)(unsafe.Add(a, uint32(b+s<<3)))
	if uint32(l0) < uint32(F) {
		goto m
	}
	j = s
n:
	t = j + 6
	G = *(*int32)(unsafe.Add(a, uint32(b+t<<3)))
	if uint32(l0) < uint32(G) {
		goto o
	}
	k = t
p:
	u = 3
	v = k + u
	H = *(*int32)(unsafe.Add(a, uint32(b+v<<(uint(u)%32))))
	if uint32(l0) < uint32(H) {
		goto q
	}
	l = v
r:
	w = l + 2
	I = *(*int32)(unsafe.Add(a, uint32(b+w<<3)))
	if uint32(l0) < uint32(I) {
		goto s
	}
	n = w
t:
	x = n + 1
	J = *(*int32)(unsafe.Add(a, uint32(b+x<<3)))
	if uint32(l0) < uint32(J) {
		goto u
	}
	y = x
v:
	z = b + y<<3
	K = *(*int32)(unsafe.Add(a, uint32(z)))
	L = *(*int32)(unsafe.Add(a, uint32(z+4)))
	c = base.B2i32(uint32(K) <= uint32(l0)) & base.B2i32(uint32(l0) <= uint32(L))
a:
	return c
c:
	e = 0
	goto d
e:
	f = e
	goto f
g:
	g = f
	goto h
i:
	h = g
	goto j
k:
	i = h
	goto l
m:
	j = i
	goto n
o:
	k = j
	goto p
q:
	l = k
	goto r
s:
	n = l
	goto t
u:
	y = n
	goto v
}
func Fn3177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, g, f, i, s, j, k, t, l, h, u, v, n, c, w int32
	var x, y, o, z, d, A, B, p, C, e, D, E int32
	var q int64
	r = m.G0
	b = r - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	g = l2 & 134217727
	f = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	if uint32(f) <= uint32(g) {
		goto a
	}
	i = -1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	j = int32(int64(i<<(uint(s)%32)) ^ int64(i))
	if g&j != 0 {
		goto a
	}
	k = l4 & 134217727
	if uint32(f) <= uint32(k) {
		goto b
	}
	if k&j != 0 {
		goto b
	}
	if l3&1 == 0 {
		goto c
	}
	l = int32(uint32(l3) >> 16)
d:
	h = l + g
	if uint32(h) < uint32(f) {
		goto e
	}
	u = m.G1
	v = m.G0
	n = 32
	c = v - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = m.G2
	q = base.I64_extend_i32_u(w+n) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+12)
	x = m.G1
	Fn217(m, x+1375, c+16, u+530168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+120))
	*(*int32)(unsafe.Add(a, uint32(E+h<<2))) = l4
	m.G0 = b + 16
	return
b:
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(B+360)<<32 | base.I64_extend_i32_u(b+4)
	p = m.G1
	C = m.G0
	e = C - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p + 3188
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p + 530152
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(y+360)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 3208
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o + 530136
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+int32(uint32(l3)>>8)&255)+352)))
	l = t
	goto d
}
func Fn3197(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, e, A, f, B, s, O, g, j, t, P, b, Q, o, k, R int32
	var C, u, S, D, T, E, U, p, V, F, W, X, Y, Z, G, H int32
	var aa, h, l, v, ab, c, ac, q, n, ad, I, w, ae, J, af, K int32
	var ag, i, ah, L, x, d, y, ai, N, aj, r, ak int32
	z = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(e)+80))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == f {
		r = z
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+88))
	s = *(*int32)(unsafe.Add(a, uint32(e)+84))
	O = m.G0
	g = O - 16
	m.G0 = g
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	P = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(P)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(j) {
		goto j
	}
	if b == j {
		goto c
	}
k:
	V = m.G1
	Fn258(m, t, j, b, j, V+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ak = m.G1
	Fn2784(m, y, f, d, f, ak+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return r
i:
	aa = m.G0
	h = aa - 16
	m.G0 = h
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(ab)+80))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(l) {
		goto l
	}
	if c == l {
		goto d
	}
m:
	ah = m.G1
	Fn258(m, v, l, c, l, ah+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Y = m.G1
	Z = m.G1
	Fn296(m, Z+76155, 43, Y+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if B == -1 {
		goto p
	}
	G = B + 1
	H = s
	goto i
q:
	if p != 10 {
		goto o
	}
	if s == -1 {
		goto n
	}
	F = 1
	G = F
	H = s + F
	goto i
c:
	if b == j {
		goto r
	}
	o = t + b
	k = int32(*(*int8)(unsafe.Add(a, uint32(o))))
	if k <= -1 {
		goto s
	}
	p = k & 255
e:
	m.G0 = g + 16
	goto q
j:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(t+b))))
	if Q < -64 {
		goto k
	}
	goto c
t:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o)+3)))
	p = D<<6 | U&63 | u<<18&1835008
	goto e
r:
	T = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(T+32)<<32 | base.I64_extend_i32_u(g+4)
	E = m.G1
	Fn217(m, E+1099, g+8, E+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	C = R & 63
	u = k & 31
	if !(4294967263 < uint32(k)) {
		p = u<<6 | C
		goto e
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	D = C<<6 | S&63
	if 4294967280 <= uint32(k) {
		goto t
	}
	p = D | u<<12
	goto e
p:
	W = m.G1
	X = m.G1
	Fn296(m, X+76155, 43, W+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = G
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = H
	d = x + A
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = d
	y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d == 0 {
		goto b
	}
	if uint32(d) < uint32(f) {
		goto u
	}
	if d == f {
		goto b
	}
	goto h
v:
	if 2048 <= uint32(i) {
		goto w
	}
	x = 2
	goto f
x:
	if 128 <= uint32(i) {
		goto v
	}
	x = 1
	goto f
d:
	if c == l {
		goto y
	}
	q = v + c
	n = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if n <= -1 {
		goto z
	}
	i = n & 255
g:
	m.G0 = h + 16
	goto x
l:
	ac = int32(*(*int8)(unsafe.Add(a, uint32(v+c))))
	if ac < -64 {
		goto m
	}
	goto d
A:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	i = J<<6 | ag&63 | w<<18&1835008
	goto g
y:
	af = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(af+32)<<32 | base.I64_extend_i32_u(h+4)
	K = m.G1
	Fn217(m, K+1099, h+8, K+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	I = ad & 63
	w = n & 31
	if !(4294967263 < uint32(n)) {
		i = w<<6 | I
		goto g
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	J = I<<6 | ae&63
	if 4294967280 <= uint32(n) {
		goto A
	}
	i = J | w<<12
	goto g
w:
	if uint32(i) < 65536 {
		goto B
	}
	L = 4
C:
	x = L
	goto f
B:
	L = 3
	goto C
b:
	if d == f {
		r = z
		goto a
	}
	N = 1
	aj = int32(*(*int8)(unsafe.Add(a, uint32(y+d))))
	if -1 < aj {
		r = N
		goto a
	}
	r = N
	goto a
u:
	ai = int32(*(*int8)(unsafe.Add(a, uint32(y+d))))
	if ai < -64 {
		goto h
	}
	goto b
	goto b
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, b, q, e, f, A, g, r, h, s, i, j, B, d, k, t int32
	var C, u, l, v, D, E, F, G, H, I, n, w, o, x, p, c int32
	var J, y int32
	var K int64
	z = m.G0
	b = z - 16
	m.G0 = b
	if 67108863 < uint32(l0) {
		goto a
	}
	q = 1
	if uint32(q) < uint32(l0) {
		goto d
	}
	e = q
e:
	f = e << 6
	if 2147483585 <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	A = m.Env.Posix_memalign(m, b+12, int32(64), f)
	a = m.M
	if A != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		goto b
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	h = r
	s = g
	i = 12
	j = e
f:
	if h != j {
		n = s
		w = j
		goto c
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	u = t << 1
	if uint32(k) < uint32(u) {
		goto g
	}
	l = k
h:
	v = 64
	Fn3157(m, d+k, t, C, l, v, v)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if D != 1 {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2746(m, 776, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn194(m, 64, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	y = m.G1
	Fn217(m, y+201954, 35, y+521316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = l0
	goto e
k:
	c = m.Env.Malloc(m, int32(776))
	a = m.M
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+760)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+756)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	K = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+764)) = K
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = J
	m.G0 = b + 16
	return c
c:
	o = n + i
	x = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	*(*int64)(unsafe.Add(a, uint32(o+-8))) = 17179869184
	*(*uint8)(unsafe.Add(a, uint32(o+-12))) = uint8(x)
	p = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if e != p {
		h = p
		s = n
		i = i + 64
		j = w
		goto f
	}
	goto k
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	n = H
	w = I
	goto c
g:
	l = u
	goto h
i:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	m.G0 = d + 16
	goto l
}
func Fn3257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, q, h, i, e, B, f, r, C, c, j, s, k, t, D, u int32
	var l, n, E, F, G, H, I, J, o, v, w, x, g, K, p, L int32
	var N, y, O, P, z, b, Q, R int32
	var A int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	h = int32(uint32(d) >> (uint(q) % 32))
	if 2097152 < uint32(h) {
		goto a
	}
	i = q & 31
	e = int32(1) << (uint(i) % 32)
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(B-d) < uint32(e) {
		goto b
	}
	o = d
	v = i
c:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	x = int32(8) << (uint(i) % 32)
	if x == 0 {
		goto d
	}
	base.MemoryFill(m, w+o<<3, int32(0), x)
d:
	g = int32(int64(o) + int64(e))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	K = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	p = int32(int64(h<<(uint(v)%32)) + int64(K))
	if uint32(g) <= uint32(p) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(w+p<<3))) = -4398046511104
	L = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if L != 1 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	y = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if !(uint32(N<<2+g<<3) <= uint32(y)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(l0))) = 45
		return
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	return
e:
	O = m.G1
	P = m.G0
	z = 32
	b = P - z
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	Q = m.G2
	A = base.I64_extend_i32_u(Q+z) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+12)
	R = m.G1
	Fn217(m, R+1375, b+16, O+528456)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0))) = 42
	return
b:
	f = l1 + 12
	r = 8
	C = m.G0
	c = C - 16
	m.G0 = c
	j = int32(int64(e) + int64(d))
	if uint32(e) <= uint32(j) {
		goto g
	}
	s = 0
	Fn257(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	o = J
	v = I & 31
	goto c
g:
	k = 4
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = t << 1
	if uint32(j) < uint32(u) {
		goto i
	}
	l = j
j:
	if uint32(l) < uint32(k) {
		goto k
	}
	n = l
l:
	Fn3157(m, c+k, t, D, n, r, r)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if E != 1 {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = u
	goto j
k:
	n = k
	goto l
m:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = H
	m.G0 = c + 16
	goto h
}
func Fn3303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, D, q, E, b, F, G, H, r, c, I, J, s, K, d, L int32
	var l, N, g, h, O, e, t, P, u, n, v, Q, R, S, T, U int32
	var o, V, i, j, W, f, w, X, x, p, y, Y, Z, aa, ab, ac int32
	var z, ad, A, B int32
	var C int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if uint32(k) <= uint32(l2) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	q = 4
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = E + l2<<(uint(q)%32)
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	switch F {
	default:
		B = q
	case 2:
		goto f
	case 4, 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	case 8, 9:
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+B))) = l3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	return
g:
	B = 12
	goto j
b:
	z = D + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = z
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ad == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(z+k<<4) <= uint32(A) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	return
i:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != V {
		goto c
	}
	i = 4
	j = b + i
	W = m.G0
	f = W - 16
	m.G0 = f
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	x = w << 1
	if uint32(i) < uint32(x) {
		goto k
	}
	p = i
l:
	y = 4
	Fn3157(m, f+i, w, X, p, y, y)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if Y != 1 {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l != N {
		goto d
	}
	g = 4
	h = b + g
	O = m.G0
	e = O - 16
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(h)+4))
	u = t << 1
	if uint32(g) < uint32(u) {
		goto n
	}
	n = g
o:
	v = 4
	Fn3157(m, e+g, t, P, n, v, v)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if Q != 1 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, R, S)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = m.G1
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 208293
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 531960
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = m.G1
	H = m.G0
	r = 32
	c = H - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	I = m.G2
	C = base.I64_extend_i32_u(I+r) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | base.I64_extend_i32_u(c+12)
	J = m.G1
	Fn217(m, J+1375, c+16, G+531944)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(U+l<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 1
	goto b
n:
	n = u
	goto o
p:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = T
	m.G0 = e + 16
	goto d
c:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ac+o<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 1
	goto b
k:
	p = x
	goto l
m:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = ab
	m.G0 = f + 16
	goto c
}
func Fn3314(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 80
	a = g - d
	m.G0 = a
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 533828
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 533812
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 533796
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 533780
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 533764
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 533748
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 533580
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 533732
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 533716
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 1380
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 1352
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 1328
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + 1704
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 1700
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 1312
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + 1696
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 1708
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	e = 4
	f = 9
	h = Fn945(m, l1, c+209915, e, c+533844, f, a+e, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn3318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, i, d, j, e, n, o, f, p, q, r, s, t int32
	var g, u, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+209628, 10)
	a = m.M
	if n != 0 {
		c = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75101, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn3361(m, h, l1)
	a = m.M
	if r == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209096, 1)
	a = m.M
	c = z
	goto a
c:
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75102, 2)
	a = m.M
	if t != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 521756
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn3361(m, h, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn838(m, b, w+75099, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3324(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aR, b, aS, aT, G, H, aU, aV, f, aW, I, A, J, s, g, h int32
	var aX, K, aY, t, L, N, O, P, Q, R, S, T, U, c, aZ, V int32
	var W, a0, a1, i, a2, X, B, Y, u, j, k, a3, Z, a4, v, aa int32
	var ab, ac, ad, ae, af, ag, ah, ai, d, a5, aj, ak, a6, a7, l, a8 int32
	var al, C, am, w, n, o, a9, an, ba, x, ao, ap, aq, ar, as, at int32
	var au, av, aw, e, bb, ax, ay, bc, bd, p, be, az, D, aA, y, q int32
	var r, bf, aB, bg, z, aC, aD, aE, aF, aG, aH, aI, aJ, aK int32
	var E, aL, bh, aM, F, aN, bi, aO, bj, bk, bl, bm, bn, bo, bp, bq int64
	var br, bs, bt, bu, bv, aP, bw, aQ int64
	aR = m.G0
	b = aR - 96
	m.G0 = b
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aS != -1 {
		goto e
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	aL = 4
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = 17179869184
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn3256(m, b, aT)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	H = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if H != 0 {
		goto f
	}
	f = 0
g:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	I = aW << 1
	if uint32(I) < uint32(f) {
		goto h
	}
	A = I
i:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A
	bh = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aM = bh * base.I64_extend_i32_u(f)
	if base.I32_wrap_i64(int64(uint64(aM)>>32)) != 0 {
		goto a
	}
	J = base.I32_wrap_i64(aM)
	s = J + A
	if uint32(s) < uint32(J) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if uint32(s) <= uint32(g) {
		T = s
		goto j
	}
	h = s - g
	aX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(h) <= uint32(aX-g) {
		t = g
		goto k
	}
	K = 4
	Fn3153(m, b+28, g, h, K, K)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(b)+36))
	t = aY
k:
	L = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = 2
	O = L + t<<(uint(N)%32)
	if uint32(h) < uint32(N) {
		R = t
		S = O
		goto l
	}
	P = h<<2 + -4
	if P == 0 {
		goto m
	}
	base.MemoryFill(m, O, int32(0), P)
m:
	Q = t + h
	R = Q + -1
	S = L + Q<<2 + -4
l:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	T = R + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T
	F = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	aN = 4
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 17179869184
	c = b + 48
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn3256(m, c, aZ)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if W != 0 {
		goto n
	}
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = i
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	X = a2 << 1
	if uint32(X) < uint32(i) {
		goto p
	}
	B = X
q:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = B
	bi = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aO = bi * base.I64_extend_i32_u(i)
	if base.I32_wrap_i64(int64(uint64(aO)>>32)) != 0 {
		goto b
	}
	Y = base.I32_wrap_i64(aO)
	u = Y + B
	if uint32(u) < uint32(Y) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if uint32(u) <= uint32(j) {
		ah = u
		goto r
	}
	k = u - j
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(k) <= uint32(a3-j) {
		v = j
		goto s
	}
	Z = 4
	Fn3153(m, b+76, j, k, Z, Z)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	v = a4
s:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	ab = 2
	ac = aa + v<<(uint(ab)%32)
	if uint32(k) < uint32(ab) {
		af = v
		ag = ac
		goto t
	}
	ad = k<<2 + -4
	if ad == 0 {
		goto u
	}
	base.MemoryFill(m, ac, int32(0), ad)
u:
	ae = v + k
	af = ae + -1
	ag = aa + ae<<2 + -4
t:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 0
	ah = af + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ah
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
	bj = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+44)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+68)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0)+76)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+84)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0)+92)) = bt
	bu = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = bu
e:
	d = l0 + 12
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn3256(m, d, a5)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if ak != 0 {
		goto v
	}
	l = 0
w:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	al = a8 << 1
	if uint32(al) < uint32(l) {
		goto x
	}
	C = al
y:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = C
	bv = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aP = bv * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(aP)>>32)) != 0 {
		goto c
	}
	am = base.I32_wrap_i64(aP)
	w = am + C
	if uint32(w) < uint32(am) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if uint32(w) <= uint32(n) {
		av = w
		goto z
	}
	o = w - n
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if uint32(o) <= uint32(a9-n) {
		x = n
		goto A
	}
	an = 4
	Fn3153(m, l0+40, n, o, an, an)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)+36))
	x = ba
A:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ap = 2
	aq = ao + x<<(uint(ap)%32)
	if uint32(o) < uint32(ap) {
		at = x
		au = aq
		goto B
	}
	ar = o<<2 + -4
	if ar == 0 {
		goto C
	}
	base.MemoryFill(m, aq, int32(0), ar)
C:
	as = x + o
	at = as + -1
	au = ao + as<<2 + -4
B:
	*(*int32)(unsafe.Add(a, uint32(au))) = 0
	av = at + 1
z:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = av
	e = l0 + 60
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	Fn3256(m, e, bb)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if ay != 0 {
		goto D
	}
	p = 0
E:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = p
	be = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	az = be << 1
	if uint32(az) < uint32(p) {
		goto F
	}
	D = az
G:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = D
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aQ = bw * base.I64_extend_i32_u(p)
	if base.I32_wrap_i64(int64(uint64(aQ)>>32)) != 0 {
		goto d
	}
	aA = base.I32_wrap_i64(aQ)
	y = aA + D
	if uint32(y) < uint32(aA) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+36))
	if uint32(y) <= uint32(q) {
		aJ = y
		goto H
	}
	r = y - q
	bf = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(r) <= uint32(bf-q) {
		z = q
		goto I
	}
	aB = 4
	Fn3153(m, l0+88, q, r, aB, aB)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	z = bg
I:
	aC = *(*int32)(unsafe.Add(a, uint32(e)+32))
	aD = 2
	aE = aC + z<<(uint(aD)%32)
	if uint32(r) < uint32(aD) {
		aH = z
		aI = aE
		goto J
	}
	aF = r<<2 + -4
	if aF == 0 {
		goto K
	}
	base.MemoryFill(m, aE, int32(0), aF)
K:
	aG = z + r
	aH = aG + -1
	aI = aC + aG<<2 + -4
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = 0
	aJ = aH + 1
H:
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aJ
	m.G0 = b + 96
	return
f:
	aU = *(*int32)(unsafe.Add(a, uint32(G)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+H<<3+-4)))
	f = aV
	goto g
h:
	A = f
	goto i
a:
	U = m.G1
	Fn191(m, U+208156, 34, U+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+W<<3+-4)))
	i = a1
	goto o
p:
	B = i
	goto q
b:
	ai = m.G1
	Fn191(m, ai+208156, 34, ai+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6+ak<<3+-4)))
	l = a7
	goto w
x:
	C = l
	goto y
c:
	aw = m.G1
	Fn191(m, aw+208156, 34, aw+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	bc = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+ay<<3+-4)))
	p = bd
	goto E
F:
	D = p
	goto G
d:
	aK = m.G1
	Fn191(m, aK+208156, 34, aK+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3325(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bg, h, bh, Q, R, bi, bj, d, bk, b, bl, z, i, j, bm, S int32
	var bn, A, T, U, V, W, X, Y, Z, aa, k, l, bo, ab, bp, B int32
	var ac, ad, ae, af, ag, ah, ai, aj, bq, L, e, br, C, n, o, bs int32
	var ak, bt, D, al, am, an, ao, ap, aq, ar, as, p, q, bu, at, bv int32
	var E, au, av, aw, ax, ay, az, aA, aB, bw, N, aC, bx, aD, aE, by int32
	var bz, f, bA, c, bB, F, r, s, bC, aF, bD, G, aG, aH, aI, aJ int32
	var aK, aL, aM, aN, t, u, bE, aO, bF, H, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, bG, O, g, bH, I, v, w, bI, aX, bJ, J, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, x, y, bK, a6, bL, K, a7, a8, a9, ba, bb int32
	var bc, bd, be, bM, P, bf int32
	bg = m.G0
	h = bg - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if bh != 1 {
	} else {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		R = *(*int32)(unsafe.Add(a, uint32(Q)))
		*(*int32)(unsafe.Add(a, uint32(Q))) = R + -1
		if R != 1 {
		} else {
			bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			bj = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			Fn1414(m, bi, bj)
			a = m.M
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	Fn3176(m, h+8)
	a = m.M
	d = l0 + 48
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+640))
	b = *(*int32)(unsafe.Add(a, uint32(bk)+336))
	bl = m.G0
	z = bl - 16
	m.G0 = z
	if b <= -1 {
		bq = m.G2
		L = m.G1
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = base.I64_extend_i32_u(bq+39)<<32 | base.I64_extend_i32_u(L+206964)
		Fn217(m, L+2171, z+8, L+531320)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(d)+24)) = 0
		i = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if uint32(b) <= uint32(i) {
			aa = b
		} else {
			j = b - i
			bm = *(*int32)(unsafe.Add(a, uint32(d)))
			if uint32(j) <= uint32(bm-i) {
				A = i
			} else {
				S = 4
				Fn3153(m, d, i, j, S, S)
				a = m.M
				bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
				A = bn
			}
			T = *(*int32)(unsafe.Add(a, uint32(d)+4))
			U = 2
			V = T + A<<(uint(U)%32)
			if uint32(j) < uint32(U) {
				Y = A
				Z = V
			} else {
				W = j<<2 + -4
				if W == 0 {
				} else {
					base.MemoryFill(m, V, int32(0), W)
				}
				X = A + j
				Y = X + -1
				Z = T + X<<2 + -4
			}
			*(*int32)(unsafe.Add(a, uint32(Z))) = 0
			aa = Y + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
		k = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if uint32(b) <= uint32(k) {
			aj = b
		} else {
			l = b - k
			bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
			if uint32(l) <= uint32(bo-k) {
				B = k
			} else {
				ab = 4
				Fn3153(m, l0+60, k, l, ab, ab)
				a = m.M
				bp = *(*int32)(unsafe.Add(a, uint32(d)+20))
				B = bp
			}
			ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
			ad = 2
			ae = ac + B<<(uint(ad)%32)
			if uint32(l) < uint32(ad) {
				ah = ae
				ai = B
			} else {
				af = l<<2 + -4
				if af == 0 {
				} else {
					base.MemoryFill(m, ae, int32(0), af)
				}
				ag = B + l
				ah = ac + ag<<2 + -4
				ai = ag + -1
			}
			*(*int32)(unsafe.Add(a, uint32(ah))) = 0
			aj = ai + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = aj
		m.G0 = z + 16
		e = l0 + 76
		br = m.G0
		C = br - 16
		m.G0 = C
		if b <= -1 {
			bw = m.G2
			N = m.G1
			*(*int64)(unsafe.Add(a, uint32(C)+8)) = base.I64_extend_i32_u(bw+39)<<32 | base.I64_extend_i32_u(N+206964)
			Fn217(m, N+2171, C+8, N+531320)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+24)) = 0
			n = *(*int32)(unsafe.Add(a, uint32(e)+8))
			if uint32(b) <= uint32(n) {
				as = b
			} else {
				o = b - n
				bs = *(*int32)(unsafe.Add(a, uint32(e)))
				if uint32(o) <= uint32(bs-n) {
					D = n
				} else {
					ak = 4
					Fn3153(m, e, n, o, ak, ak)
					a = m.M
					bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
					D = bt
				}
				al = *(*int32)(unsafe.Add(a, uint32(e)+4))
				am = 2
				an = al + D<<(uint(am)%32)
				if uint32(o) < uint32(am) {
					aq = D
					ar = an
				} else {
					ao = o<<2 + -4
					if ao == 0 {
					} else {
						base.MemoryFill(m, an, int32(0), ao)
					}
					ap = D + o
					aq = ap + -1
					ar = al + ap<<2 + -4
				}
				*(*int32)(unsafe.Add(a, uint32(ar))) = 0
				as = aq + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+8)) = as
			p = *(*int32)(unsafe.Add(a, uint32(e)+20))
			if uint32(b) <= uint32(p) {
				aB = b
			} else {
				q = b - p
				bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
				if uint32(q) <= uint32(bu-p) {
					E = p
				} else {
					at = 4
					Fn3153(m, l0+88, p, q, at, at)
					a = m.M
					bv = *(*int32)(unsafe.Add(a, uint32(e)+20))
					E = bv
				}
				au = *(*int32)(unsafe.Add(a, uint32(e)+16))
				av = 2
				aw = au + E<<(uint(av)%32)
				if uint32(q) < uint32(av) {
					az = aw
					aA = E
				} else {
					ax = q<<2 + -4
					if ax == 0 {
					} else {
						base.MemoryFill(m, aw, int32(0), ax)
					}
					ay = E + q
					az = au + ay<<2 + -4
					aA = ay + -1
				}
				*(*int32)(unsafe.Add(a, uint32(az))) = 0
				aB = aA + 1
			}
			*(*int32)(unsafe.Add(a, uint32(e)+20)) = aB
			m.G0 = C + 16
			aC = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aC
			*(*int32)(unsafe.Add(a, uint32(l0)+108)) = aC
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0 + 192
			*(*int32)(unsafe.Add(a, uint32(h)+8)) = l1 + 656
			bx = *(*int32)(unsafe.Add(a, uint32(l0)+224))
			if bx != 1 {
			} else {
				aD = *(*int32)(unsafe.Add(a, uint32(l0)+232))
				aE = *(*int32)(unsafe.Add(a, uint32(aD)))
				*(*int32)(unsafe.Add(a, uint32(aD))) = aE + -1
				if aE != 1 {
				} else {
					by = *(*int32)(unsafe.Add(a, uint32(l0)+232))
					bz = *(*int32)(unsafe.Add(a, uint32(l0)+236))
					Fn1414(m, by, bz)
					a = m.M
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
			Fn3176(m, h+8)
			a = m.M
			f = l0 + 240
			bA = *(*int32)(unsafe.Add(a, uint32(l1)+1296))
			c = *(*int32)(unsafe.Add(a, uint32(bA)+336))
			bB = m.G0
			F = bB - 16
			m.G0 = F
			if c <= -1 {
				bG = m.G2
				O = m.G1
				*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(bG+39)<<32 | base.I64_extend_i32_u(O+206964)
				Fn217(m, O+2171, F+8, O+531320)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
				r = *(*int32)(unsafe.Add(a, uint32(f)+8))
				if uint32(c) <= uint32(r) {
					aN = c
				} else {
					s = c - r
					bC = *(*int32)(unsafe.Add(a, uint32(f)))
					if uint32(s) <= uint32(bC-r) {
						G = r
					} else {
						aF = 4
						Fn3153(m, f, r, s, aF, aF)
						a = m.M
						bD = *(*int32)(unsafe.Add(a, uint32(f)+8))
						G = bD
					}
					aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
					aH = 2
					aI = aG + G<<(uint(aH)%32)
					if uint32(s) < uint32(aH) {
						aL = G
						aM = aI
					} else {
						aJ = s<<2 + -4
						if aJ == 0 {
						} else {
							base.MemoryFill(m, aI, int32(0), aJ)
						}
						aK = G + s
						aL = aK + -1
						aM = aG + aK<<2 + -4
					}
					*(*int32)(unsafe.Add(a, uint32(aM))) = 0
					aN = aL + 1
				}
				*(*int32)(unsafe.Add(a, uint32(f)+8)) = aN
				t = *(*int32)(unsafe.Add(a, uint32(f)+20))
				if uint32(c) <= uint32(t) {
					aW = c
				} else {
					u = c - t
					bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
					if uint32(u) <= uint32(bE-t) {
						H = t
					} else {
						aO = 4
						Fn3153(m, l0+252, t, u, aO, aO)
						a = m.M
						bF = *(*int32)(unsafe.Add(a, uint32(f)+20))
						H = bF
					}
					aP = *(*int32)(unsafe.Add(a, uint32(f)+16))
					aQ = 2
					aR = aP + H<<(uint(aQ)%32)
					if uint32(u) < uint32(aQ) {
						aU = aR
						aV = H
					} else {
						aS = u<<2 + -4
						if aS == 0 {
						} else {
							base.MemoryFill(m, aR, int32(0), aS)
						}
						aT = H + u
						aU = aP + aT<<2 + -4
						aV = aT + -1
					}
					*(*int32)(unsafe.Add(a, uint32(aU))) = 0
					aW = aV + 1
				}
				*(*int32)(unsafe.Add(a, uint32(f)+20)) = aW
				m.G0 = F + 16
				g = l0 + 268
				bH = m.G0
				I = bH - 16
				m.G0 = I
				if c <= -1 {
					bM = m.G2
					P = m.G1
					*(*int64)(unsafe.Add(a, uint32(I)+8)) = base.I64_extend_i32_u(bM+39)<<32 | base.I64_extend_i32_u(P+206964)
					Fn217(m, P+2171, I+8, P+531320)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(g)+24)) = 0
					v = *(*int32)(unsafe.Add(a, uint32(g)+8))
					if uint32(c) <= uint32(v) {
						a5 = c
					} else {
						w = c - v
						bI = *(*int32)(unsafe.Add(a, uint32(g)))
						if uint32(w) <= uint32(bI-v) {
							J = v
						} else {
							aX = 4
							Fn3153(m, g, v, w, aX, aX)
							a = m.M
							bJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
							J = bJ
						}
						aY = *(*int32)(unsafe.Add(a, uint32(g)+4))
						aZ = 2
						a0 = aY + J<<(uint(aZ)%32)
						if uint32(w) < uint32(aZ) {
							a3 = J
							a4 = a0
						} else {
							a1 = w<<2 + -4
							if a1 == 0 {
							} else {
								base.MemoryFill(m, a0, int32(0), a1)
							}
							a2 = J + w
							a3 = a2 + -1
							a4 = aY + a2<<2 + -4
						}
						*(*int32)(unsafe.Add(a, uint32(a4))) = 0
						a5 = a3 + 1
					}
					*(*int32)(unsafe.Add(a, uint32(g)+8)) = a5
					x = *(*int32)(unsafe.Add(a, uint32(g)+20))
					if uint32(c) <= uint32(x) {
						be = c
					} else {
						y = c - x
						bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
						if uint32(y) <= uint32(bK-x) {
							K = x
						} else {
							a6 = 4
							Fn3153(m, l0+280, x, y, a6, a6)
							a = m.M
							bL = *(*int32)(unsafe.Add(a, uint32(g)+20))
							K = bL
						}
						a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
						a8 = 2
						a9 = a7 + K<<(uint(a8)%32)
						if uint32(y) < uint32(a8) {
							bc = a9
							bd = K
						} else {
							ba = y<<2 + -4
							if ba == 0 {
							} else {
								base.MemoryFill(m, a9, int32(0), ba)
							}
							bb = K + y
							bc = a7 + bb<<2 + -4
							bd = bb + -1
						}
						*(*int32)(unsafe.Add(a, uint32(bc))) = 0
						be = bd + 1
					}
					*(*int32)(unsafe.Add(a, uint32(g)+20)) = be
					m.G0 = I + 16
					bf = 0
					*(*int32)(unsafe.Add(a, uint32(l0)+368)) = bf
					*(*int32)(unsafe.Add(a, uint32(l0)+300)) = bf
					m.G0 = h + 16
					return
				}
			}
		}
	}
}
func Fn3343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, ak, l, f, g, al, y, am, n, z, A, B, C, D, E, F int32
	var G, h, i, an, H, ao, o, I, J, K, L, N, O, P, Q, ap int32
	var s, R, S, aq, ar, j, as, T, t, U, p, k, d, at, q, V int32
	var au, c, u, W, v, X, av, Y, w, x, aw, ax, ay, az, aA, r int32
	var Z, aa, ab, ac, ad, ae, af, ag, ah, aB, e, aC, ai, aD int32
	var aE, aj int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	ak = m.G0
	l = ak - 16
	m.G0 = l
	if b <= -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(b) <= uint32(f) {
		G = b
		goto e
	}
	g = b - f
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) <= uint32(al-f) {
		n = f
		goto f
	}
	y = 4
	Fn3153(m, l0, f, g, y, y)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = am
f:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = 2
	B = z + n<<(uint(A)%32)
	if uint32(g) < uint32(A) {
		E = n
		F = B
		goto g
	}
	C = g<<2 + -4
	if C == 0 {
		goto h
	}
	base.MemoryFill(m, B, int32(0), C)
h:
	D = n + g
	E = D + -1
	F = z + D<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	G = E + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(b) <= uint32(h) {
		Q = b
		goto i
	}
	i = b - h
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(i) <= uint32(an-h) {
		o = h
		goto j
	}
	H = 4
	Fn3153(m, l0+12, h, i, H, H)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	o = ao
j:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	J = 2
	K = I + o<<(uint(J)%32)
	if uint32(i) < uint32(J) {
		O = K
		P = o
		goto k
	}
	L = i<<2 + -4
	if L == 0 {
		goto l
	}
	base.MemoryFill(m, K, int32(0), L)
l:
	N = o + i
	O = I + N<<2 + -4
	P = N + -1
k:
	*(*int32)(unsafe.Add(a, uint32(O))) = 0
	Q = P + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Q
	m.G0 = l + 16
	R = *(*int32)(unsafe.Add(a, uint32(l1)+324))
	S = *(*int32)(unsafe.Add(a, uint32(R)+16))
	if S != 0 {
		goto m
	}
	j = 0
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	as = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	T = as << 1
	if uint32(T) < uint32(j) {
		goto o
	}
	t = T
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = t
	aE = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+336)))
	aj = aE * base.I64_extend_i32_u(j)
	if base.I32_wrap_i64(int64(uint64(aj)>>32)) != 0 {
		goto a
	}
	U = base.I32_wrap_i64(aj)
	p = U + t
	if uint32(p) < uint32(U) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(p) <= uint32(k) {
		ag = p
		goto b
	}
	d = p - k
	at = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(d) <= uint32(at-k) {
		r = k
		goto c
	}
	q = l0 + 28
	V = 4
	au = m.G0
	c = au - 16
	m.G0 = c
	u = d + k
	if uint32(d) <= uint32(u) {
		goto q
	}
	W = 0
	Fn257(m, W, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	ap = m.G2
	s = m.G1
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(ap+39)<<32 | base.I64_extend_i32_u(s+206964)
	Fn217(m, s+2171, l+8, s+531320)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aq = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+S<<3+-4)))
	j = ar
	goto n
o:
	t = j
	goto p
a:
	ah = m.G1
	aB = m.G0
	e = aB - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(e))) = ah + 208156
	aC = m.G2
	ai = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(aC+ai)<<32 | base.I64_extend_i32_u(e)
	aD = m.G1
	Fn217(m, aD+3861, e+ai, ah+531176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ag
	return
c:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aa = 2
	ab = Z + r<<(uint(aa)%32)
	if uint32(d) < uint32(aa) {
		ae = r
		af = ab
		goto r
	}
	ac = d<<2 + -4
	if ac == 0 {
		goto s
	}
	base.MemoryFill(m, ab, int32(0), ac)
s:
	ad = r + d
	ae = ad + -1
	af = Z + ad<<2 + -4
r:
	*(*int32)(unsafe.Add(a, uint32(af))) = 0
	ag = ae + 1
	goto b
t:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	r = aA
	goto c
q:
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	av = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Y = X << 1
	if uint32(u) < uint32(Y) {
		goto u
	}
	w = u
v:
	if uint32(w) < uint32(v) {
		goto w
	}
	x = w
x:
	Fn3157(m, c+v, X, av, x, V, V)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aw != 1 {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ax, ay)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	w = Y
	goto v
w:
	x = v
	goto x
y:
	az = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = x
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = az
	m.G0 = c + 16
	goto t
}
func Fn3373(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 96
	a = h - e
	m.G0 = a
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = c + 533980
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = c + 533964
	d = c + 533932
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 533140
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 533948
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 533452
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 533700
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 72
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l0 + 93
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 64
	f = 92
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 91
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + 90
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 89
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 48
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + 88
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = l0 + 80
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + f
	g = 11
	i = Fn945(m, l1, c+209541, 6, c+533996, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn3385(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var l, a, d, c, e, f, n, o, p, q, g, r, s, t, u, h int32
	var i, j, k int64
	l = m.G0
	a = l - 32
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+4)))
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+5)))
	if c == e {
		*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		g = m.G2
		k = 32
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(g+39)<<(uint(k)%64) | base.I64_extend_i32_u(a+4)
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(g+370)<<(uint(k)%64) | base.I64_extend_i32_u(a+3)
		r = m.G1
		s = *(*int32)(unsafe.Add(b, uint32(l1)))
		t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		u = Fn421(m, s, t, r+2287, a+8)
		b = m.M
		h = u
	} else {
		*(*uint8)(unsafe.Add(b, uint32(a)+2)) = uint8(c)
		*(*uint8)(unsafe.Add(b, uint32(a)+3)) = uint8(e)
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
		f = m.G2
		i = 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = base.I64_extend_i32_u(f+39)<<(uint(i)%64) | base.I64_extend_i32_u(a+4)
		j = base.I64_extend_i32_u(f+370) << (uint(i) % 64)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = j | base.I64_extend_i32_u(a+3)
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = j | base.I64_extend_i32_u(a+2)
		n = m.G1
		o = *(*int32)(unsafe.Add(b, uint32(l1)))
		p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		q = Fn421(m, o, p, n+2284, a+8)
		b = m.M
		h = q
	}
	m.G0 = a + 32
	return h
}
func Fn3390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, i, d, j, e, n, o, f, p, q, r, s, t int32
	var g, u, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+209858, 3)
	a = m.M
	if n != 0 {
		c = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75101, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn3391(m, h, l1)
	a = m.M
	if r == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209096, 1)
	a = m.M
	c = z
	goto a
c:
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75102, 2)
	a = m.M
	if t != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 521756
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn3391(m, h, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn838(m, b, w+75099, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, h, d, i, e, l, n, f, o, p, q, r, s, g int32
	var t, u, v, w, x, y, c int32
	var z int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, k+210548, 7)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	f = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75101, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn3399(m, l0, l1)
	a = m.M
	if q == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+209096, 1)
	a = m.M
	c = y
	goto a
c:
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75102, 2)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	u = Fn3399(m, l0, b+16)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = m.G1
	w = Fn838(m, b, v+75099, 2)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3400(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, i, d, f, e, l, n, g, o, p, q, r, s, h int32
	var t, u, v, w, x, y, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, k+210555, 13)
	a = m.M
	if l != 0 {
		c = i
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	g = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75101, g)
	a = m.M
	if p != 0 {
		c = g
		goto a
	}
	q = Fn3401(m, l0, d, f)
	a = m.M
	if q == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+209096, 1)
	a = m.M
	c = y
	goto a
c:
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75102, 2)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	u = Fn3401(m, l0, b, t+521756)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = m.G1
	w = Fn838(m, b, v+75099, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, f, b, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	f = 16
	b = n - f
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+209541, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 8
	h = m.G2
	s = Fn302(m, b+g, e+209131, 3, l0+g, h+386)
	a = m.M
	t = Fn302(m, s, e+209547, f, b+4, h+243)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3416(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, b, e, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+209541, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+209861, 10, l0+f, g+388)
	a = m.M
	s = Fn302(m, r, e+209131, 3, b+4, g+389)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, n, f, o, p, q, g, h, r, c int32
	var s int32
	var t, u, v int64
	i = m.G0
	b = i - 32
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if j == 1 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if t^2|u == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if k == 2 {
		goto c
	}
	Fn3332(m, b+4, l1, l2+216, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 2 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(l) {
		goto e
	}
	m.Env.Free(m, d)
	a = m.M
b:
	Fn3334(m, l0, l1, l2, l3)
	a = m.M
f:
	m.G0 = b + 32
	return
e:
	q = m.G2
	g = 20
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(q+369)<<32 | base.I64_extend_i32_u(b+g)
	h = m.G1
	r = m.G0
	c = r - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 3000
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h + 533916
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G1
	p = m.G1
	Fn296(m, p+76155, 43, o+531080)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = m.G1
	Fn217(m, f+211140, 81, f+528792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn3461(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, h, d, i, e, l, n, f, o, p, q, r, s, g int32
	var t, u, v, w, x, y, c int32
	var z int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, k+208645, 10)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	f = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75101, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn3462(m, l0, l1)
	a = m.M
	if q == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+209096, 1)
	a = m.M
	c = y
	goto a
c:
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75102, 2)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	u = Fn3462(m, l0, b+16)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = m.G1
	w = Fn838(m, b, v+75099, 2)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, h, d, i, e, l, n, f, o, p, q, r, s, g int32
	var t, u, v, w, x, y, c int32
	var z int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	l = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, k+208964, 7)
	a = m.M
	if l != 0 {
		c = h
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if n&128 != 0 {
		goto c
	}
	f = 1
	o = m.G1
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+75101, f)
	a = m.M
	if p != 0 {
		c = f
		goto a
	}
	q = Fn3464(m, l0, l1)
	a = m.M
	if q == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+209096, 1)
	a = m.M
	c = y
	goto a
c:
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75102, 2)
	a = m.M
	if s != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t + 521756
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	u = Fn3464(m, l0, b+16)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = m.G1
	w = Fn838(m, b, v+75099, 2)
	a = m.M
	if w != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, b, q, f, r, s, g, h, i, j, t, d, u, v, e, w int32
	var c, k, l, x int32
	var n, o int64
	p = m.G0
	b = p - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	Fn2633(m, b+28, l1+48, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if f == 2 {
		goto b
	}
	if f != 1 {
		g = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+32))
	s = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v
	e = m.G1
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 34
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 209727
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527244
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 44
	k = m.G2
	o = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(o)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(o)%64) | base.I64_extend_i32_u(c)
	x = m.G1
	Fn217(m, x+3518, c+16, e+533484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l3
	h = m.G2
	i = 32
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(h+i)<<(uint(n)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+358)<<(uint(n)%64) | base.I64_extend_i32_u(b+28)
	j = m.G1
	t = m.G0
	d = t - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 1606
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = j + 526620
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3511(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 80
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = c + 533828
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = c + 533812
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 533796
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = d + 1380
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 533780
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 1352
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 533764
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 1328
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 533748
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 1704
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 533580
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 1700
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 533732
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 1312
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 533716
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d + 1696
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = d + 1708
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	f = 4
	g = 9
	i = Fn945(m, l1, c+209915, f, c+533844, g, a+f, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, e, f, g, t, u, v, h, w, i, j, k, x, y, l int32
	var z, n, o, p, q, A, c, B, r, C, d, D int32
	s = m.G0
	b = s - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(e) {
		goto b
	}
	g = l1 + 4
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3459(m, b+4, g, u, v, e, f)
	a = m.M
	h = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w == h {
		k = h
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(j) < uint32(i) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	k = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
a:
	m.G0 = b + 16
	return
f:
	r = m.G1
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 206488
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r + 527360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = m.G1
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 206488
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + 527360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3458(m, b+4, g, x, y, e, f)
	a = m.M
	l = 0
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == l {
		p = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) < uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	p = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	goto a
}
func Fn3602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, f, g, h, v, w, x, y, i, j, k, z, c, A, B int32
	var C, D, l, n, o, E, d, F, p, q, r, s, t, e int32
	u = m.G0
	b = u - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(g) < uint32(f) {
		e = 0
		goto a
	}
	h = l1 + 4
	v = *(*int32)(unsafe.Add(a, uint32(l3)))
	if v == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3459(m, b+4, h, w, x, f, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(i) <= uint32(j) {
		p = j
		q = i
		goto b
	}
	k = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 206488
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k + 527360
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2771(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
b:
	r = 1
	if l5 == 0 {
		e = r
		goto a
	}
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = q + s
	if l5 == s {
		e = r
		goto a
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = p + t
	e = t
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3458(m, b+4, h, B, C, f, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if D != 0 {
		goto e
	}
	e = 0
	goto a
d:
	e = 0
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(l) <= uint32(n) {
		p = n
		q = l
		goto b
	}
	o = m.G1
	E = m.G0
	d = E - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o + 206488
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = o + 527360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+209666, 21)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 8
	h = m.G2
	s = Fn302(m, b+g, e+209619, 9, l0, h+404)
	a = m.M
	t = Fn302(m, s, e+209687, g, b+f, h+112)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, f, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 256
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 3
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+209792, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+209131, f, l0, g+412)
	a = m.M
	s = Fn302(m, r, e+209795, 10, b+4, g+406)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, h, e, c, g, o, y, z, A, i, B, C, p, D, j, E int32
	var b, F, G, H, I, J, K, L, N, q, O, r, P, s, Q, f int32
	var R, l, n, S, d, t, T int32
	var k, u, v, w int64
	x = m.G0
	h = x - 16
	m.G0 = h
	e = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(e) < uint32(c) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	if y == 0 {
		goto c
	}
	if uint32(g) <= uint32(c) {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(o+c))))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	if A != 0 {
		goto b
	}
a:
	m.G0 = h + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	l = m.G1
	n = 8
	S = m.G0
	d = S - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 208329
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 531992
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h + n
	t = m.G2
	w = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(t+28)<<(uint(w)%64) | base.I64_extend_i32_u(d+n)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(t+n)<<(uint(w)%64) | base.I64_extend_i32_u(d)
	T = m.G1
	Fn217(m, T+3518, d+16, l+532008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = m.G1
	Q = m.G0
	f = Q - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s + 206488
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(R)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s + 527360
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2771(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if N == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if O != 0 {
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = P + r
	goto a
c:
	if uint32(g) < uint32(e) {
		goto f
	}
	if e == c {
		goto a
	}
	i = 0
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o+c+i))))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	if C != 0 {
		goto h
	}
	p = i + 1
	if e-c != p {
		i = p
		goto g
	}
	goto a
h:
	if i+c == -1 {
		goto e
	}
	goto b
f:
	D = m.G1
	j = D + 533548
	E = m.G0
	b = E - 32
	m.G0 = b
	if uint32(g) < uint32(c) {
		goto i
	}
	if uint32(g) < uint32(e) {
		goto j
	}
	F = m.G2
	k = base.I64_extend_i32_u(F+32) << 32
	if uint32(c) <= uint32(e) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	G = m.G1
	Fn217(m, G+1206, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	L = m.G1
	Fn217(m, L+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	J = m.G2
	v = base.I64_extend_i32_u(J+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1881, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	H = m.G2
	u = base.I64_extend_i32_u(H+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u | base.I64_extend_i32_u(b+8)
	I = m.G1
	Fn217(m, I+1824, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3625(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, f, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 400
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 3
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+209792, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	r = Fn302(m, b+8, e+209131, f, l0, g+413)
	a = m.M
	s = Fn302(m, r, e+209795, 10, b+4, g+406)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, g, f, B, h, C, i, D, b, E, k, F, G, l, n int32
	var o, H, j, p, I, q, r, s, J, K, t, L, u, v, w, x int32
	var N, d, O, y, P, e, Q int32
	var z int64
	A = m.G0
	c = A - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(g) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)))
	if B == 0 {
		goto d
	}
	h = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(i) < uint32(f) {
		goto a
	}
	if uint32(f+1) < uint32(g) {
		goto a
	}
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn2633(m, b+28, l1+48, b+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 2 {
		goto e
	}
	if k != 1 {
		l = 0
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = F
	l = 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	m.G0 = b + 48
	p = 0
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == p {
		s = p
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(r) < uint32(q) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	s = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
b:
	m.G0 = c + 16
	return
i:
	y = m.G1
	P = m.G0
	e = P - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y + 206488
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = y + 527360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	x = m.G1
	N = m.G0
	d = N - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x + 206488
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = x + 527360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3475(m, c+4, l1, J, K, g, f)
	a = m.M
	t = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L == t {
		w = t
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(v) < uint32(u) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	w = 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	goto b
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	j = m.G1
	Fn223(m, j+209727, 34, b+44, j+527244, j+533484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	n = m.G2
	z = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n+32)<<(uint(z)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+358)<<(uint(z)%64) | base.I64_extend_i32_u(b+28)
	o = m.G1
	Fn217(m, o+1606, b+8, o+526620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var C, c, h, f, D, i, E, j, F, b, G, l, H, I, n, o int32
	var p, J, k, K, q, r, s, L, d, N, O, P, Q, t, u, v int32
	var R, e, S, w, x, y, z, A, g int32
	var B int64
	C = m.G0
	c = C - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(h) {
		g = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	if D == 0 {
		goto d
	}
	i = c + 4
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if uint32(j) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(h) {
		goto b
	}
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2633(m, b+28, l1+48, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 2 {
		goto e
	}
	if l != 1 {
		n = 0
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	I = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	m.G0 = b + 48
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(q) <= uint32(r) {
		w = r
		x = q
		goto c
	}
	s = m.G1
	L = m.G0
	d = L - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 206488
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 527360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
c:
	y = 1
	if l5 == 0 {
		g = y
		goto a
	}
	z = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = x + z
	if l5 == z {
		g = y
		goto a
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = w + A
	g = A
	goto a
d:
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3475(m, c+4, l1, O, P, h, f)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Q != 0 {
		goto h
	}
	g = 0
	goto a
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J
	k = m.G1
	Fn223(m, k+209727, 34, b+44, k+527244, k+533484)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	o = m.G2
	B = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(o+32)<<(uint(B)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(o+358)<<(uint(B)%64) | base.I64_extend_i32_u(b+28)
	p = m.G1
	Fn217(m, p+1606, b+8, p+526620)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = 0
	goto a
h:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(t) <= uint32(u) {
		w = u
		x = t
		goto c
	}
	v = m.G1
	R = m.G0
	e = R - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v + 206488
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = v + 527360
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2771(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, o, f, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 3
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+209792, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 4
	h = m.G2
	s = Fn302(m, b+8, e+209131, f, l0+g, h+414)
	a = m.M
	t = Fn302(m, s, e+209795, 10, b+g, h+406)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, d, f, p, q, r, s, e, t, u, g, h, v, w, i int32
	var x, j, k, l, n, y, b, z int32
	o = m.G0
	c = o - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(d) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p == 0 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(q) <= uint32(d) {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s+d))))
	if r == e {
		goto c
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if t&255 == e {
		goto c
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if u&255 != e {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + g
a:
	m.G0 = c + 16
	return
f:
	n = m.G1
	y = m.G0
	b = y - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 206488
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + 527360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
e:
	h = 4
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3495(m, c+h, l1+h, v, w, d, f)
	a = m.M
	i = 0
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == i {
		l = i
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(k) < uint32(j) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	l = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn3654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, d, e, h, r, s, t, u, f, v, w, i, x, y, z, j int32
	var k, l, A, b, B, n, o, g, p, c int32
	q = m.G0
	d = q - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(e) {
		c = 0
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(s) <= uint32(e) {
		c = 0
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	if t == f {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if v&255 == f {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if w&255 != f {
		c = 0
		goto a
	}
b:
	n = e + 1
	o = e
d:
	if l5 != 0 {
		goto e
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = d + 16
	return
c:
	i = 4
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn3495(m, d+i, l1+i, x, y, e, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		c = 0
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(j) <= uint32(k) {
		n = k
		o = j
		goto d
	}
	l = m.G1
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 206488
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l + 527360
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2771(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = o + g
	if l5 == g {
		c = g
		goto a
	}
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = n + p
	c = p
	goto a
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, c, e, h, r, s, t, u, f, v, w, i, x, y, z, A int32
	var B, C, j, D, k, E, l, F, d, G, g, H, b, n, o, I int32
	var p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(h) < uint32(e) {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(s) <= uint32(e) {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(u+e))))
	if t == f {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if v&255 == f {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if w&255 == f {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	g = m.G1
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 208329
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 531992
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 4
	n = m.G2
	p = 32
	o = 8
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n+28)<<(uint(p)%64) | base.I64_extend_i32_u(b+o)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n+o)<<(uint(p)%64) | base.I64_extend_i32_u(b)
	I = m.G1
	Fn217(m, I+3518, b+16, g+532008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	l = m.G1
	F = m.G0
	d = F - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + 206488
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l + 527360
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2771(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if C == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if D != 0 {
		goto a
	}
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(k)
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = E + k
	goto a
c:
	i = 4
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3495(m, c+i, l0+i, x, y, e, h)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if z == 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) < uint32(A) {
		goto e
	}
	goto b
	goto b
}
func Fn3664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, e, o, f, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 3
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+209792, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 4
	h = m.G2
	s = Fn302(m, b+8, e+209131, f, l0+g, h+415)
	a = m.M
	t = Fn302(m, s, e+209795, 10, b+g, h+406)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, c, e, k, b, q, f, l, r, s, t, u, d, g, n, h int32
	var i, j int32
	var o int64
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	k = 4
	o = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(o)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(o)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = m.Env.Posix_memalign(m, c+12, int32(4), b)
	a = m.M
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	l = l5 * l1
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, f, l2, l)
h:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	n = 0
i:
	h = b
	i = n
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	n = e
	goto i
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto j
	}
	g = l4
	goto d
g:
	r = m.Env.Realloc(m, l2, b)
	a = m.M
	d = r
	goto b
j:
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	s = m.Env.Posix_memalign(m, c+8, int32(4), b)
	a = m.M
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t
	goto b
k:
	u = m.Env.Malloc(m, b)
	a = m.M
	d = u
	goto b
}
func Fn3722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 12
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+461739, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 6
	h = m.G2
	s = Fn302(m, b+8, e+461750, g, f, h+418)
	a = m.M
	t = Fn302(m, s, e+461756, g, b+4, h+89)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, f, o, p, q, r, s, g, t, u, v, h int32
	var i, j, c, w, x, y, z, A, B, C, D, E, F, G, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 15
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+462078, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+9)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	s = m.G2
	g = s + 419
	t = Fn302(m, b+4, e+212068, 5, b+14, g)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(u)
	v = Fn302(m, t, e+212073, 3, b+f, g)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(v)))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if w&128 != 0 {
				C = m.G1
				D = *(*int32)(unsafe.Add(a, uint32(c)))
				E = *(*int32)(unsafe.Add(a, uint32(c)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+208578, 1)
				a = m.M
				d = G
			} else {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+75274, 2)
				a = m.M
				d = B
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, p, q, r, g, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 12
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+461739, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 6
	h = m.G2
	s = Fn302(m, b+8, e+461750, g, f, h+420)
	a = m.M
	t = Fn302(m, s, e+461756, g, b+4, h+89)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3763(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, n, o, p, q, f, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, C, D, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	e = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, e+461464, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 5
	g = m.G2
	r = Fn302(m, b+8, e+461477, f, l0, g+425)
	a = m.M
	s = Fn302(m, r, e+461482, f, b+4, g+426)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				z = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(c)))
				B = *(*int32)(unsafe.Add(a, uint32(c)+4))
				C = *(*int32)(unsafe.Add(a, uint32(B)+12))
				D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208578, 1)
				a = m.M
				d = D
			} else {
				u = m.G1
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75274, 2)
				a = m.M
				d = y
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, g, e, p, h, q, r, s, i, t, u, j, k int32
	var l, c, v, w, x, y, z, A, B, C, D, E, F, d int32
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + g
	e = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 9
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, e+473887, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = m.G2
	t = Fn302(m, b+8, e+473896, 11, f, i+39)
	a = m.M
	u = Fn302(m, t, e+473907, h, b+g, i+427)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		d = l
	} else {
		if k&1 != 0 {
			d = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208578, 1)
				a = m.M
				d = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75274, 2)
				a = m.M
				d = A
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3786(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, z, s, d, e, A, f, h, B, b, C, k, i, D, t, n int32
	var E, u, F, v, G, g, H, w, o, c, I, l, j, J, x, p int32
	var K, y, L, q, N int32
	r = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(z)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s == d {
		q = r
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = m.G0
	f = A - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(B)+80))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	if b == 0 {
		goto b
	}
	if uint32(b) < uint32(h) {
		goto g
	}
	if b == h {
		goto b
	}
h:
	H = m.G1
	Fn258(m, e, h, b, h, H+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	N = m.G1
	Fn2784(m, e, d, c, d, N+535132)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return q
c:
	c = o + s
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(d) {
		goto i
	}
	if c == d {
		goto d
	}
	goto f
j:
	if 2048 <= uint32(g) {
		goto k
	}
	o = 2
	goto c
l:
	if 128 <= uint32(g) {
		goto j
	}
	o = 1
	goto c
b:
	if b == h {
		goto m
	}
	k = e + b
	i = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	if i <= -1 {
		goto n
	}
	g = i & 255
e:
	m.G0 = f + 16
	goto l
g:
	C = int32(*(*int8)(unsafe.Add(a, uint32(e+b))))
	if C < -64 {
		goto h
	}
	goto b
o:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3)))
	g = u<<6 | G&63 | n<<18&1835008
	goto e
m:
	F = m.G2
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(F+32)<<32 | base.I64_extend_i32_u(f+4)
	v = m.G1
	Fn217(m, v+1099, f+8, v+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	t = D & 63
	n = i & 31
	if !(4294967263 < uint32(i)) {
		g = n<<6 | t
		goto e
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	u = t<<6 | E&63
	if 4294967280 <= uint32(i) {
		goto o
	}
	g = u | n<<12
	goto e
k:
	if uint32(g) < 65536 {
		goto p
	}
	w = 4
q:
	o = w
	goto c
p:
	w = 3
	goto q
d:
	if c == d {
		q = r
		goto a
	}
	l = e + c
	j = int32(*(*int8)(unsafe.Add(a, uint32(l))))
	if j <= -1 {
		goto r
	}
	return j & 255
i:
	I = int32(*(*int8)(unsafe.Add(a, uint32(e+c))))
	if I < -64 {
		goto f
	}
	goto d
r:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	x = J & 63
	p = j & 31
	if !(4294967263 < uint32(j)) {
		return p<<6 | x
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	y = x<<6 | K&63
	if !(4294967280 <= uint32(j)) {
		return y | p<<12
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l)+3)))
	q = y<<6 | L&63 | p<<18&1835008
	goto a
}
func Fn3796(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aq, g, o, F, ar, c, as, x, p, at, S, G, au, T, av, U int32
	var aw, y, ax, z, b, ay, h, q, H, az, A, r, aA, V, I, aB int32
	var W, aC, X, aD, i, aE, Y, B, Z, aa, aF, aG, j, s, J, aH int32
	var d, aI, C, t, aJ, ab, K, aK, ac, aL, ad, aM, u, aN, ae, aO int32
	var aP, k, v, L, aQ, e, aR, D, w, aS, af, N, aT, ag, aU, ah int32
	var aV, E, aW, l, ai, n, aj, O, aX, ak, aY, aZ, al, am, P, an int32
	var Q, f, R, a0, a1, a2, a3, ao, a4, ap, a5, a6, a7, a8 int32
	var a9 int64
	aq = m.G0
	g = aq - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(ar)+80))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	if c == 0 {
		goto b
	}
	if uint32(c) < uint32(o) {
		goto m
	}
	if c == o {
		goto b
	}
n:
	ax = m.G1
	Fn258(m, F, o, c, o, ax+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(z)+80))
	ay = m.G0
	h = ay - 16
	m.G0 = h
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = b
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(q) {
		goto p
	}
	if b == q {
		goto c
	}
q:
	aE = m.G1
	Fn258(m, H, q, b, q, aE+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if y != 92 {
		goto o
	}
	Fn3198(m, l0, l1)
	a = m.M
	return
b:
	if c == o {
		goto s
	}
	x = F + c
	p = int32(*(*int8)(unsafe.Add(a, uint32(x))))
	if p <= -1 {
		goto t
	}
	y = p & 255
d:
	m.G0 = g + 16
	goto r
m:
	as = int32(*(*int8)(unsafe.Add(a, uint32(F+c))))
	if as < -64 {
		goto n
	}
	goto b
u:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x)+3)))
	y = T<<6 | aw&63 | G<<18&1835008
	goto d
s:
	av = m.G2
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(av+32)<<32 | base.I64_extend_i32_u(g+4)
	U = m.G1
	Fn217(m, U+1099, g+8, U+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(x)+1)))
	S = at & 63
	G = p & 31
	if !(4294967263 < uint32(p)) {
		y = G<<6 | S
		goto d
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	T = S<<6 | au&63
	if 4294967280 <= uint32(p) {
		goto u
	}
	y = T | G<<12
	goto d
e:
	Z = B + b
	if uint32(Z) < uint32(B) {
		goto v
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)+88))
	if aa == -1 {
		goto w
	}
	aF = *(*int32)(unsafe.Add(a, uint32(z)+84))
	aG = m.G0
	j = aG - 16
	m.G0 = j
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d
	if d == 0 {
		goto f
	}
	if uint32(d) < uint32(s) {
		goto x
	}
	if d == s {
		goto f
	}
y:
	aN = m.G1
	Fn258(m, J, s, d, s, aN+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	if 2048 <= uint32(i) {
		goto A
	}
	B = 2
	goto e
B:
	if 128 <= uint32(i) {
		goto z
	}
	B = 1
	goto e
c:
	if b == q {
		goto C
	}
	A = H + b
	r = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if r <= -1 {
		goto D
	}
	i = r & 255
g:
	m.G0 = h + 16
	goto B
p:
	az = int32(*(*int8)(unsafe.Add(a, uint32(H+b))))
	if az < -64 {
		goto q
	}
	goto c
E:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	i = W<<6 | aD&63 | I<<18&1835008
	goto g
C:
	aC = m.G2
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(aC+32)<<32 | base.I64_extend_i32_u(h+4)
	X = m.G1
	Fn217(m, X+1099, h+8, X+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	V = aA & 63
	I = r & 31
	if !(4294967263 < uint32(r)) {
		i = I<<6 | V
		goto g
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	W = V<<6 | aB&63
	if 4294967280 <= uint32(r) {
		goto E
	}
	i = W | I<<12
	goto g
A:
	if uint32(i) < 65536 {
		goto F
	}
	Y = 4
G:
	B = Y
	goto e
F:
	Y = 3
	goto G
w:
	a7 = m.G1
	a8 = m.G1
	Fn296(m, a8+76155, 43, a7+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	a5 = m.G1
	a6 = m.G1
	Fn296(m, a6+76155, 43, a5+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	ae = z + 80
	aO = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aO
	a9 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = a9
	aP = m.G0
	k = aP - 16
	m.G0 = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(aQ)+80))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e
	if e == 0 {
		goto h
	}
	if uint32(e) < uint32(v) {
		goto I
	}
	if e == v {
		goto h
	}
J:
	aW = m.G1
	Fn258(m, L, v, e, v, aW+535164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == s {
		goto K
	}
	C = J + d
	t = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if t <= -1 {
		goto L
	}
	u = t & 255
i:
	m.G0 = j + 16
	goto H
x:
	aI = int32(*(*int8)(unsafe.Add(a, uint32(J+d))))
	if aI < -64 {
		goto y
	}
	goto f
M:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(C)+3)))
	u = ac<<6 | aM&63 | K<<18&1835008
	goto i
K:
	aL = m.G2
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(aL+32)<<32 | base.I64_extend_i32_u(j+4)
	ad = m.G1
	Fn217(m, ad+1099, j+8, ad+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(C)+1)))
	ab = aJ & 63
	K = t & 31
	if !(4294967263 < uint32(t)) {
		u = K<<6 | ab
		goto i
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	ac = ab<<6 | aK&63
	if 4294967280 <= uint32(t) {
		goto M
	}
	u = ac | K<<12
	goto i
N:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+80))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai == n {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+88))
	O = *(*int32)(unsafe.Add(a, uint32(l)+84))
	aX = Fn3196(m, l1)
	a = m.M
	if aX != 10 {
		goto O
	}
	if O == -1 {
		goto P
	}
	ak = 1
	al = ak
	am = O + ak
Q:
	P = Fn3196(m, l1)
	a = m.M
	if 128 <= uint32(P) {
		goto R
	}
	Q = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = al
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = am
	f = Q + ai
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = f
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f == 0 {
		goto j
	}
	if uint32(f) < uint32(n) {
		goto S
	}
	if f == n {
		goto j
	}
T:
	a2 = m.G1
	Fn258(m, R, n, f, n, a2+535100)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if e == v {
		goto U
	}
	D = L + e
	w = int32(*(*int8)(unsafe.Add(a, uint32(D))))
	if w <= -1 {
		goto V
	}
	E = w & 255
k:
	m.G0 = k + 16
	goto N
I:
	aR = int32(*(*int8)(unsafe.Add(a, uint32(L+e))))
	if aR < -64 {
		goto J
	}
	goto h
W:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+3)))
	E = ag<<6 | aV&63 | N<<18&1835008
	goto k
U:
	aU = m.G2
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aU+32)<<32 | base.I64_extend_i32_u(k+4)
	ah = m.G1
	Fn217(m, ah+1099, k+8, ah+535180)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(D)+1)))
	af = aS & 63
	N = w & 31
	if !(4294967263 < uint32(w)) {
		E = N<<6 | af
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	ag = af<<6 | aT&63
	if 4294967280 <= uint32(w) {
		goto W
	}
	E = ag | N<<12
	goto k
X:
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(a3)
	ao = 1
	a4 = base.B2i32(u == 10)
	if u == 10 {
		goto Y
	}
	ap = aa + ao
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = aF + a4
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = -9223372023969873921
	return
a:
	goto X
P:
	aZ = m.G1
	Fn247(m, aZ+535084)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
O:
	if aj != -1 {
		al = aj + 1
		am = O
		goto Q
	}
	aY = m.G1
	Fn247(m, aY+535116)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
R:
	if !(2048 <= uint32(P)) {
		Q = 2
		goto l
	}
	if uint32(P) < 65536 {
		goto aa
	}
	an = 4
ab:
	Q = an
	goto l
aa:
	an = 3
	goto ab
j:
	if f == n {
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(R+f))))
	if -1 < a1 {
		goto a
	}
	goto a
S:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(R+f))))
	if a0 < -64 {
		goto T
	}
	goto j
Y:
	ap = ao
	goto Z
}
func Fn3814(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var R, ar, v, as, s, at, g, w, S, au, T, x, av, aw, ax, ay int32
	var l, c, y, U, h, z, A, B, C, D, E, az, n, V, W, t int32
	var d, X, Y, aA, Z, aa, o, ab, ac, F, ad, aB, b, G, aC, aD int32
	var i, H, ae, aE, af, I, aF, aG, aH, aI, aJ, J, p, j, ag, k int32
	var K, L, N, O, P, Q, aK, q, ah, ai, u, e, aj, ak, aL, al int32
	var am, r, an, ao, aM, aN, ap, f, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int64
	var aq int64
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if R == ar {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if v != as {
		goto b
	}
	s = l0 + 12
	at = m.G0
	g = at - 16
	m.G0 = g
	w = 4
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	au = *(*int32)(unsafe.Add(a, uint32(s)+4))
	T = S << 1
	if uint32(w) < uint32(T) {
		goto e
	}
	x = w
f:
	Fn3691(m, g+w, S, au, x, 4, 24)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if av != 1 {
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(g)+12))
	Fn257(m, aw, ax)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	F = R + -1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(ad) <= uint32(F) {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = aB + F*12
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != aC {
		goto c
	}
	aD = m.G0
	i = aD - 16
	m.G0 = i
	H = 4
	ae = *(*int32)(unsafe.Add(a, uint32(b)))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	af = ae << 1
	if uint32(H) < uint32(af) {
		goto i
	}
	I = H
j:
	Fn3691(m, i+H, ae, aE, I, 4, 24)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aF != 1 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	Fn257(m, aG, aH)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = v + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = c + v*24
	aQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(y))) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = aS
	if uint32(l) < 2 {
		goto a
	}
	if uint32(l) < 21 {
		goto l
	}
	Fn3678(m, c, l)
	a = m.M
	return
e:
	x = T
	goto f
g:
	ay = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = x
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = ay
	m.G0 = g + 16
	goto b
l:
	U = 24
	z = c
	B = c + U
	D = 0
	h = z
	A = B
	C = D
m:
	E = *(*int32)(unsafe.Add(a, uint32(h+36)))
	az = *(*int32)(unsafe.Add(a, uint32(h+12)))
	n = *(*int32)(unsafe.Add(a, uint32(h)+24))
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if n == V {
		goto n
	}
	W = base.B2i32(uint32(n) < uint32(V))
o:
	if W != 1 {
		goto p
	}
	aT = *(*int64)(unsafe.Add(a, uint32(h)+40))
	aU = *(*int64)(unsafe.Add(a, uint32(h)+28))
	t = C
q:
	d = c + t
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d+40))) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d+32))) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d+24))) = aX
	if t != 0 {
		goto r
	}
	o = c
s:
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = aT
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = E
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = aU
	*(*int32)(unsafe.Add(a, uint32(o))) = n
p:
	ab = 24
	ac = A + ab
	if ac != c+l*U {
		z = A
		B = ac
		D = C + ab
		h = z
		A = B
		C = D
		goto m
	}
	goto a
n:
	W = base.B2i32(uint32(E) < uint32(az))
	goto o
t:
	o = c + Y + 24
	goto s
r:
	X = -24
	Y = t + X
	aA = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	Z = *(*int32)(unsafe.Add(a, uint32(d+X)))
	if n == Z {
		goto u
	}
	aa = base.B2i32(uint32(n) < uint32(Z))
v:
	if aa != 0 {
		t = Y
		goto q
	}
	goto t
u:
	aa = base.B2i32(uint32(E) < uint32(aA))
	goto v
h:
	aM = m.G1
	aN = m.G0
	ap = 32
	f = aN - ap
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ad
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = F
	aO = m.G2
	aq = base.I64_extend_i32_u(aO+ap) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = aq | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = aq | base.I64_extend_i32_u(f+12)
	aP = m.G1
	Fn217(m, aP+1375, f+16, aM+571604)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = aJ + G*24
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(J))) = a0
	p = G + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	if uint32(p) < 2 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(p) < 21 {
		goto w
	}
	Fn3678(m, j, p)
	a = m.M
	return
i:
	I = af
	goto j
k:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	m.G0 = i + 16
	goto c
w:
	ag = 24
	K = j
	N = j + ag
	P = 0
	k = K
	L = N
	O = P
x:
	Q = *(*int32)(unsafe.Add(a, uint32(k+36)))
	aK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	q = *(*int32)(unsafe.Add(a, uint32(k)+24))
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if q == ah {
		goto y
	}
	ai = base.B2i32(uint32(q) < uint32(ah))
z:
	if ai != 1 {
		goto A
	}
	a1 = *(*int64)(unsafe.Add(a, uint32(k)+40))
	a2 = *(*int64)(unsafe.Add(a, uint32(k)+28))
	u = O
B:
	e = j + u
	a3 = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+24))) = a5
	if u != 0 {
		goto C
	}
	r = j
D:
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = a1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = Q
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = a2
	*(*int32)(unsafe.Add(a, uint32(r))) = q
A:
	an = 24
	ao = L + an
	if ao != j+p*ag {
		K = L
		N = ao
		P = O + an
		k = K
		L = N
		O = P
		goto x
	}
	return
y:
	ai = base.B2i32(uint32(Q) < uint32(aK))
	goto z
E:
	r = j + ak + 24
	goto D
C:
	aj = -24
	ak = u + aj
	aL = *(*int32)(unsafe.Add(a, uint32(e+-12)))
	al = *(*int32)(unsafe.Add(a, uint32(e+aj)))
	if q == al {
		goto F
	}
	am = base.B2i32(uint32(q) < uint32(al))
G:
	if am != 0 {
		u = ak
		goto B
	}
	goto E
F:
	am = base.B2i32(uint32(Q) < uint32(aL))
	goto G
}
func Fn3834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, f, e, o, g, p, q, r, h, s, t, i, j, k int32
	var c, u, v, w, x, y, z, A, B, C, D, E, d int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + f
	e = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 9
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, e+473887, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = m.G2
	s = Fn302(m, b+8, e+473896, 11, l0, h+39)
	a = m.M
	t = Fn302(m, s, e+473907, g, b+f, h+427)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		d = k
	} else {
		if j&1 != 0 {
			d = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208578, 1)
				a = m.M
				d = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75274, 2)
				a = m.M
				d = z
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn3870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, e, f, c, d, k, t, u, l, n, i, v, w, x, y, z int32
	var A, o, p, j, B, C, g, D, b, E, F, G, H, I, J, K int32
	var L, h, q, r int64
	s = m.G0
	e = s - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	f = l2
	c = l3
c:
	d = m.Env.Write(m, int32(2), f, c)
	a = m.M
	if d != -1 {
		goto d
	}
	k = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	u = m.G45
	l = *(*int32)(unsafe.Add(a, uint32(u)))
	if t == k+595316 {
		goto e
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = n + 595316
e:
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(i)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(i)
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.T0[x].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if y != 0 {
		p = f
		j = c
		goto b
	}
	o = e + 8
f:
	L = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
g:
	m.G0 = e + 16
	return
h:
	C = m.G1
	g = C + 595816
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto i
	}
	if uint32(c) < uint32(c) {
		goto j
	}
	E = m.G2
	h = base.I64_extend_i32_u(E+32) << 32
	if uint32(d) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	F = m.G1
	Fn217(m, F+1206, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto g
b:
	if j != 0 {
		f = p
		c = j
		goto c
	}
	goto a
l:
	if uint32(c) < uint32(d) {
		goto h
	}
	p = f + d
	j = c - d
	goto b
d:
	z = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	A = m.G1
	if d != 0 {
		goto l
	}
	o = A + 595616
	goto f
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	I = m.G2
	r = base.I64_extend_i32_u(I+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	J = m.G1
	Fn217(m, J+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	G = m.G2
	q = base.I64_extend_i32_u(G+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1824, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, w, d, R, c, x, g, h, f, y, z, S, A, B int32
	var i, C, D, E, F, G, T, U, H, j, e, I, V, J, K, L int32
	var W, k, l, N, X, Y, n, Z, aa, o, p, ab, ac, q, O, ad int32
	var ae, r, s, af, ag, t, P, ah, ai, u int32
	Q = m.G0
	b = Q - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	x = d >> 31
	g = d ^ x - x
	if uint32(g) < 1000 {
		j = 10
		e = g
		goto d
	}
	h = 10
	f = g
e:
	y = c + 6 + h
	z = -4
	S = m.G1
	A = S + 489720
	B = 10000
	i = base.I32_div_u_s(f, B)
	C = f - i*B
	D = 65535
	E = 100
	F = base.I32_div_u_s(C&D, E)
	G = 1
	T = int32(*(*uint16)(unsafe.Add(a, uint32(A+F<<(uint(G)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(T)
	U = int32(*(*uint16)(unsafe.Add(a, uint32(A+(C-F*E)&D<<(uint(G)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(y+-2))) = uint16(U)
	H = h + z
	if 9999999 < uint32(f) {
		h = H
		f = i
		goto e
	}
	j = H
	e = i
d:
	if 9 < uint32(e) {
		goto f
	}
	k = j
	l = e
g:
	if d == 0 {
		goto h
	}
	if l == 0 {
		n = k
		goto i
	}
h:
	N = k + -1
	X = m.G1
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+489720+l<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+6+N))) = uint8(Y)
	n = N
i:
	Z = Fn786(m, l1, int32(uint32(d^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = Z
a:
	m.G0 = b + 16
	return u
c:
	r = d
	s = 9
j:
	af = m.G1
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85823+r&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(ag)
	t = s + -1
	P = int32(uint32(r) >> 4)
	if P != 0 {
		r = P
		s = t
		goto j
	}
	ah = m.G1
	ai = Fn786(m, l1, 1, ah+476257, 2, b+8+t+-1, 9-t)
	a = m.M
	u = ai
	goto a
b:
	aa = *(*int32)(unsafe.Add(a, uint32(v)))
	o = 9
	p = aa
k:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+477012+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(ac)
	q = o + -1
	O = int32(uint32(p) >> 4)
	if O != 0 {
		o = q
		p = O
		goto k
	}
	ad = m.G1
	ae = Fn786(m, l1, 1, ad+476257, 2, b+8+q+-1, 9-q)
	a = m.M
	u = ae
	goto a
f:
	I = j + -2
	V = m.G1
	J = 65535
	K = 100
	L = base.I32_div_u_s(e&J, K)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(V+489720+(e-L*K)&J<<1))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+I))) = uint16(W)
	k = I
	l = L
	goto g
}
func Fn3910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, c, e, k, b, q, f, l, r, s, t, u, d, g, n, h int32
	var i, j int32
	var o int64
	p = m.G0
	c = p - 16
	m.G0 = c
	e = 1
	k = 4
	o = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(o)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(o)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if uint32(l4) <= uint32(b) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	q = m.Env.Posix_memalign(m, c+12, int32(4), b)
	a = m.M
	if q != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	l = l5 * l1
	if l == 0 {
		goto h
	}
	base.MemoryCopy(m, f, l2, l)
h:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	n = 0
i:
	h = b
	i = n
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	n = e
	goto i
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto j
	}
	g = l4
	goto d
g:
	r = m.Env.Realloc(m, l2, b)
	a = m.M
	d = r
	goto b
j:
	if uint32(l4) <= uint32(b) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	s = m.Env.Posix_memalign(m, c+8, int32(4), b)
	a = m.M
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = t
	goto b
k:
	u = m.Env.Malloc(m, b)
	a = m.M
	d = u
	goto b
}
