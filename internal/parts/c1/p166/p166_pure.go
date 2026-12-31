//go:build !arm64 && !amd64

package p166

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p165"
	"unsafe"
)

func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn383(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn384(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn384(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn390(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		d = e
	}
	return d
}
func Fn553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn560(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn561(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn561(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn678(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn679(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn679(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn899(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn900(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn900(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1186(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn1179(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1207(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1208(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1208(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1381(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1382(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1382(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1482(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1483(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1483(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1547(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1560(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1561(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1561(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1678(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1679(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1679(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1785(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1786(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1786(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1855(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1856(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1856(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn1921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn1973(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn1974(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn1975(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn1975(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2133(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2134(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2134(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2329(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2330(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2330(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2517(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2518(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2518(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	b = 0
a:
	return b
}
func Fn2666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2667(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2668(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2668(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2861(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2862(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2862(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn2932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn2983(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn2984(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn2984(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3123(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3124(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3124(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[2])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn3249(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn3250(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn3251(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn3251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3268(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3314(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3315(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3315(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3469(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3470(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3470(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3623(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3624(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3624(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3736(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3737(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3737(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn3818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[4])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn3828(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn3829(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn3830(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn3830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3847(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn3945(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn3946(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn3946(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4067(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[6])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4068(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4069(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4070(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4084(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4112(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4113(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4113(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4205(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4269(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4270(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4270(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn4360(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn4361(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn4362(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4377(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4422(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4423(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4423(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4557(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4558(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4558(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn4679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4698(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	b = 0
a:
	return b
}
func Fn4839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn4891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn4892(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn4893(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn4893(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5038(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, p, d, q, r, s, t, f, g, h, i, u, v, j, b int32
	var k, l, n, w, x, y, z, A, B, e int32
	_ = B
	o = m.G0
	c = o - 16
	m.G0 = c
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if d != q {
		goto d
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if r != 0 {
		goto e
	}
	s = Fn4722(m, l0)
	a = m.M
	if s != 0 {
		goto a
	}
e:
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if f == 0 {
		goto f
	}
	g = m.G1
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(g+943348+h<<2)+uint32(_consts[11])))
	m.Env.X_Py_NewReference(m, i)
	a = m.M
	b = i
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
h:
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	e = b
b:
	m.G0 = c + 16
	return e
a:
	e = 0
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if n == 0 {
		goto c
	}
	w = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	e = w
	goto b
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[12])))
	j = m.Env.X_PyObject_GC_New(m, v)
	a = m.M
	if j == 0 {
		goto a
	}
	b = j
	goto g
c:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	y = m.G1
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, y+28832, c)
	a = m.M
	goto a
}
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5093(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5094(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5094(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5188(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5189(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5190(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5190(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5205(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5246(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5247(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5247(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5313(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5320(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5321(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5321(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[16])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn5406(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn5407(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn5408(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn5423(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn5451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5452(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5453(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5453(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5536(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5537(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5537(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5658(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5659(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5659(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5790(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5791(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5791(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5888(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn5910(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn5911(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn5911(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn5988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6011(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6012(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6012(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6121(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6122(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6122(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn6264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn6296(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn6655(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn6656(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn6656(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7025(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[18])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn7026(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn7027(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7028(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn7043(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7082(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7083(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7083(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7140(m *base.Module) int32 {
	a := m.M
	var o, b, d, p, q, h, c, r, s, t, i, e, u, v, j, f int32
	var w, x, k, g, y, z, l, n int32
	o = m.G0
	b = o - 16
	m.G0 = b
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	h = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	i = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = i
	if i == 0 {
		goto a
	}
	e = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = j
	if j == 0 {
		goto a
	}
	f = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	k = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = k
	if k == 0 {
		goto a
	}
	g = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	l = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 16
	return n
}
func Fn7163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[34])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn7173(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn7174(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7175(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn7175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn7190(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7234(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7235(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7235(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7318(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[36])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn7329(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn7330(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7331(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn7331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn7346(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7391(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7392(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7392(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn7474(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn7475(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7476(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn7476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn7491(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7518(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7519(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7519(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7572(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7573(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7573(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7638(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7639(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7639(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7753(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7754(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7754(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn7848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn7849(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn7850(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn7851(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn7851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn7868(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn7929(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn7930(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn7931(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn7931(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8048(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8061(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8062(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8062(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8175(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, g, n, o, p, q, h, i, r, c, s, t, u int32
	var v, w, x, y, z, d, A, B, C, e, D, f int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l)
	if k == 0 {
		goto d
	}
	g = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[42])))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G34
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if o == n {
		goto e
	}
	h = 57901
f:
	m.Env.PyErr_SetString(m, q, g+h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if i == 0 {
		goto g
	}
	r = Fn8176(m, l0, i, l1, l2)
	a = m.M
	e = r
b:
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(D)
	f = e
	goto a
e:
	h = 57929
	goto f
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto h
	}
	s = m.G5
	if l1 != s {
		goto c
	}
	t = m.Env.PyIter_Check(m, c)
	a = m.M
	if t == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+112))
	w = m.T0[v].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = w
i:
	if d != 0 {
		goto j
	}
	A = Fn8177(m, l0, l2)
	a = m.M
	e = A
	goto b
h:
	C = Fn8178(m, l0, l1, l2, 0)
	a = m.M
	e = C
	goto b
c:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	z = m.Env.PyObject_VectorcallMethod(m, y, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = z
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(B)
	f = 1
	goto a
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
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
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn8195(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn8279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	b = 0
a:
	return b
}
func Fn8297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8298(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8299(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8299(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8425(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn8418(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8479(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8480(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8480(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8643(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8644(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8644(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn8978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn8979(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn8980(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn8980(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9178(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn9157(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn9195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, b int32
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	b = 0
a:
	return b
}
func Fn9312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9313(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9314(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9314(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9464(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9465(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9465(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9581(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9582(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9582(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9759(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9760(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9760(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9841(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9842(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9843(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9843(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn9934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn9935(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn9936(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn9936(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10086(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10087(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10087(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10356(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10357(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10357(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10484(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10485(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10485(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10558(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10559(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10559(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10631(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10632(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10632(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn10731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn10886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn10887(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn10888(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn10888(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn11111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11112(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11113(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11113(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11176(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn11168(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11205(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11206(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11206(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11251(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, b, k, z, l, n, o, d, p, q, f, A, r, g, s int32
	var t, c, e, u, v, h, w, B, i, j int32
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[46])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	k = 0
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z != 0 {
		goto g
	}
	l = k
h:
	c = k
	e = l
a:
	if e == 1 {
		j = c
		goto b
	}
	if e != -1 {
		goto i
	}
	return 0
b:
	return j
i:
	h = m.Env.PyFrozenDict_New(m, int32(0))
	a = m.M
	if c != 0 {
		i = c
		goto c
	}
	if h == 0 {
		i = c
		goto c
	}
	w = 0
	B = m.Env.PyImport_ImportModuleLevelObject(m, l0, y, h, w, w)
	a = m.M
	i = B
c:
	Fn11242(m, h)
	a = m.M
	j = i
	goto b
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u <= 1073741823 {
		goto j
	}
	return 0
f:
	n = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch n + 2 {
	case 0:
		goto d
	case 1:
		j = b
		goto b
	default:
	}
	o = 0
	d = m.Env.PyUnicode_Substring(m, l0, o, n)
	a = m.M
	if d == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	f = m.Env.PyImport_GetModule(m, d)
	a = m.M
	if f != 0 {
		g = 1
		goto k
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		goto l
	}
	r = 0
m:
	g = r
k:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		c = f
		e = g
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = f
	e = g
	goto a
g:
	l = -1
	goto h
l:
	r = -1
	goto m
j:
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn11264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, n, o, g, c, p, d, q, r, h, s, t, u, v, w int32
	var x, i, e, j, y, k, z, A, B, C, D, f int32
	_, _ = w, B
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	g = o & 5
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = l2 & 2147483647
	if d != 0 {
		goto a
	}
	if g != 4 {
		goto a
	}
	h = n + 10443
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = m.Env.PyErr_Format(m, v, t+29030, b)
	a = m.M
	f = 0
b:
	m.G0 = b + 32
	return f
c:
	if g == 4 {
		goto e
	}
	i = l0
	e = d
	j = l1
f:
	if e == 1 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 10461
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	z = m.G16
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	B = m.Env.PyErr_Format(m, A, k+106391, b+16)
	a = m.M
	f = 0
	goto b
a:
	if l3 == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r == 0 {
		goto c
	}
	h = q + 16491
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = x
	e = d + -1
	j = l1 + 4
	goto f
g:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.T0[p].(func(*base.Module, int32, int32) int32)(m, i, C)
	a = m.M
	f = D
	goto b
}
func Fn11285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11286(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11287(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11287(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11383(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11384(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11384(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11508(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11509(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11510(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11510(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11595(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11596(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11596(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11673(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11674(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11674(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn11940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn11941(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn11942(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn11942(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn12262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn12263(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn12264(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn12264(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn12378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn12379(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn12380(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn12380(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
func Fn12479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, d, e, g, h, p, q, r, s, t, b, i, j, k, u, v int32
	var w, x, y, f, l, n, z, c int32
	_ = y
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if e == 0 {
		goto c
	}
	g = l1 + 16
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto e
	}
d:
	q = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, g, h, 0)
	a = m.M
	c = q
a:
	m.G0 = d + 16
	return c
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if s&5 != 4 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = m.Env.PyTuple_GetSlice(m, l1, int32(1), t)
	a = m.M
	if b != 0 {
		goto g
	}
	c = 0
	goto a
e:
	r = Fn12480(m, l0, e, g, h, l2)
	a = m.M
	c = r
	goto a
f:
	z = Fn12481(m, l0, l0, l1, l2)
	a = m.M
	c = z
	goto a
g:
	i = m.Env.PyTuple_GetItem(m, l1, int32(0))
	a = m.M
	if i != 0 {
		goto h
	}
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
	u = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	v = m.G1
	w = m.G16
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+10419, d)
	a = m.M
	c = 0
	goto a
h:
	f = Fn12481(m, l0, i, b, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		c = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
}
