//go:build !arm64 && !amd64

package p161

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p160"
	"unsafe"
)

func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn349(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[2])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+884724+f<<2)+1532))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[3])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn349(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+884724+f<<2)+1568))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn465(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+888548+f<<2)+uint32(_consts[7])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+888548+f<<2)+uint32(_consts[10])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1060(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn1142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1172(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1299(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1301(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1375(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1421(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1638(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1710(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[13]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+901460+d<<2+1676))) = l0
	return
}
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+901460+f<<2)+888))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn1731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+924))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[18])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[19])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1140))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1938(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+903492+f<<2)+616))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn1967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn1969(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2082(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[23])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+904228+f<<2)+880))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2250(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2450(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[24]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+905908+d<<2)+uint32(_consts[25]))) = l0
	return
}
func Fn2542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[27])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+3964))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[29])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[30])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[33])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[36])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[37])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[38])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[39])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[42])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[43])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[45])))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn2768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[47])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[48])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[51])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[54])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[55])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+905908+f<<2)+uint32(_consts[57])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn2859(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3114(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3325(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3381(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	c = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return c
}
func Fn3550(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[59])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914116+f<<2)+2204))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[60])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[61])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914116+f<<2)+2348))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn3575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2384))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3767(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3769(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3815(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3866(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn3916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[64])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[65])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[65]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2280))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2388))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2496))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4115(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[71])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+917876+f<<2)+2604))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[73]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2676))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2820))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4055(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[77])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[77]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917876+g<<2)+2964))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[78])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[79])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+1652))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[80])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+1724))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[82])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2084))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[84])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2264))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[86])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2372))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[88])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[89])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2516))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[90])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[91])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2552))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2588))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn4614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[94])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2624))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[96])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[97])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2660))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[98])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+921012+f<<2)+2696))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn4656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn4781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[101])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn4945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+2044))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924980+f<<2)+2080))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924980+f<<2)+2152))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[108])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924980+f<<2)+2188))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924980+f<<2)+2224))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+924980+f<<2)+2296))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5402(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+927716+g<<2)+440))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+928276+g<<2)+1220))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5568(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1256))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1292))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1328))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1364))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1400))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1508))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+928276+g<<2)+1544))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[132])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1580))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1616))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1652))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5557(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+928276+f<<2)+1688))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, o, p, f, q, g, r, s, d, h int32
	var i int32
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if c != 0 {
		goto a
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 66154
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+76502, b)
	a = m.M
b:
	h = m.G1
	Fn5495(m, h+114325, 152, h+1007)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	d = r
e:
	if d != 0 {
		i = d
		goto c
	}
	goto b
d:
	s = m.Env.PyObject_GetAttr(m, c, f)
	a = m.M
	d = s
	goto e
}
func Fn5760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5813(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+930052+g<<2)+780))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5813(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[144]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+930052+g<<2)+924))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn5853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5813(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+930052+f<<2)+1068))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn5887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5889(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn5953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6134(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[148])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+956))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6382(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[150])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+1824))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[151])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6382(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[152])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+1968))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6382(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[154])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+2004))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[155])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6649(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[156])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935620+f<<2)+1152))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[157])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6649(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[158])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+935620+g<<2)+1224))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6649(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[160])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935620+f<<2)+1296))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn6708(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn6753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, j, b, k, d, e, l, n, o, p, q, r, s, t, f, g int32
	var u int32
	var v, w, h, i int64
	var x float64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = m.G36
	if c != j {
		r = m.G35
		if c != r {
			t = m.Env.PyNumber_InPlaceSubtract(m, l0, l1)
			a = m.M
			return t
		}
		x = *(*float64)(unsafe.Add(a, uint32(l0)+8))
		s = m.Env.PyFloat_FromDouble(m, base.F64_add(x, float64(-1)))
		a = m.M
		return s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		d = b & 2
		e = int32(uint32(b) >> 3)
		if e == 1 {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if d != 0 {
				g = 0 - f
			} else {
				g = f
			}
			u = m.Env.PyLong_FromLong(m, g+-1)
			a = m.M
			return u
		}
		if e != 2 {
			n = m.G36
			o = *(*int32)(unsafe.Add(a, uint32(n)+48))
			p = *(*int32)(unsafe.Add(a, uint32(o)+4))
			q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
			a = m.M
			return q
		}
		v = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
		w = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		h = v<<30 | w
		if d != 0 {
			i = 0 - h
		} else {
			i = h
		}
		l = m.Env.PyLong_FromLongLong(m, i+-1)
		a = m.M
		return l
	}
	k = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	return k
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6911(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+937076+d<<2+2812))) = l0
	return
}
func Fn6938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[163])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1632))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1920))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn7023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+937076+f<<2)+2244))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7031(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, e, l, f, g, c, h, i, n, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
	} else {
		l = m.G5
		*(*int32)(unsafe.Add(a, uint32(l))) = e + 1
	}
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
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < i {
	} else {
		n = m.G5
		*(*int32)(unsafe.Add(a, uint32(n))) = i + 1
	}
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn7073(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[168])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7433(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+941220+f<<2)+840))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn7487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8019(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944804+f<<2)+1592))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[172])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8019(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1772))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn8115(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, o, p, f, q, g, r, s, d, h int32
	var i int32
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c != 0 {
		goto a
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 66154
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+76502, b)
	a = m.M
b:
	h = m.G1
	Fn7957(m, h+113817, 311, h+1407)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	d = r
e:
	if d != 0 {
		i = d
		goto c
	}
	goto b
d:
	s = m.Env.PyObject_GetAttr(m, c, f)
	a = m.M
	d = s
	goto e
}
func Fn8162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, o, p, f, q, g, r, s, d, h int32
	var i int32
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c != 0 {
		goto a
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 66154
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+76502, b)
	a = m.M
