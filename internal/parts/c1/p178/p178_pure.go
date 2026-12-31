//go:build !arm64 && !amd64

package p178

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p177"
	"unsafe"
)

func Fn259(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn278(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn269(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn278(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn281(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn276(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn307(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn419(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn412(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l2)
	b = m.M
	if a != 0 {
		e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn473(m *base.Module, l0 int32) int32 {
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
		l = Fn299(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+57901)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn511(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn512(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn610(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[2])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn622(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn622(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn644(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn653(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn734(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn642(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn735(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn740(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn769(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn783(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn783(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn806(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1035(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn804(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1190(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1199(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1199(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1215(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1258(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1272(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1274(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1325(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1334(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1334(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1389(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1417(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1353(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1469(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1469(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1491(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1536(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1543(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1543(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1569(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1607(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1608(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1609(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1633(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn1634(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[14])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1568(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn1654(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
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
func Fn1657(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1665(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1665(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1686(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1727(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1738(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1726(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn1748(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn1750(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn1794(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1814(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1823(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1838(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[20])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1844(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1844(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1863(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1905(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1917(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1917(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1939(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1949(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1982(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2011(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2012(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1906(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2062(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2074(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2074(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2095(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2141(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2165(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2093(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn2206(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn2205(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2218(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2219(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2063(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2263(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2273(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2273(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2290(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2337(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2359(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2288(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn2477(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2525(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2594(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2594(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2617(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2627(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2695(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn2701(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn2583(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn2713(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn2704(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2729(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2615(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn2836(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2847(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2847(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2917(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2928(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2928(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2949(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2991(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3026(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2947(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3058(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3064(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3064(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3085(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3131(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3163(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3083(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3224(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3233(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3228(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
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
func Fn3233(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3269(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3322(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3355(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3267(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3367(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3392(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3399(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3399(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3422(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3477(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3492(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+753248, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3499(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3505(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3542(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3555(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3555(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3631(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3646(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+755888, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3680(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3576(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn3717(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3725(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3725(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3744(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3759(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[52])))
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
	p = m.Env.PyCMethod_New(m, o+757072, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3791(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3814(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3814(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3953(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3968(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[55])))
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
	p = m.Env.PyCMethod_New(m, o+761616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3981(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3845(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn4044(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4054(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4054(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4085(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4120(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4135(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+764224, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4162(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[59])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4170(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4170(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4204(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[62])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68042)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn4206(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4236(m *base.Module, l0 int32) {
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
func Fn4277(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4292(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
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
	p = m.Env.PyCMethod_New(m, o+767136, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4303(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4313(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[64])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4346(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4346(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4430(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4445(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+769616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4490(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[67])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4500(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[69])))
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
func Fn4500(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4523(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4565(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4580(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+771664, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4602(m *base.Module, l0 int32) int32 {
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
		l = Fn4515(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+57901)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn4654(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4666(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4656(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[74])))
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
func Fn4666(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4698(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[77])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68042)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[76])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn4699(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4730(m *base.Module, l0 int32) {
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
func Fn4900(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4915(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+781040, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4923(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4921(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4931(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4694(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn5070(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5080(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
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
func Fn5077(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5086(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5081(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5086(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5101(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5116(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+782592, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5144(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5120(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn5206(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5214(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+784736, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5298(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5309(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5309(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5328(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5343(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[88])))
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
	p = m.Env.PyCMethod_New(m, o+785712, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5360(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5369(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5371(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5371(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[92])))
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
func Fn5424(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5432(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5460(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+787664, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5545(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5560(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+789040, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5565(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5572(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5576(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn5577(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5593(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5609(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5603(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5615(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5615(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5634(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5666(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5681(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[99])))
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
	p = m.Env.PyCMethod_New(m, o+790624, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5715(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5723(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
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
func Fn5723(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5744(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5813(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[104])))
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
	p = m.Env.PyCMethod_New(m, o+792944, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5822(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5742(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn5851(m *base.Module, l0 int32) int32 {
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
		l = Fn5736(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+57901)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn5874(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5889(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5889(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5918(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5933(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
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
	p = m.Env.PyCMethod_New(m, o+794528, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5963(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[108])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5984(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5984(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6019(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6034(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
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
	p = m.Env.PyCMethod_New(m, o+796544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6042(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6052(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6057(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn6058(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6095(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6108(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6103(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6113(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn6108(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6114(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6129(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[113])))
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
	p = m.Env.PyCMethod_New(m, o+798096, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6228(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[114])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6258(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6258(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6295(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[117])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68042)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[116])))
	if i != j {
		goto c
	}
	k = m.G63
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G15
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn6297(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6328(m *base.Module, l0 int32) {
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
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6678(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+815600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6732(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6738(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6292(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn6952(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn7001(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7011(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7011(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7042(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7090(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7105(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121])))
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
	p = m.Env.PyCMethod_New(m, o+820352, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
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
func Fn7149(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7158(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7158(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7189(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7242(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7257(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+822976, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7272(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7188(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn7306(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7319(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7319(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7345(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7399(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[129])))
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
	p = m.Env.PyCMethod_New(m, o+825568, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7435(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7344(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn7451(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[130])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7459(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7459(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7490(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7526(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7541(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+827408, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7595(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+828256, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7602(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7605(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn7606(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7618(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7627(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7627(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7646(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7661(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+829152, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7677(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7696(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7705(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7705(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7726(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7776(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+830896, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7794(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7799(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7822(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7833(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7833(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7867(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7869(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7938(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7953(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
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
	p = m.Env.PyCMethod_New(m, o+834496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7979(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7866(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn7984(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7982(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8018(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8022(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8022(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8039(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8044(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8044(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8070(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8085(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+835952, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8103(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8111(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8105(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8151(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8162(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8162(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8196(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8306(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8321(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+841600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8337(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8334(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8358(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8193(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8428(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8436(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8436(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8453(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8487(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8502(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153])))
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
	p = m.Env.PyCMethod_New(m, o+843536, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8517(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8451(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8529(m *base.Module, l0 int32) int32 {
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
		l = Fn8445(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G34
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+57901)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn8553(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8565(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8562(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8565(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8568(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8576(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn8592(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8651(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8666(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+846608, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8671(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8682(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8830(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8843(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8835(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8852(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8843(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8870(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8987(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9002(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[159])))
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
	p = m.Env.PyCMethod_New(m, o+852272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9041(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8869(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9044(m *base.Module, l0 int32) int32 {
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
	d = Fn9042(m, b)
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
func Fn9058(m *base.Module, l0 int32) int32 {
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
	Fn9056(m)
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
	j = m.G16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+38407, b)
	a = m.M
	goto c
}
func Fn9106(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn9107(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn9108(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn9109(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn9181(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9196(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9196(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9215(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9225(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9321(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9336(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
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
	p = m.Env.PyCMethod_New(m, o+857824, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9347(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9349(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9356(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9213(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9403(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[163])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9404(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[163])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9182(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9433(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[164])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9448(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9438(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9453(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9448(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9472(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9487(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+859232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9524(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9535(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9526(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9538(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9538(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9556(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9589(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9604(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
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
	p = m.Env.PyCMethod_New(m, o+860944, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9622(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[170])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9623(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[170])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9528(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9659(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9555(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9683(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9697(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9684(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9698(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9697(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9723(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9767(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9782(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[173])))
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
	p = m.Env.PyCMethod_New(m, o+863184, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9827(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9835(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9835(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9850(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9865(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[176])))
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
	p = m.Env.PyCMethod_New(m, o+864176, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9892(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9896(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9896(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9897(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9901(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn9902(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9920(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9928(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9928(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9943(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9958(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[181])))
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
	p = m.Env.PyCMethod_New(m, o+865216, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9994(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[182])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10016(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10011(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10024(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn10016(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10017(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10041(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn10042(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10094(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10109(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[184])))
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
	p = m.Env.PyCMethod_New(m, o+868480, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10284(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10287(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10287(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10318(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10364(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10379(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[187])))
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
	p = m.Env.PyCMethod_New(m, o+871520, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10406(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10288(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn10461(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10471(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10462(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10463(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10472(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn10471(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10473(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10492(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10507(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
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
	p = m.Env.PyCMethod_New(m, o+872672, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10542(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10547(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10547(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10582(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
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
	p = m.Env.PyCMethod_New(m, o+873504, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10602(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10618(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn10605(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10620(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10619(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10620(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10639(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10654(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[196])))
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
	p = m.Env.PyCMethod_New(m, o+874544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10719(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10732(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10732(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10750(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn10760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10895(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10910(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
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
	p = m.Env.PyCMethod_New(m, o+881856, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10922(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10748(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn10940(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, e, f, n, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[200])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = Fn10941(m)
	a = m.M
	if j < d {
		g = d
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	e = l
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	n = Fn10717(m, e, b+12, -2147483647, f)
	a = m.M
	g = n
b:
	m.G0 = b + 16
	return g
}
func Fn10946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn10947(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn10948(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn10949(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn11083(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11095(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11095(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[202])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11120(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11135(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[203])))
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
	p = m.Env.PyCMethod_New(m, o+883648, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11154(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11151(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn11155(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11177(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11187(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11187(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11213(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11228(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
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
	p = m.Env.PyCMethod_New(m, o+884816, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11267(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11294(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11309(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[208])))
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
	p = m.Env.PyCMethod_New(m, o+886240, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11347(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11356(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11356(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
	g = m.Env.PyObject_GetOptionalAttr(m, f, l0, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c != 0 {
	} else {
		h = m.Env.PyErr_Occurred(m)
		a = m.M
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			i = m.G1
			j = m.G17
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+77365, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11391(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11406(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[211])))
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
	p = m.Env.PyCMethod_New(m, o+887792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11466(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11517(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11532(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[212])))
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
	p = m.Env.PyCMethod_New(m, o+890064, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11547(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11549(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11575(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11584(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11603(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11618(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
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
	p = m.Env.PyCMethod_New(m, o+891200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11656(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11666(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11696(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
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
	p = m.Env.PyCMethod_New(m, o+892240, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn11702(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn11703(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn11704(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn11710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn11711(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn11712(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn11713(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn11736(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[217])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11738(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11777(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11789(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11807(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn11949(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11964(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[219])))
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
	p = m.Env.PyCMethod_New(m, o+900320, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11982(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11980(m, b, l1)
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
	w = m.G23
	c = base.B2i32(l1 == w)
	goto a
}
func Fn12043(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11805(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12077(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn12078(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12079(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn12080(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12124(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12125(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn12126(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, l, f, h, n, d, o, i, p, g int32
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
	g = p
	goto b
f:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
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
	h = 16
	n = m.Env.Memcmp(m, l0+h, l1+h, c)
	a = m.M
	d = n
c:
	o = m.G26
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
func Fn12128(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12129(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G26
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G14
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
	p = m.G26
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
func Fn12130(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G26
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G14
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
	o = m.G26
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
func Fn12247(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[220])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12252(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12271(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12286(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[221])))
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
	p = m.Env.PyCMethod_New(m, o+901600, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+14034)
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
	k = m.G24
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+53150)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn12300(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12302(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12294(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12329(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn12350(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn12334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[222])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12352(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12351(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12387(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12402(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[223])))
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
	p = m.Env.PyCMethod_New(m, o+903184, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12420(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12406(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12452(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn12461(m, b, l1)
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
	x = m.G23
	c = base.B2i32(l1 == x)
	goto a
}
func Fn12456(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12463(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn12462(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G23
	a = base.B2i32(l1 == n)
	goto a
}
func Fn12488(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12503(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[225])))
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
	p = m.Env.PyCMethod_New(m, o+904448, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12527(m *base.Module) int32 {
	a := m.M
	var e, f, g, h, k, l, n, d, b, i, j, c int32
	e = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)+88))
	if g == e {
		c = e
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		c = e
		goto a
	}
	k = m.G15
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn12507(m, h, l)
	a = m.M
	if n != 0 {
		goto b
	}
	return -1
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(f)+88))
	b = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if d == b {
		c = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = b
	goto a
}
func Fn12538(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[226])))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = m.Env.X_PyDict_GetItem_KnownHash(m, g, l0, h)
	a = m.M
	if b == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		e = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
	return b
a:
	return e
c:
	d = m.Env.PyErr_Occurred(m)
	a = m.M
	if d == 0 {
		goto b
	}
	i = m.G20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn12539(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
