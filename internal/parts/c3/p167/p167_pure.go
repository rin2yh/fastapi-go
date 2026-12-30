//go:build !arm64 && !amd64

package p167

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p166"
	"unsafe"
)

func Fn264(m *base.Module, l0 int32, l1 int32) {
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
func Fn303(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+834468+f<<2)+2132))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn506(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+149 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn534(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn633(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+192 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2248))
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
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2284))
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
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+837332+f<<2)+2320))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2428))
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
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2464))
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
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[6])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2500))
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
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[7]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+837332+g<<2)+2536))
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
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn715(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn840(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+338 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn868(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+840532+g<<2)+3704))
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
func Fn1136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1143(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn1343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1385(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn1387(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+844772+g<<2)+1512))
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
func Fn1423(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn1425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1430(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1578(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+773 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn1600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2724))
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
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2760))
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
func Fn1615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2832))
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
func Fn1620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2868))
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
func Fn1625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2904))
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
func Fn1630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+846420+g<<2)+2940))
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
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn1654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1659(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+849524+f<<2)+2416))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn1914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn1921(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn2058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2130(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2217(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, h, b, d, e, i, j, f, k, l, g int32
	c = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	d = b | 4
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if i&8 == c {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e)+28))
	f = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if f == 0 {
		goto a
	}
	k = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = k
b:
	m.G0 = b + 16
	return g
a:
	l = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = l
	goto b
}
func Fn2360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2415(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2418(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+1254 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+854276+g<<2)+uint32(_consts[18])))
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
func Fn2446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2453(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2667(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2839(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+1523 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn2862(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+860340+g<<2)+3424))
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
func Fn2885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn2887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn2892(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn2945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, e, g, h, i, j int32
	var k float64
	if l0 == l1 {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G12
	if c != f {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto c
	}
	return b & 1
b:
	h = m.G34
	if c != h {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	return base.F64_eq(k, base.F64_convert_i32_s(l2))
c:
	d = b & 2
	if -1 < l2 {
		goto e
	}
	if d != 0 {
		e = 1
		goto a
	}
	return 0
a:
	if b&-8 == 8 {
		goto f
	}
	return 0
e:
	if d == 0 {
		e = l2
		goto a
	}
	return 0
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(g == e)
d:
	i = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	j = Fn2917(m, i)
	a = m.M
	return j
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3001(m *base.Module, l0 int32) int32 {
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
	k = m.G12
	if j == k {
		c = b
		goto a
	}
	l = Fn3013(m, b)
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
	p = m.G15
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.Env.PyErr_SetString(m, q, o+64093)
	a = m.M
	c = h
	goto a
}
func Fn3055(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, b, f, g, h, i, j, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(c)+40))
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
		if b == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
			} else {
				g = f + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = g
				if g != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		}
		h = m.G5
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < i {
			k = h
		} else {
			j = m.G5
			*(*int32)(unsafe.Add(a, uint32(j))) = i + 1
			k = j
		}
		return k
	}
	e = m.G1
	Fn2794(m, e+39089, 1997, e+779)
	a = m.M
	return 0
}
func Fn3080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn3084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3119(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3126(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn3210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3225(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+1742 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn3246(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3322(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, f, g, c, h, i, j, k int32
	var l, e, b float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = m.G34
	if d != f {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = l
a:
	k = m.Env.PyFloat_FromDouble(m, base.F64_add(l2, b))
	a = m.M
	return k
b:
	g = m.G12
	if d != g {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&1 != 0 {
		b = float64(0)
		goto a
	}
	if 15 < uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = base.F64_convert_i32_s(h * (1 - c&2))
	goto a
c:
	j = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	return j
d:
	e = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		b = float64(-1)
		goto a
	}
	return 0
}
func Fn3370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3375(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+1792 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn3386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+865604+g<<2)+2164))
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
func Fn3403(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3410(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn3438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn3496(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, k, l, d, n, e, o, f, p, q, g, r, h int32
	i = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto a
	}
	k = m.G35
	l = m.G5
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if k != d {
		h = d
		goto b
	}
	n = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e {
		goto a
	}
	o = m.G35
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	if f != 0 {
		goto a
	}
	p = m.G35
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a:
	q = m.G1
	g = 0
	r = m.G5
	Fn3438(m, l0, r, q+99495, g)
	a = m.M
	h = g
b:
	return h
}
func Fn3498(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, f, g, c, h, i, j, k int32
	var l, e, b float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G34
	if d != f {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	b = l
a:
	k = m.Env.PyFloat_FromDouble(m, base.F64_add(l2, b))
	a = m.M
	return k
b:
	g = m.G12
	if d != g {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c&1 != 0 {
		b = float64(0)
		goto a
	}
	if 15 < uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = base.F64_convert_i32_s(h * (1 - c&2))
	goto a
c:
	j = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	return j
d:
	e = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		b = float64(-1)
		goto a
	}
	return 0
}
func Fn3508(m *base.Module, l0 int32, l1 int32, l2 float64) int32 {
	a := m.M
	var d, f, g, c, h, i, j, k int32
	var l, e, b float64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = m.G34
	if d != f {
		goto b
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	b = l
a:
	k = m.Env.PyFloat_FromDouble(m, base.F64_sub(l2, b))
	a = m.M
	return k
b:
	g = m.G12
	if d != g {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&1 != 0 {
		b = float64(0)
		goto a
	}
	if 15 < uint32(c) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = base.F64_convert_i32_s(h * (1 - c&2))
	goto a
c:
	j = m.Env.PyNumber_Subtract(m, l0, l1)
	a = m.M
	return j
d:
	e = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(e, float64(-1)) != 0 {
		b = e
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		b = float64(-1)
		goto a
	}
	return 0
}
func Fn3561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, j, d, e, f, g, h, i int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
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
			if l1 == 1 {
			} else {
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
		}
	}
	return b
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+867892+f<<2)+1020))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn3608(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3615(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3725(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3795(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3869(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, d, l, e, n, f, o, p, q, g int32
	h = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = *(*int32)(unsafe.Add(a, uint32(i)+48))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto a
	}
	j = m.G35
	k = m.G5
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if j != d {
		g = d
		goto b
	}
	l = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < e {
		goto a
	}
	n = m.G35
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = f
	if f != 0 {
		goto a
	}
	o = m.G35
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a:
	p = m.G1
	q = m.G5
	Fn3845(m, l0, q, p+99495)
	a = m.M
	g = 0
b:
	return g
}
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn3914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn3949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3951(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn3976(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn3981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn4058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, g, b, h, i, j, k, l, n, o, p, d, a, q int32
	e = m.G5
	if l1 != e {
		goto c
	}
	f = m.G5
	g = m.G9
	if l0 != f {
		goto a
	}
	a = g
b:
	return a
a:
	q = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	c = m.M
	return q
c:
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	h = m.G34
	if b == h {
		goto a
	}
	i = m.G12
	if b != i {
		goto d
	}
	j = m.G9
	if l0 == l1 {
		a = j
		goto b
	}
	goto a
d:
	k = m.G14
	if b != k {
		goto a
	}
	l = m.G9
	if l0 == l1 {
		a = l
		goto b
	}
	n = m.G10
	o = m.G9
	p = m.Env.PyUnicode_Equal(m, l0, l1)
	c = m.M
	if p != 0 {
		goto e
	}
	d = n
f:
	a = d
	goto b
e:
	d = o
	goto f
}
func Fn4113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4118(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+2137 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn4154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+871764+g<<2)+3180))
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
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+871764+f<<2)+3252))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn4182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4189(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, c, d, e, f int32
	if l2 == 0 {
		goto b
	}
	b = m.Env.PyDict_Size(m, l2)
	a = m.M
	if b < 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if h&4 != 0 {
		goto b
	}
	i = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if i == 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
c:
	d = m.G1
	Fn4283(m)
	a = m.M
	Fn4056(m, d+65281, 839, d+2134)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	return 0
}
func Fn4284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, c, d, e, f int32
	if l2 == 0 {
		goto b
	}
	b = m.Env.PyDict_Size(m, l2)
	a = m.M
	if b < 0 {
		goto a
	}
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if h&4 != 0 {
		goto b
	}
	i = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if i == 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
c:
	d = m.G1
	Fn4283(m)
	a = m.M
	Fn4056(m, d+65281, 843, d+2134)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if f != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	return 0
}
func Fn4389(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn4476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn4505(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+2376 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn4534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4536(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4541(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn4690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4697(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4744(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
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
func Fn4770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4772(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+878964+g<<2)+488))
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
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4825(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4892(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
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
	Fn4893(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn4894(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[29])))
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
func Fn4904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn4898(m, l0, l1, c+12)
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
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	d = 0
	Fn4905(m, b, base.B2i32(k == l), d)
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
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn4928(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn4938(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn4898(m, d, l1, c+12)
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
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	e = 0
	Fn4905(m, b, base.B2i32(l == n), e)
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
func Fn4999(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5006(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5083(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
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
func Fn5108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5145(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5150(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5208(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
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
func Fn5232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+882340+g<<2)+460))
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
func Fn5274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5276(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5281(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5351(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10461)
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
func Fn5356(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5437(m *base.Module, l0 int32) int32 {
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
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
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
func Fn5462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetString(m, j, h+10505)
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
func Fn5488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883476+f<<2)+2760))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn5508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+883476+g<<2)+2904))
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
func Fn5532(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5746(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn5786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn5806(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[39])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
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
func Fn5848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+886932+g<<2)+1112))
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
func Fn5879(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5947(m *base.Module, l0 int32, l1 int32) int32 {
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
		if l1 == 1 {
		} else {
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
	}
	return b
}
func Fn5986(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6048(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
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
func Fn6092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+888628+g<<2)+664))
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
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+888628+f<<2)+772))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn6133(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn6207(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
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
func Fn6258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+889492+g<<2)+872))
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
func Fn6263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+889492+g<<2)+908))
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
func Fn6287(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6350(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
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
func Fn6415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+890484+g<<2)+1008))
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
func Fn6439(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn6506(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54])))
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
func Fn6551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+891588+g<<2)+564))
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
func Fn6558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+891588+f<<2)+600))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn6563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+891588+f<<2)+636))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn6587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6661(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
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
func Fn6704(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+3600 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn6715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1036))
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
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1072))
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
func Fn6730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+892308+f<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn6735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1180))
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
func Fn6745(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+892308+g<<2)+1252))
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
func Fn6769(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, l, d, n, o, p, e, q, b int32
	var r float64
	f = m.G9
	if l0 == l1 {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = m.G12
	if c != g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = m.G10
	if h&-6 != 8 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	k = m.G10
	l = m.G9
	if j == 206 {
		goto c
	}
	d = k
d:
	return d
a:
	return b
b:
	n = m.G34
	if c != n {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	o = m.G10
	p = m.G9
	if base.F64_eq(r, float64(206)) != 0 {
		goto f
	}
	e = o
g:
	return e
c:
	d = l
	goto d
e:
	q = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	b = q
	goto a
f:
	e = p
	goto g
}
func Fn6851(m *base.Module, l0 int32) int32 {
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
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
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
func Fn6920(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6966(m *base.Module, l0 int32) int32 {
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
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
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
func Fn7036(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7084(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn7088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7113(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[69])))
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
	Fn7114(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn7115(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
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
func Fn7126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn7119(m, l0, l1, c+12)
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
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	d = 0
	Fn7127(m, b, base.B2i32(k == l), d)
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
func Fn7159(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn7119(m, d, l1, c+12)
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
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[69])))
	e = 0
	Fn7127(m, b, base.B2i32(l == n), e)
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
func Fn7203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+894756+f<<2)+1708))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn7233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+894756+g<<2)+1924))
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
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+894756+g<<2)+1960))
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
func Fn7262(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7315(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, d, e, f, k, l, g, h, i, b int32
	j = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	if c == 0 {
		goto b
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+894756+e<<2+2028)))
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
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
func Fn7386(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[77])))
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
	Fn7387(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn7388(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[79])))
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
func Fn7399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn7392(m, l0, l1, c+12)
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
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	d = 0
	Fn7400(m, b, base.B2i32(k == l), d)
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
func Fn7434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn7392(m, d, l1, c+12)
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
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77])))
	e = 0
	Fn7400(m, b, base.B2i32(l == n), e)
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
func Fn7469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2332))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn7474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2368))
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
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2404))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn7484(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[83]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2440))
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
func Fn7514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2656))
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
func Fn7535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[85])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2800))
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
func Fn7540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+897476+f<<2)+2836))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn7546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+897476+g<<2)+2872))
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
func Fn7575(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn7632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn7760(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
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
func Fn7813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2504))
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
func Fn7818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2540))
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
func Fn7829(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2612))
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
func Fn7834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2648))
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
func Fn7839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2684))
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
func Fn7849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[95]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2756))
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
func Fn7854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2792))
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
func Fn7859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2828))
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
func Fn7864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2864))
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
func Fn7874(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+2936))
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
func Fn7895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+3080))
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
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[101])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901156+g<<2)+3152))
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
func Fn7934(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8110(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[103])))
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
func Fn8166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+904436+g<<2)+1108))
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
func Fn8190(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8284(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8364(m *base.Module, l0 int32) {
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
	i = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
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
	Fn8365(m, l0)
	a = m.M
	m.Env.PyObject_GC_Del(m, l0)
	a = m.M
c:
	return
}
func Fn8366(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, j, k, b, c int32
	if l0 == 0 {
		goto a
	}
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	if e == f {
		goto b
	}
a:
	g = m.G1
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetString(m, i, g+54697)
	a = m.M
	return 0
b:
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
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
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, b, j, k, l, d, e, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	i = Fn8370(m, l0, l1, c+12)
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
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[105])))
	d = 0
	Fn8378(m, b, base.B2i32(k == l), d)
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
func Fn8410(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, j, b, k, l, n, e, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = Fn8370(m, d, l1, c+12)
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
	n = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
	e = 0
	Fn8378(m, b, base.B2i32(l == n), e)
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
func Fn8437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1048))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn8444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1084))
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
func Fn8449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1120))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn8464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[111])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1228))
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
func Fn8469(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[112]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1264))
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
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1300))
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
func Fn8479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1336))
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
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1444))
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
func Fn8499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906820+f<<2)+1480))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn8509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+906820+g<<2)+1552))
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
func Fn8533(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8639(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+4802 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn8681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8716(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8782(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+4877 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn8810(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn8834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn8919(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn8921(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, g, b, h, i, j, k, l, n, o, p, d, a, q int32
	e = m.G5
	if l1 != e {
		goto c
	}
	f = m.G5
	g = m.G9
	if l0 != f {
		goto a
	}
	a = g
b:
	return a
a:
	q = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	c = m.M
	return q
c:
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	h = m.G34
	if b == h {
		goto a
	}
	i = m.G12
	if b != i {
		goto d
	}
	j = m.G9
	if l0 == l1 {
		a = j
		goto b
	}
	goto a
d:
	k = m.G14
	if b != k {
		goto a
	}
	l = m.G9
	if l0 == l1 {
		a = l
		goto b
	}
	n = m.G10
	o = m.G9
	p = m.Env.PyUnicode_Equal(m, l0, l1)
	c = m.M
	if p != 0 {
		goto e
	}
	d = n
f:
	a = d
	goto b
e:
	d = o
	goto f
}
func Fn8968(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+4947 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn8991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[118]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2384))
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
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2420))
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
func Fn9003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[120]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2456))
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
func Fn9009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+912356+g<<2)+2492))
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
func Fn9033(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9249(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn9341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn9345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+915940+g<<2)+3224))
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
func Fn9399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+915940+f<<2)+3260))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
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
func Fn9423(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, b, d, e, g, h, i, j int32
	var k float64
	if l0 == l1 {
		return 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G12
	if c != f {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2 != 0 {
		goto c
	}
	return b & 1
b:
	h = m.G34
	if c != h {
		goto d
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	return base.F64_eq(k, base.F64_convert_i32_s(l2))
c:
	d = b & 2
	if -1 < l2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	return 0
a:
	if b&-8 == 8 {
		goto g
	}
	return 0
f:
	e = 0 - l2
	goto a
e:
	if d == 0 {
		e = l2
		goto a
	}
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	return base.B2i32(g == e)
d:
	i = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	j = Fn9466(m, i)
	a = m.M
	return j
}
func Fn9658(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+972))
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
func Fn9770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+1008))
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
func Fn9775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+920356+g<<2)+1044))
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
func Fn9799(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn9828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn9909(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10021(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+5535 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn10036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[127])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+2940))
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
func Fn10047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[128]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+3012))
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
func Fn10058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+922708+g<<2)+3084))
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
func Fn10093(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn10123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, i, j, k, l, n, o, p, f, q, g int32
	_ = q
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		goto a
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0, j, l1)
	a = m.M
	g = k
