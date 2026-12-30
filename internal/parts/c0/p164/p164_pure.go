//go:build !arm64 && !amd64

package p164

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p163"
	"unsafe"
)

func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn404(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+888548+g<<2)+uint32(_consts[1])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = m.G36
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		g = l1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
a:
	return g
b:
	o = m.G35
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, base.F64_convert_i32_s(l2)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*base.I64_extend_i32_s(l2))
	a = m.M
	return i
e:
	j = m.G36
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, d, j, k, e, l, n, o, p, f, q, r, s, g int32
	var t, b int32
	var u float64
	h = m.G31
	if l0 == l1 {
		b = h
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = m.G36
	if c != i {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto c
	}
	j = m.G30
	k = m.G31
	if d&1 != 0 {
		goto d
	}
	e = j
e:
	return e
a:
	return b
b:
	q = m.G35
	if c != q {
		goto f
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	r = m.G30
	s = m.G31
	if base.F64_eq(u, base.F64_convert_i32_u(l2)) != 0 {
		goto g
	}
	g = r
h:
	return g
c:
	l = m.G30
	if d&-6 != 8 {
		b = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = m.G30
	p = m.G31
	if n == 1 {
		goto i
	}
	f = o
j:
	return f
d:
	e = k
	goto e
i:
	f = p
	goto j
f:
	t = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = t
	goto a
g:
	g = s
	goto h
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G36
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return l0
a:
	return g
b:
	o = m.G35
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, base.F64_convert_i32_u(l2)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*base.I64_extend_i32_u(l2))
	a = m.M
	return i
e:
	j = m.G36
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G54
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G54
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn798(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, i, e, f, g, b, j, k, l, h, n, o, p, q, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if i&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return l0
a:
	return c
c:
	f = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if f == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+64))
	if g == 0 {
		goto b
	}
	b = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if b == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = m.G36
	if j == k {
		c = b
		goto a
	}
	l = Fn799(m, b)
	a = m.M
	return l
b:
	h = 0
	n = m.Env.PyErr_Occurred(m)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = m.G1
	p = m.G10
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.Env.PyErr_SetString(m, q, o+88163)
	a = m.M
	c = h
	goto a
}
func Fn934(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1000))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1036))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1108))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1180))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1216))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1288))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1324))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn1213(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1364(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn1369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G54
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G54
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+898580+g<<2)+2744))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G56
	if e == k {
		goto c
	}
	l = m.G56
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G10
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G62
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn1643(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e < 0 {
		goto b
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	f = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if f != 0 {
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
b:
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	if h != i {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	Fn1644(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn1656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn1649(m, l0, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch i {
	case 0:
		goto b
	case 1:
		g = b
		goto c
	default:
	}
a:
	g = 0
c:
	m.G0 = c + 16
	return g
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	d = 0
	Fn1657(m, b, base.B2i32(k == l), d)
	a = m.M
	if b == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn1649(m, d, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch j {
	case 0:
		goto b
	case 1:
		h = b
		goto c
	default:
	}
a:
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	e = 0
	Fn1657(m, b, base.B2i32(l == n), e)
	a = m.M
	if b == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn1694(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn1695(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+901460+e<<2+1676)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn1697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn1695(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+901460+e<<2+1676)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn1733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+960))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+996))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1068))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1104))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn1770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1212))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1284))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn1836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+89981)
	a = m.M
	return 0
}
func Fn1942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+903492+g<<2)+652))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn2086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2082(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+904228+f<<2)+808))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, c, k, b, f, g, l, n, o, h, i, d int32
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, j, c, k)
	a = m.M
	if b == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	return b
a:
	return d
b:
	g = m.Env.PyErr_Occurred(m)
	a = m.M
	if g == 0 {
		goto c
	}
	l = m.G11
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_GivenExceptionMatches(m, g, n)
	a = m.M
	if o == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c:
	h = Fn2025(m, c)
	a = m.M
	if h != 0 {
		d = h
		goto a
	}
