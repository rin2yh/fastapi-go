//go:build !arm64 && !amd64

package p146

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p145"
	"unsafe"
)

func Fn290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+633136, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn345(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn370(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn376(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn365(m, l0, b+12)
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
func Fn411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[1])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+634944, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn500(m, l0, b+12)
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
func Fn550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[2])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+637200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn666(m, l0, b+12)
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
func Fn688(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn666(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+817908+f<<2)+672))
		base.MemoryFill(m, b, int32(0), int32(68))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn755(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[6])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+640288, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn780(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn840(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn835(m, l0, b+12)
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
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[7])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+643008, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn922(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn990(m, l0, b+12)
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
func Fn1047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+645616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1175(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+646800, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn1215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1217(m, l0, b+12)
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
func Fn1236(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d int32
	b = m.G1
	c = m.G10
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyErr_SetString(m, d, b+66067)
	a = m.M
	return 0
}
func Fn1252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn1217(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1270(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+648448, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1297(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn1330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1332(m, l0, b+12)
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
func Fn1354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1356(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn1332(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1385(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1390(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, g, c, f int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	g = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if 79 < c {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(f+822756+c<<2+712))) = l0
	return
}
func Fn1400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+822756+f<<2)+572))
		base.MemoryFill(m, b, int32(0), int32(68))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn1412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+822756+f<<2)+644))
		base.MemoryFill(m, b, int32(0), int32(68))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn1426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[14])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+651328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn1462(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn1461(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn1490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1507(m, l0, b+12)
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
func Fn1527(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn1507(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1593(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+653792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1606(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn1641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn1659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1671(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1666(m, l0, b+12)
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
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[18])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+655808, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1749(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn1663(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G24
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+49784)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn1819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn1833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1821(m, l0, b+12)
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
func Fn1844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1845(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+56365)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
	if i != j {
		goto c
	}
	k = m.G52
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G25
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn1846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn1821(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1876(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, c, f, g int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
	return
}
func Fn1881(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, g, c, f int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	g = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23])))
	if 79 < c {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(f+826084+c<<2)+uint32(_consts[24]))) = l0
	return
}
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+826084+f<<2)+3644))
		base.MemoryFill(m, b, int32(0), int32(196))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn1938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn1949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn1997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+826084+f<<2)+uint32(_consts[27])))
		base.MemoryFill(m, b, int32(0), int32(104))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn2046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+665136, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn2067(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2083(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, n, e, f, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = m.G1
	k = Fn2084(m, j+826412)
	a = m.M
	if k < d {
		g = d
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	o = Fn1802(m, e, b+12, -2147483647, f)
	a = m.M
	g = o
b:
	m.G0 = b + 16
	return g
}
func Fn2141(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn2226(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn2219(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn2227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+666688, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn2342(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2332(m, l0, b+12)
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
func Fn2352(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn2332(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+668816, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2431(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2450(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn2473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[34])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+669792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2505(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn2547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn2559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2549(m, l0, b+12)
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
func Fn2569(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn2549(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[37])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+671728, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2632(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[38])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+673104, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2721(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn2753(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn2778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2773(m, l0, b+12)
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
func Fn2809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2824(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[39])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+674672, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	j = m.Env.PyObject_SetItem(m, b, i, l0)
	a = m.M
	if !(j <= -1) {
		return b
	}
b:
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
	return 0
}
func Fn2875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn2887(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2882(m, l0, b+12)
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
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn2940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn2955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+676976, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2993(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn2879(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G24
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+49784)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn3060(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3075(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[43])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+678560, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3112(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn3161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[44])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+680576, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn3200(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn3255(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn3256(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3271(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+682128, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3326(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn3341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3343(m, l0, b+12)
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
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn3343(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[46])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+684416, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3489(m, l0, b+12)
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
func Fn3507(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn3489(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+687024, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn3642(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3644(m, l0, b+12)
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
func Fn3662(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3679(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn3644(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3715(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3730(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[48])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+689600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3786(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn3798(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3788(m, l0, b+12)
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
func Fn3806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn3788(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3841(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+691424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, f, g, h, i, c, b, j, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if e != 0 {
		b = e
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if f != 0 {
		goto c
	}
	g = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		d = g
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	return i
a:
	return d
b:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = l
	goto a
c:
	c = m.Env.PyUnicode_FromString(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	if c != 0 {
		b = c
		goto b
	}
	return 0
}
func Fn3921(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, g, h, d, i, l, j, e, k, n, a int32
	f = 1
	if l0 == l1 {
		a = f
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(l0)+172))
	if c == 0 {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(b, uint32(c)+8))
	if h < 1 {
		a = g
		goto a
	}
	d = c + 16
	i = h
c:
	l = *(*int32)(unsafe.Add(b, uint32(d)))
	if l == l1 {
		goto d
	}
	j = i + -1
	if j == 0 {
		a = g
		goto a
	}
	d = d + 4
	i = j
	goto c
a:
	return a
b:
	e = l0
e:
	if e == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(b, uint32(e)+128))
	if k != l1 {
		e = k
		goto e
	}
	a = f
	goto a
d:
	return 1
f:
	n = m.G18
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+693168, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4029(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4047(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4036(m, l0, b+12)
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
func Fn4051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[51])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+694896, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4113(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4161(m, l0, b+12)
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
func Fn4181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4161(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[52])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+847380+f<<2)+1912))
		base.MemoryFill(m, b, int32(0), int32(196))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn4266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[53])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+698464, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4295(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4303(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[54])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+699920, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4469(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4485(m, l0, b+12)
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
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4485(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+850452+f<<2)+1940))
		base.MemoryFill(m, b, int32(0), int32(72))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn4567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn4577(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn4619(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+705024, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4632(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4649(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4739(m, l0, b+12)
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
func Fn4792(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+706880, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4819(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn4736(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G24
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+49784)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn4852(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn4888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4878(m, l0, b+12)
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
func Fn4955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[58])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+709936, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn4971(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5141(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5148(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5164(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5155(m, l0, b+12)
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
func Fn5201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn5209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2652))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2688))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[61])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2724))
		base.MemoryFill(m, b, int32(0), int32(80))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2760))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2904))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2940))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[65])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+855796+f<<2)+2976))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+715568, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5332(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, e, f, g, h, n, b, d, i, j, c int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&1 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = int32(uint32(e) >> 3)
	switch f {
	case 0:
		c = f
		goto a
	case 1:
		goto c
	default:
	}
	n = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	return n
a:
	return c
b:
	b = m.Env.PyNumber_Index(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	return -1
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e&2 != 0 {
		goto e
	}
	h = g
f:
	return h
e:
	h = 0 - g
	goto f
d:
	d = Fn5330(m, b)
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
	goto a
}
func Fn5346(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, c, d, e, h, i, j, k, l, f int32
	_ = l
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if d == 0 {
		goto a
	}
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e != 0 {
		f = e
		goto b
	}
	Fn5344(m)
	a = m.M
c:
	f = 0
b:
	m.G0 = b + 16
	return f
a:
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+32630, b)
	a = m.M
	goto c
}
func Fn5395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn5396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if -1 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn5397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn5489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5509(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5496(m, l0, b+12)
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
func Fn5513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[67])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+858884+f<<2)+1520))
		base.MemoryFill(m, b, int32(0), int32(76))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+858884+f<<2)+1628))
		base.MemoryFill(m, b, int32(0), int32(92))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[69])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+858884+f<<2)+1916))
		base.MemoryFill(m, b, int32(0), int32(72))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn5623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[70])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+721104, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5636(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5740(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[71])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+722512, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5789(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5822(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5837(m, l0, b+12)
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
func Fn5890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+724208, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn5984(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5997(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn6014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6004(m, l0, b+12)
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
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+862436+f<<2)+812))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn6032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+862436+f<<2)+848))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn6038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[75])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+862436+f<<2)+884))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn6067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+726432, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+727424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, j, d, e, f, g, h, i int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, j, l0, c)
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
		}
		if l1 == 2 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
			}
		}
	}
	return b
}
func Fn6243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[78])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+728464, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6290(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn6296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn6309(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn6332(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6323(m, l0, b+12)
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
func Fn6336(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+882980+f<<2)+2780))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn6357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn6393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[80])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+731712, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn6606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6598(m, l0, b+12)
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
func Fn6633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+885956+f<<2)+1644))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn6662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[82])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+734736, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6745(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn6755(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn6790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[83])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+735888, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6865(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[84])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+736720, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6885(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn6901(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn6937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[85])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+737760, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7039(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7027(m, l0, b+12)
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
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3472))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3544))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3616))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3724))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3832))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+3868))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[92])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+889188+f<<2)+4012))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7192(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+745056, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn7231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7374(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+746848, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+748016, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+749440, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+895124+f<<2)+444))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+895124+f<<2)+480))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[99])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+895124+f<<2)+516))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn7688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+750992, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn7754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7740(m, l0, b+12)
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
func Fn7777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn7813(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[101])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+753248, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn7830(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+754384, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7940(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn7977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[103])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+755424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7984(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn7985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn7993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if 0 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn7994(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn8075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8082(m, l0, b+12)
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
func Fn8132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+4072))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+uint32(_consts[106])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+uint32(_consts[108])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[109])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+uint32(_consts[110])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+uint32(_consts[112])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897540+f<<2)+uint32(_consts[114])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn8244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[115])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+763488, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn8260(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn8360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 1 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn8406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if -1 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn8410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[116])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+764768, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn8630(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn8682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+766352, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, q, h, r, s, t, u, v, i, d, j, k, e, l, w int32
	var n, f, o, x, c, p, y int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if g == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if h&67108864 != 0 {
		r = Fn8741(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < h {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	i = 1
	if b == l1 {
		c = i
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if k < 1 {
		c = j
		goto a
	}
	e = d + 16
	l = k
e:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == l1 {
		goto f
	}
	n = l + -1
	if n == 0 {
		c = j
		goto a
	}
	e = e + 4
	l = n
	goto e
b:
	y = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return y
c:
	return p
a:
	p = c
	goto c
d:
	f = b
g:
	if f == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if o != l1 {
		f = o
		goto g
	}
	c = i
	goto a
f:
	p = 1
	goto c
h:
	x = m.G18
	c = base.B2i32(l1 == x)
	goto a
}
func Fn8783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+767616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn8856(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8847(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn8880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8872(m, l0, b+12)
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
func Fn8899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn8930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+769904, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if 0 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn8937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn8939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn8940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn9022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn9038(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9035(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, o, d int32
	_ = l
	c = 0
	e = m.G0
	b = e - 16
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if f == c {
		k = m.G5
		l = Fn9047(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G24
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+49784)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn9052(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9058(m, l0, b+12)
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
func Fn9081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+913076+f<<2)+2820))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+913076+f<<2)+2892))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn9122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[122])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+772416, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[123])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+774432, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9372(m, l0, b+12)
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
func Fn9387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+917684+f<<2)+808))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn9403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn9434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+776544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+777664, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn9612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9601(m, l0, b+12)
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
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn9676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+780144, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9729(m *base.Module) int32 {
	a := m.M
	var g, b, c, h, i, d, j, k, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = d
	if d == 0 {
		goto a
	}
	j = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	k = m.G1
	e = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131]))) = e
	if e != 0 {
		f = 0
		goto b
	}