b:
	m.G0 = b + 16
	return g
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	n = m.G1
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if l1 != 0 {
		goto c
	}
	f = 36157
d:
	q = m.Env.PyErr_Format(m, p, n+f, b)
	a = m.M
	g = -1
	goto b
c:
	f = 7151
	goto d
}
func Fn10269(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var e, f, g, b, h, i, j, k, l, n, o, p, d, a, q int32
	e = m.G5
	if l1 != e {
		goto c
	}
	f = m.G5
	g = m.G9
	if l0 != f {
		goto a
	}
	a = g
b:
	return a
a:
	q = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	c = m.M
	return q
c:
	b = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	h = m.G34
	if b == h {
		goto a
	}
	i = m.G12
	if b != i {
		goto d
	}
	j = m.G9
	if l0 == l1 {
		a = j
		goto b
	}
	goto a
d:
	k = m.G14
	if b != k {
		goto a
	}
	l = m.G9
	if l0 == l1 {
		a = l
		goto b
	}
	n = m.G10
	o = m.G9
	p = m.Env.PyUnicode_Equal(m, l0, l1)
	c = m.M
	if p != 0 {
		goto e
	}
	d = n
f:
	a = d
	goto b
e:
	d = o
	goto f
}
func Fn10275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn10280(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10323(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+5720 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn10339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+925972+g<<2)+2628))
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
func Fn10368(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn10537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10673(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+5886 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn10713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+929236+g<<2)+1824))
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
func Fn10742(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10754(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn10887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn10944(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+6060 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn10955(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[134])))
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
func Fn10966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[136])))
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
func Fn10972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[137])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[138])))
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
func Fn10983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[140])))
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
func Fn10988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[142])))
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
func Fn10999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931188+g<<2)+uint32(_consts[144])))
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
func Fn11029(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, f, b, g, d, e, h, i, j, k, l, n, o, p, q int32
	_ = q
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(c)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(g)
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	if l3 == c {
	} else {
		if d&255 != 0 {
			e = 2
		} else {
			e = 1
		}
		h = 61
		*(*uint8)(unsafe.Add(a, uint32(b+12+e))) = uint8(h)
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = m.G15
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	q = m.Env.PyErr_Format(m, p, n+99970, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn11137(m *base.Module, l0 int32) int32 {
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
	k = m.G12
	if j == k {
		c = b
		goto a
	}
	l = Fn11138(m, b)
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
	p = m.G15
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	m.Env.PyErr_SetString(m, q, o+64093)
	a = m.M
	c = h
	goto a
}
func Fn11231(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, k, l, d, n, e, o, f, p, q, g, r, h int32
	i = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b = *(*int32)(unsafe.Add(a, uint32(j)+48))
	if b == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c == 0 {
		goto a
	}
	k = m.G35
	l = m.G5
	d = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l0, l)
	a = m.M
	if k != d {
		h = d
		goto b
	}
	n = m.G35
	e = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < e {
		goto a
	}
	o = m.G35
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	if f != 0 {
		goto a
	}
	p = m.G35
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
a:
	q = m.G1
	g = 0
	r = m.G5
	Fn11088(m, l0, r, q+99495, g)
	a = m.M
	h = g
b:
	return h
}
func Fn11340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+936740+g<<2)+1520))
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
func Fn11364(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11488(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11512(m *base.Module) int32 {
	a := m.M
	var h, b, c, i, j, e, d, k, l, f, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = e
	if e == 0 {
		goto a
	}
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[151]))) = f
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
func Fn11564(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+6422 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn11599(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, c, b, j, f, d, g, e, h, k int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	c = i
a:
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	if b == 0 {
		goto b
	}
	j = m.G5
	if b != j {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if f != 0 {
		c = f
		goto a
	}
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = d
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = e
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
e:
	k = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	return
}
func Fn11641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn11676(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+696))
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
func Fn11765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[153]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+732))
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
func Fn11770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, d, n, h, i int32
	var c int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+939764+g<<2)+768))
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
func Fn11794(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11898(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, i, j, k, b, c, d, l, n int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+196))
	if f == 0 {
		goto a
	}
	g = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if g != 0 {
		goto a
	}
	h = m.G2
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if j != h+6596 {
		goto a
	}
	k = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[n].(func(*base.Module, int32))(m, l0)
	a = m.M
c:
	return
}
func Fn11914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, e, k, f, g, b, l, c, n, h, i int32
	var d int64
	_ = l
	j = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	if e < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+940628+g<<2)+812))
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
func Fn11938(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
