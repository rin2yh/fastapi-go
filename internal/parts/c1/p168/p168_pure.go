//go:build !arm64 && !amd64

package p168

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p167"
	"unsafe"
)

func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn302(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn548(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+878996+f<<2)+2944))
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
func Fn567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+878996+f<<2)+3016))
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
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+878996+f<<2)+3124))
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
func Fn624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn626(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+882804+f<<2)+736))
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
func Fn918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn937(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[5])))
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
func Fn1061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[7])))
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
func Fn1076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[9])))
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
func Fn1081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[11])))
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
func Fn1086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[13])))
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
func Fn1106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[15])))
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
func Fn1111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[17])))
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
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[19])))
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
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[21])))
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
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1140(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1594(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn1936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2113(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2211(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+896388+f<<2)+1384))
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
func Fn2369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2371(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897956+f<<2)+1668))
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
func Fn2564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+900372+f<<2)+2592))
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
func Fn2900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn2921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3191(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[25])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+903620+f<<2)+708))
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
func Fn3215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3235(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3319(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+904468+f<<2)+1428))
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
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3374(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3464(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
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
func Fn3491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906260+f<<2)+708))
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
func Fn3544(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907284+f<<2)+760))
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
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907284+f<<2)+796))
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
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907284+f<<2)+832))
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
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+907284+f<<2)+868))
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
func Fn3698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+908244+f<<2)+1820))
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
func Fn3851(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn3964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn3982(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4015(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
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
func Fn4039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4041(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4076(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4130(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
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
func Fn4162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4182(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if e != 0 {
		goto b
	}
	f = Fn4178(m, l0)
	a = m.M
	if f != 0 {
		return 0
	}
b:
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	b = m.Env.X_PyObject_GC_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
c:
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
a:
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn4230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4305(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[40])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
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
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912500+f<<2)+728))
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
func Fn4355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912500+f<<2)+764))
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
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912500+f<<2)+800))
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
func Fn4365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+912500+f<<2)+836))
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
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4384(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4485(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[46])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+913428+f<<2)+880))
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
func Fn4516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn4619(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48])))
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
func Fn4652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, b, c, d int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if e != 0 {
		goto b
	}
	f = Fn4669(m, l0)
	a = m.M
	if f != 0 {
		return 0
	}
b:
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	b = m.Env.X_PyObject_GC_New(m, h)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
c:
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
a:
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3572))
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
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3680))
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
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn4876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5130(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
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
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5157(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5328(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, d, e, j, f, g int32
	var k int64
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	d = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = f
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
func Fn5347(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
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
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5513(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn5972(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6082(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6141(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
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
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6214(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6219(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6287(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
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
func Fn6311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6363(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6370(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6442(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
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
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6468(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6526(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6586(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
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
func Fn6610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6652(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6706(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6719(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6765(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6772(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6854(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6886(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn6959(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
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
func Fn6986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7057(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7062(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7187(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7189(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7194(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7283(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G26
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+60099)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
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
func Fn7309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7410(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7415(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7558(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7583(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7746(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7751(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn7970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn7972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8086(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8419(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8431(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8563(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8570(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8863(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8876(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn8939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn8946(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8958(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9039(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9139(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9141(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9189(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9206(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9453(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9458(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9586(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9661(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9728(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9733(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn9988(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10306(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10329(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, d, e, j, f, g int32
	var k int64
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	d = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = d
	if d == 0 {
		goto a
	}
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77]))) = f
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
func Fn10380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10387(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10484(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10561(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10604(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10609(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10623(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10695(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10766(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10773(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10789(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11040(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11362(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11473(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11478(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11572(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11574(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11579(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11688(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11726(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn11873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn11918(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn12021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12028(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn12190(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12230(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
func Fn12321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12911)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, i, j, c, b, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if g&16 != 0 {
		goto c
	}
b:
	h = m.G1
	i = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+12867)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	return 0
}
func Fn12328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, b, g, h, i, c, j, p, k, l, q, n, r, d int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != o {
		d = e
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g = 2
		h = 7
		i = int32(uint32(b)>>(uint(g)%32)) & h
		c = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if i != int32(uint32(c)>>(uint(g)%32))&h {
			d = e
		} else {
			if b&32 == 0 {
				p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
				k = p
			} else {
				if b&64 != 0 {
					j = 20
				} else {
					j = 28
				}
				k = l0 + j
			}
			if c&32 == 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
				n = q
			} else {
				if c&64 != 0 {
					l = 20
				} else {
					l = 28
				}
				n = l1 + l
			}
			r = m.Env.Memcmp(m, k, n, i*f)
			a = m.M
			d = base.B2i32(r == 0)
		}
	}
	return d
}