b:
	h = m.G1
	Fn7957(m, h+113704, 312, h+1407)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[175])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	d = r
e:
	if d != 0 {
		i = d
		goto c
	}
	goto b
d:
	s = m.Env.PyObject_GetAttr(m, c, f)
	a = m.M
	d = s
	goto e
}
func Fn8173(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, e, l, n, o, p, f, q, g, r, s, d, h int32
	var i int32
	_ = o
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c != 0 {
		goto a
	}
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 66154
	l = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, e+76502, b)
	a = m.M
b:
	h = m.G1
	Fn7957(m, h+113589, 402, h+1407)
	a = m.M
	i = 0
c:
	m.G0 = b + 16
	return i
a:
	p = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[174])))
	q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if g == 0 {
		goto d
	}
	r = m.T0[g].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	d = r
e:
	if d != 0 {
		i = d
		goto c
	}
	goto b
d:
	s = m.Env.PyObject_GetAttr(m, c, f)
	a = m.M
	d = s
	goto e
}
func Fn8193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn8201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8280(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, k, d, l, n, o, e, p, q, r, s, f, g, h int32
	var t, i int32
	_ = r
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if n&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	t = m.T0[l].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, k, h, g, l3)
	a = m.M
	i = t
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 10902
		p = m.G10
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+30134, b)
		a = m.M
		i = 0
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = s
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[177])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+949332+f<<2)+2052))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[179])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+949332+f<<2)+2088))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn8738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn9098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[181])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+952004+f<<2)+uint32(_consts[183])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn9133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+952004+f<<2)+uint32(_consts[186])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[188])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+952004+f<<2)+uint32(_consts[189])))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn9180(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn9237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9521(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9677(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9679(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9888(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9968(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn9970(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[190])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10082(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[191])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1392))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn10089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[192])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10082(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[193])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961508+f<<2)+1572))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn10117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10082(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[195])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+961508+f<<2)+1608))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn10186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10188(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn10341(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10872(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10882(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10859(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+966420+f<<2)+3116))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn10912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn10941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn11591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11586(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+973220+g<<2)+736))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn11828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11761(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+974084+f<<2)+2564))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn11858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn11860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn12063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[204])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn12378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12557(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12752(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12867(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, e, o, f, p, q, r, s int32
	var g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[205])))
	k = m.G8
	c = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if j != c {
		goto b
	}
	e = 24
c:
	o = m.G8
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if f == 0 {
		goto a
	}
	p = m.G8
	q = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, d, -2147483645, 0)
	a = m.M
	g = q
d:
	m.G0 = b + 16
	return g
a:
	r = m.G8
	s = m.Env.PyObject_VectorcallDict(m, r, d, int32(-2147483645), int32(0))
	a = m.M
	g = s
	goto d
b:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if l&8 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = n
	goto c
}
func Fn12948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn12950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13022(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[206])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13251(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1876))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn13316(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13318(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn13882(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, j, d, i int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	}
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	if 79 < d {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[208]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(i+989924+d<<2+3248))) = l0
	return
}
func Fn13898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[209])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13893(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[210])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+1960))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn13950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[211])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13893(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2320))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn13983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[213])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13893(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[214])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989924+f<<2)+2536))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn13995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[215])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13893(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[216])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 20 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+989924+f<<2)+2608))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(b))) = i
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	g = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if g == c {
		h = c
		goto d
	}
	h = g
d:
	return h
}
func Fn14000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[217])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn13893(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 24 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2644))
		d = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	c = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if h == c {
		i = c
		goto d
	}
	i = h
d:
	return i
}
func Fn14002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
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
	b = 0
a:
	return b
}
func Fn14054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&4 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19302)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25562, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
func Fn14056(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, h, i, j, k, l, n, b, o, p, q, r, e, c, f, g int32
	_ = r
	d = m.G5
	if l1 == 0 {
		b = d
		goto a
	}
	h = m.G5
	if l1 == h {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if j&32 != 0 {
		b = l1
		goto a
	}
	k = m.G1
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+19051)
	a = m.M
	return -1
a:
	o = m.G1
	p = m.G16
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = m.Env.PyErr_WarnEx(m, q, o+25465, int32(1))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	return 0
}