a:
	f = -1
b:
	m.G0 = b + 16
	return f
}
func Fn9774(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+781232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+782272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+783216, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9971(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+784848, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10075(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10118(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+786880, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10221(m, l0, b+12)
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
func Fn10245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924772+f<<2)+1304))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn10252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924772+f<<2)+1340))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn10281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[139])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+789424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+790608, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+791728, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10489(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, d, e, j, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	f = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145]))) = f
	if f != 0 {
		g = 0
		goto b
	}
a:
	g = -1
b:
	m.G0 = b + 16
	return g
}
func Fn10546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[146])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+792832, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10626(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+794064, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10669(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn10691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10709(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10698(m, l0, b+12)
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
func Fn10712(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928212+f<<2)+1264))
		base.MemoryFill(m, b, int32(0), int32(76))
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn10741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928212+f<<2)+1300))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn10775(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+796848, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10824(m *base.Module) int32 {
	a := m.M
	var g, b, c, h, d, i, j, e, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	d = m.Env.PyTuple_FromArray(m, b+12, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = d
	if d == 0 {
		goto a
	}
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = m.G1
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153]))) = e
	if e != 0 {
		f = 0
		goto b
	}
a:
	f = -1
b:
	m.G0 = b + 16
	return f
}
func Fn10868(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[154])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+797920, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn10930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10919(m, l0, b+12)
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
func Fn10979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[155])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+799600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11054(m, l0, b+12)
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
func Fn11114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[156])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+802208, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11180(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 1 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11268(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[157])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+803616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11304(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11324(m, l0, b+12)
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
func Fn11347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+932868+f<<2)+704))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+932868+f<<2)+740))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11389(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+805536, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, c, k, f, b, g, h, i, j int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d < 1 {
	} else {
		e = d
		c = 0
		for {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			f = *(*int32)(unsafe.Add(a, uint32(k+c)))
			b = *(*int32)(unsafe.Add(a, uint32(f)+28))
			if l1 == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l1)))
				if 1073741823 < g {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
				}
			}
			*(*int32)(unsafe.Add(a, uint32(f)+28)) = l1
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
			j = e + -1
			if j != 0 {
				e = j
				c = c + 4
				continue
			}
			break
			break
		}
	}
	return
}
func Fn11456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11458(m, l0, b+12)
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
func Fn11477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, l2)
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn11458(m, i, b+12)
	a = m.M
	if j == -1 {
		c = e
	} else {
		k = m.G5
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if d == 0 {
			c = k
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(d)))
			l = m.G5
			if 1073741823 < f {
				c = l
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = g
				n = m.G5
				if g != 0 {
					c = n
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
					o = m.G5
					c = o
				}
			}
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933748+f<<2)+476))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11513(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+933748+f<<2)+548))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		k = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[163])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+807648, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn11558(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11562(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, l, d, e int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	c = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = m.G1
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+24889, b)
	a = m.M
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	m.Env.PyException_SetCause(m, d, c)
	a = m.M
	m.Env.PyException_SetContext(m, d, c)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, d)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn11609(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[164])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+808528, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[165])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+809360, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, j, k, l, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if b == 0 {
		f = m.Env.PyObject_Call(m, l0, l1, int32(0))
		a = m.M
		return f
	}
	g = m.G1
	h = m.Env.Py_EnterRecursiveCall(m, g+12646)
	a = m.M
	if h != 0 {
		goto a
	}
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if c != 0 {
		d = c
		goto b
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i != 0 {
		goto a
	}
	j = m.G1
	k = m.G14
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+45831)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[166])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+810192, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, q, i, r, s, t, u, v, j, d, k, e, f, l, n int32
	var g, o, w, c, p, x int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if b == l1 {
		return 1
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if i&67108864 != 0 {
		r = Fn11786(m, b, l1)
		a = m.M
		return r
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if -1 < t {
		goto b
	}
	if -1 < i {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u&1073741824 == 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if v&64 == 0 {
		goto b
	}
	j = 1
	if b == l1 {
		c = j
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= k {
		goto d
	}
	p = 0
e:
	return p
b:
	x = m.Env.PyErr_GivenExceptionMatches(m, b, l1)
	a = m.M
	return x
a:
	p = c
	goto e
c:
	g = b
f:
	if g == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if o != l1 {
		g = o
		goto f
	}
	c = j
	goto a
d:
	e = d + 16
	f = k + -1
h:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = base.B2i32(l == l1)
	if l == l1 {
		c = n
		goto a
	}
	if f != 0 {
		e = e + 4
		f = f + -1
		goto h
	}
	c = n
	goto a
g:
	w = m.G18
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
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
	b = 0
a:
	return b
}
func Fn11810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11800(m, l0, b+12)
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
func Fn11824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[167])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935412+f<<2)+1460))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935412+f<<2)+1496))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn11843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[169])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935412+f<<2)+1568))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935412+f<<2)+1604))
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		l = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
a:
	c = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto b
	}
	h = g