d:
	i = m.G1
	Fn2018(m, i+28770, 142, i+2120)
	a = m.M
	d = 0
	goto a
}
func Fn2372(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn2385(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e < 0 {
		goto b
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	f = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if f != 0 {
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
b:
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	if h != i {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	Fn2386(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn2397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn2391(m, l0, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch i {
	case 0:
		goto b
	case 1:
		g = b
		goto c
	default:
	}
a:
	g = 0
c:
	m.G0 = c + 16
	return g
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	d = 0
	Fn2398(m, b, base.B2i32(k == l), d)
	a = m.M
	if b == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn2391(m, d, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch j {
	case 0:
		goto b
	case 1:
		h = b
		goto c
	default:
	}
a:
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	e = 0
	Fn2398(m, b, base.B2i32(l == n), e)
	a = m.M
	if b == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2434(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn2435(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+905908+e<<2)+uint32(_consts[31])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn2437(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn2442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn2435(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+905908+e<<2)+uint32(_consts[31])))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn2469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn2471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+3460))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+4072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[35])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[37])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[39])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[41])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[43])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[45])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[47])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[49])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[51])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[53])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[57])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2815(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn2817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[59])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[61])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn2830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn2832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[63])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn2886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1880))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1916))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1952))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3519(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1988))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn3524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[68]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2024))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn3534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2096))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn3554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2240))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn3559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2276))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2312))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2456))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2492))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn3594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2528))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn3640(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn3644(m)
				a = m.M
				Fn3437(m, d+44503, 87, d+976)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn3450(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn3644(m)
				a = m.M
				Fn3437(m, d+44503, 102, d+976)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn3450(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn3650(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn3644(m)
				a = m.M
				Fn3437(m, d+44503, 118, d+976)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn3450(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn3652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn3644(m)
				a = m.M
				Fn3437(m, d+44503, 134, d+976)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn3450(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[76]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917092+g<<2)+664))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn4214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 113
		} else {
			c = 105
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+14236, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 183
		} else {
			c = 181
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+75847, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 440
		} else {
			c = 438
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+75847, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 546
		} else {
			c = 545
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+108381, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 554
		} else {
			c = 548
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+97209, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 613
		} else {
			c = 607
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+75847, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, c, h, i, j, k, l, d, b, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			d = 0
			Fn4028(m, l, d, d)
			a = m.M
			b = 622
		} else {
			c = 615
			if l2 == 0 {
				b = c
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				b = c
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn4220(m)
			a = m.M
			Fn3995(m, e+65966, b, e+2258)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4006(m, l0)
		a = m.M
	}
	return 0
}
func Fn4503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+1832))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn4588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2444))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn4591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn4593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2480))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn4706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn4728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+70159, 406, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+70159, 408, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+28336, 431, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+28336, 435, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+43555, 527, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+43555, 536, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+43741, 567, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn4678(m)
				a = m.M
				Fn4407(m, d+43741, 575, d+2539)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn4420(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn4775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn4831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[83])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4832(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+923860+f<<2)+492))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[86])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn4901(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn4954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G56
	if e == k {
		goto c
	}
	l = m.G56
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G10
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G62
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn4974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5021(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn5099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+1900))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn5109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+1972))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn5127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn5129(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+2116))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+2260))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+10437, 107, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+44053, 141, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+90138, 202, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+23216, 248, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+44503, 276, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5285(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+4282, 283, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+15411, 302, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+16878, 313, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+16878, 319, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+16878, 325, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+47362, 332, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+47596, 354, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+81345, 361, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+80683, 366, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+15087, 376, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+17416, 381, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5310(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+17296, 386, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+15201, 391, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5314(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+15532, 396, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+16486, 401, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+17019, 406, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5251(m)
				a = m.M
				Fn5024(m, d+89513, 435, d+2153)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5037(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5451(m)
				a = m.M
				Fn5345(m, d+72676, 37, d+1952)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5356(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5494(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn5680(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn5689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, c, d, i, j, k, g, l, e int32
	_ = k
	h = m.G0
	b = h - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			e = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			l = *(*int32)(unsafe.Add(a, uint32(f)+12))
			e = l
		}
	} else {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 78602
		i = m.G15
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = m.Env.PyErr_Format(m, j, d+76502, b)
		a = m.M
		Fn5495(m, d+113918, 161, d+1007)
		a = m.M
		e = 0
	}
	m.G0 = b + 16
	return e
}
func Fn5691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, c, d, i, j, k, g, l, e int32
	_ = k
	h = m.G0
	b = h - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
			e = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			l = *(*int32)(unsafe.Add(a, uint32(f)+16))
			e = l
		}
	} else {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 8690
		i = m.G15
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		k = m.Env.PyErr_Format(m, j, d+76502, b)
		a = m.M
		Fn5495(m, d+113644, 170, d+1007)
		a = m.M
		e = 0
	}
	m.G0 = b + 16
	return e
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5697(m)
				a = m.M
				Fn5495(m, d+29138, 221, d+1007)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5508(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5704(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5697(m)
				a = m.M
				Fn5495(m, d+29041, 231, d+1007)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5508(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5697(m)
				a = m.M
				Fn5495(m, d+9810, 266, d+1007)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5508(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+27314)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn5911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+68878, 41, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+85589, 64, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+65556, 110, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+68878, 137, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+85589, 156, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+65556, 168, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+67411, 199, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+19043, 213, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn5930(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn5908(m)
				a = m.M
				Fn5753(m, d+19043, 224, d+1378)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5766(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6040(m)
				a = m.M
				Fn5949(m, d+14236, 16, d+1794)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn5959(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, f, i, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h < 1 {
		g = l0
		goto c
	}
	b = l0
	f = l1 + 16
	i = h
d:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto e
	}
	e = d
a:
	j = i + -1
	if j != 0 {
		b = e
		f = f + 4
		i = j
		goto d
	}
	g = e
c:
	t = m.G8
	if g != 0 {
		goto f
	}
	c = t
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
b:
	return l
e:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto a
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto a
	}
	q = m.G1
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+27314)
	a = m.M
	l = 0
	goto b
f:
	c = g
	goto g
}
func Fn6129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn6131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+812))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn6138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+848))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn6143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+884))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6210(m)
				a = m.M
				Fn6074(m, d+9456, 160, d+1616)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6087(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6210(m)
				a = m.M
				Fn6074(m, d+9456, 169, d+1616)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6087(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6210(m)
				a = m.M
				Fn6074(m, d+9456, 178, d+1616)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6087(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6210(m)
				a = m.M
				Fn6074(m, d+108381, 212, d+1616)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6087(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6210(m)
				a = m.M
				Fn6074(m, d+97209, 216, d+1616)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6087(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+2076))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+2184))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6495(m)
				a = m.M
				Fn6319(m, d+91335, 349, d+2662)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6332(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6495(m)
				a = m.M
				Fn6319(m, d+91335, 357, d+2662)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6332(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6668(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+935620+g<<2)+1260))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6734(m)
				a = m.M
				Fn6585(m, d+83086, 327, d+1461)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6598(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6780(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn6734(m)
				a = m.M
				Fn6585(m, d+83086, 336, d+1461)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn6598(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn6844(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	m.Env.PyObject_ClearWeakRefs(m, l0)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e < 0 {
		goto b
	}
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	f = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if f != 0 {
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
b:
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[98])))
	if h != i {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	Fn6845(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn6857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn6850(m, l0, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch i {
	case 0:
		goto b
	case 1:
		g = b
		goto c
	default:
	}
a:
	g = 0
c:
	m.G0 = c + 16
	return g
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	d = 0
	Fn6858(m, b, base.B2i32(k == l), d)
	a = m.M
	if b == d {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn6892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn6850(m, d, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch j {
	case 0:
		goto b
	case 1:
		h = b
		goto c
	default:
	}
a:
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[98])))
	e = 0
	Fn6858(m, b, base.B2i32(l == n), e)
	a = m.M
	if b == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn6895(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn6896(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+937076+e<<2+2812)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn6898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn6903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn6896(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[99]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+937076+e<<2+2812)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn6927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1560))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1596))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1704))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1812))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1848))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1956))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn6987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1992))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn6992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2028))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2136))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2172))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2208))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2280))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2352))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2388))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn7099(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7113(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, f, k, l, g, h, i, b int32
	j = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	if c == 0 {
		goto b
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[115]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+937076+e<<2+2488)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	g = m.Env.X_PyObject_GC_New(m, l)
	a = m.M
	if g != 0 {
		b = g
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
a:
	return 0
}
func Fn7114(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, d, j, e, f, g, k, l, n, o, p, q, c int32
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	if d != j {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		c = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	c = l0
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if g != 0 {
		k = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		c = k
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = m.G1
	o = m.G10
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+30007, b)
	a = m.M
	c = 0
	goto a
}
func Fn7273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7269(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940260+f<<2)+800))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7269(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940260+f<<2)+836))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7269(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[122])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+940260+f<<2)+872))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+941220+g<<2)+876))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+941220+g<<2)+912))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942324+g<<2)+1072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942324+g<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn7683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7844(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+943588+g<<2)+1132))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn7956(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn8021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn8023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1448))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn8038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1556))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1664))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn8074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1808))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8090(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1916))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn8558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn8673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1836))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1908))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1980))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn8702(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+2016))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[138])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn9057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[139])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[140])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[142])))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[144])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[146])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[148])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[150])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn9107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[152])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn9112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[154])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[156])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[158])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn9152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[160])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn9177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[162])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[164])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[166])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[168])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[170])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, d, h, i, j, k, l, b, c, n, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if f != 0 {
	} else {
		g = m.G5
		if l2 == g {
			k = m.G57
			l = *(*int32)(unsafe.Add(a, uint32(k)))
			b = 0
			Fn8996(m, l, b, b, b)
			a = m.M
			c = 538
		} else {
			d = 534
			if l2 == 0 {
				c = d
			} else {
				h = m.G1
				i = m.G10
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				m.Env.PyErr_SetString(m, j, h+77816)
				a = m.M
				c = d
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l1)+88))
		if n == 0 {
		} else {
			e = m.G1
			Fn9279(m)
			a = m.M
			Fn8947(m, e+7674, c, e+918)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn8975(m, l0)
		a = m.M
	}
	return 0
}
func Fn9418(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, i, j, d, k, l, n, o, e, p, f, q, r, g int32
	_ = q
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if i == c {
		p = m.G5
		f = 0
		q = Fn8983(m, l0, p, b+12, f)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(f)
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		g = r
	} else {
		d = m.G1
		k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		n = m.G25
		o = *(*int32)(unsafe.Add(a, uint32(n)))
		if l == k {
			e = 61438
		} else {
			e = 61410
		}
		m.Env.PyErr_SetString(m, o, d+e)
		a = m.M
		g = c
	}
	m.G0 = b + 16
	return g
}
func Fn9829(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, l, n, f, o, p, q, r, s, g, h, b, d, i, j int32
	var c int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G56
	if e == k {
		goto c
	}
	l = m.G56
	n = m.Env.PyType_IsSubtype(m, e, l)
	a = m.M
	if n == 0 {
		return -1
	}
c:
	f = -1
	o = m.G10
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_ExceptionMatches(m, p)
	a = m.M
	if q == 0 {
		c = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = m.G62
	if r != s {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
b:
	d = m.Env.PySet_Contains(m, l0, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		c = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = d
a:
	return c
d:
	h = m.Env.PyFrozenSet_New(m, l1)
	a = m.M
	if h == 0 {
		c = f
		goto a
	}
	b = h
	goto b
}
func Fn10091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[172]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1428))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[173])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1644))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn10136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1752))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[175])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1896))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1932))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn10202(m)
				a = m.M
				Fn10022(m, d+97209, 508, d+1667)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn10033(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn10455(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn10522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+964452+g<<2)+936))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10525(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn10527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+964452+g<<2)+972))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn10874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2864))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[180]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2900))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2936))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10889(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2972))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3008))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10899(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3044))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3080))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn10914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3152))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, d, e, l, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = m.Env.PyDict_GetItemRef(m, l0, l1, b+12)
	a = m.M
	if g != 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
		if i&4 == 0 {
			l = m.G54
			n = *(*int32)(unsafe.Add(a, uint32(l)))
			m.Env.PyErr_SetObject(m, n, l1)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			c = m.Env.PyTuple_Pack(m, int32(1), b)
			a = m.M
			if c == 0 {
			} else {
				j = m.G54
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				m.Env.PyErr_SetObject(m, k, c)
				a = m.M
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < d {
				} else {
					e = d + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = e
					if e != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	m.G0 = b + 16
	return o
}
func Fn11361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn11402(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1080))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1152))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[189])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1188))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1224))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1260))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, l, n, c, o, d, e, f, g, b, h int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if i != 0 {
		h = 0
	} else {
		j = m.G5
		if l2 == j {
			e = m.G5
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < f {
				b = e
			} else {
				g = m.G5
				*(*int32)(unsafe.Add(a, uint32(g))) = f + 1
				b = g
			}
		} else {
			if l2 == 0 {
			} else {
				k = m.G1
				l = m.G10
				n = *(*int32)(unsafe.Add(a, uint32(l)))
				m.Env.PyErr_SetString(m, n, k+77816)
				a = m.M
			}
			c = 0
			o = *(*int32)(unsafe.Add(a, uint32(l1)+88))
			if o == c {
				b = c
			} else {
				d = m.G1
				Fn11484(m)
				a = m.M
				Fn11333(m, d+42749, 168, d+1070)
				a = m.M
				b = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
		Fn11344(m, l0)
		a = m.M
		h = b
	}
	return h
}
func Fn11524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[193])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn11534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn11554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn11595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+973220+g<<2)+772))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11691(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn11708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn11709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn11763(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2132))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2204))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2240))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11785(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2276))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2348))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn11800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn11761(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[202])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 8 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+974084+f<<2)+2384))
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
c:
	c = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2420))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2492))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn11821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[205])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2528))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn11990(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn12156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+977156+g<<2)+756))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn12244(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12342(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[208])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn12352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+979556+g<<2)+2632))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn12711(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, d, e, f, i, j, k, l, n, o, p, q, g int32
	var r float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G36
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < d {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return l0
a:
	return g
b:
	o = m.G35
	if c != o {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	p = m.Env.PyFloat_FromDouble(m, base.F64_mul(r, float64(3)))
	a = m.M
	return p
c:
	if b&-8 != 8 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b&2 != 0 {
		goto f
	}
	f = e
g:
	i = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(f)*3)
	a = m.M
	return i
e:
	j = m.G36
	k = *(*int32)(unsafe.Add(a, uint32(j)+48))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	n = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return n
f:
	f = 0 - e
	goto g
d:
	q = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	g = q
	goto a
}
func Fn12721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, k, l, n, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[212])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if j < 0 {
		goto a
	}
	if l2 != 0 {
		goto c
	}
	return b
a:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	return 0
c:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[213])))
	n = m.Env.PyObject_SetItem(m, b, l, l2)
	a = m.M
	if n <= -1 {
		goto a
	}
	return b
}
func Fn12922(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn12968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn12994(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn13202(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn13211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn13255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1624))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn13258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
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
	b = 0
a:
	return b
}
func Fn13260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1660))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto b
	}
	i = h
b:
	return i
}
func Fn13265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[216])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[216]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1696))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1804))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[218])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1840))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13419(m *base.Module) int32 {
	a := m.M
	var c, e, f, q, r, s, b, g, h, i, j, k, l, n, o, p int32
	var d int32
	c = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if f == 0 {
		goto c
	}
	q = m.G22
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = Fn13226(m, f, r)
	a = m.M
	if s != 0 {
		goto e
	}
	return 0
a:
	return d
d:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = o + 1
	d = p
	goto a
c:
	l = m.G5
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		d = l
		goto a
	}
	o = n
	goto d
e:
	b = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = g
	if b == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	j = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k < 1073741824 {
		o = k
		goto d
	}
	d = j
	goto a
}
func Fn13453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn13802(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, c, d, f, k, g, e, h, l, n, i, o, p, q, r int32
	var s, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G42
	if b == j {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if c != 0 {
		goto c
	}
	d = b
d:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+128))
	k = m.G42
	if f != k {
		d = f
		goto d
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = m.Env.PyDescr_NewClassMethod(m, o, p)
	a = m.M
	return q
a:
	r = m.G43
	if b != r {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = m.Env.PyClassMethod_New(m, s)
	a = m.M
	return t
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g < 1 {
		goto a
	}
	e = c + 16
	h = g
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = m.G42
	if l == n {
		goto b
	}
	i = h + -1
	if i == 0 {
		goto a
	}
	e = e + 4
	h = i
	goto f
e:
	u = m.Env.PyClassMethod_New(m, l0)
	a = m.M
	return u
}
func Fn13814(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, c, f, k, l, e, n, o, p, d int32
	_ = p
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if j <= -1 {
		goto c
	}
	e = h + 19255
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G10
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = m.Env.PyErr_Format(m, o, e, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	c = 0
	if l2 == c {
		d = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 < 0 {
		goto d
	}
	k = m.G1
	if f == l2 {
		d = c
		goto a
	}
	e = k + 63185
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 63185
	goto b
}
func Fn13834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, j, b, c, d, e, f, g, h int32
	_ = j
	if l2 == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
		if i == l3 {
		} else {
			j = m.Env.PyException_SetTraceback(m, l2, l3)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = l2
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	if l1 == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	if l3 == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l3)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(l3))) = h
			if h != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l3)
				a = m.M
			}
		}
	}
	return
}
func Fn13863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn13822(m, d, l1, c+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	switch j {
	case 0:
		goto b
	case 1:
		h = b
		goto c
	default:
	}
a:
	h = 0
c:
	m.G0 = c + 16
	return h
b:
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
	e = 0
	Fn13829(m, b, base.B2i32(l == n), e)
	a = m.M
	if b == e {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn13866(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn13867(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+989924+e<<2+3248)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn13869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn13874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, c, d, e, f, l, n, g, b, h int32
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if i != 0 {
		goto b
	}
	j = Fn13867(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[220])))
	if c == 0 {
		goto c
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[220]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+989924+e<<2+3248)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[221])))
	g = m.Env.X_PyObject_GC_New(m, n)
	a = m.M
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn13913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[222])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2068))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 56 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[223]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2104))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13934(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[224])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2212))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn13944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[225])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 52 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[225]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2284))
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn14004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2680))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto b
	}
	i = h
b:
	return i
}
func Fn14112(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, d, n, e, f, o, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G74
	if b == h {
		goto a
	}
	i = m.G75
	if b == i {
		goto a
	}
	j = m.G29
	if b == j {
		goto a
	}
	k = m.G70
	if b == k {
		goto a
	}
	l = m.G11
	if b != l {
		goto c
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		g = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	return c
b:
	return g
c:
	n = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[227])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if f != 0 {
		o = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
		a = m.M
		return o
	}
	p = m.Env.PyObject_GetAttr(m, l0, e)
	a = m.M
	g = p
	goto b
}