b:
	return h
}
func Fn11852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn11857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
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
	b = 0
a:
	return b
}
func Fn11888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, e, f, g, k, l, n, h, o, i, p, c int32
	d = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if e == d {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto a
	}
	g = 0
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[171])))
	n = m.Env.PyDict_GetItemRef(m, f, l, b+12)
	a = m.M
	if n < g {
		c = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		c = h
		goto b
	}
a:
	o = m.G1
	i = 0
	p = m.Env.PyCMethod_New(m, o+814016, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11894(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 0 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 0 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11903(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if j < 1 {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if -1 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if -1 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, h, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, l0+16, h, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
func Fn11919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, k, h, l, i, n, f, o, d, p, j, q, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	k = m.G12
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G11
	g = q
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	f = l - n
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	o = m.Env.Memcmp(m, h, i, c)
	a = m.M
	d = o
c:
	p = m.G12
	if d != 0 {
		goto g
	}
	j = b - e
h:
	if 0 < j {
		g = p
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	j = d
	goto h
}
func Fn11920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, h, k, l, f, n, d, o, i, p, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto d
	}
	c = e
e:
	if c != 0 {
		goto f
	}
	j = m.G12
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G11
	g = p
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = k - l
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	n = m.Env.Memcmp(m, h, l1+16, c)
	a = m.M
	d = n
c:
	o = m.G12
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if 0 < i {
		g = o
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	i = d
	goto h
}
