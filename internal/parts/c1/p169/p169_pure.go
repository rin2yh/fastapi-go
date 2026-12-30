//go:build !arm64 && !amd64

package p169

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p168"
	"unsafe"
)

func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	if d != 0 {
		a = d
		goto a
	}
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	h = m.G5
	if g == 0 {
		a = h
		goto a
	}
	e = 0
	i = Fn307(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	a = j
a:
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < f {
		c = a
		goto b
	}
	*(*int32)(unsafe.Add(b, uint32(a))) = f + 1
	c = a
b:
	return c
}
func Fn312(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+692144, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn333(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn384(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+693232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn426(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn433(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn431(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn458(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn462(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn463(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn538(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn533(m, l0, b+12)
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
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 120 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+878996+f<<2)+3088))
		base.MemoryFill(m, b, int32(0), int32(120))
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+878996+f<<2)+3268))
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
func Fn621(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn636(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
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
	p = m.Env.PyCMethod_New(m, o+697936, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn649(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn642(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn703(m *base.Module, l0 int32) int32 {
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
		l = Fn530(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G39
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+51096)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn741(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn742(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn743(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn798(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn813(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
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
	p = m.Env.PyCMethod_New(m, o+699552, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn862(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn874(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn869(m, l0, b+12)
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
func Fn883(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn915(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn930(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+701344, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn964(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn969(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn1006(m *base.Module, l0 int32, l1 int32) {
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
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1035(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1028(m, l0, b+12)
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
func Fn1069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	b = 0
a:
	return b
}
func Fn1101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+883668+f<<2)+uint32(_consts[8])))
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
func Fn1135(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1150(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+707984, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1243(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		d = m.Env.PyObject_VectorcallMethod(m, i, b+8, int32(-2147483646), int32(0))
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
			c = d
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
				c = d
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
				c = d
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn1443(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1458(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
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
	p = m.Env.PyCMethod_New(m, o+709440, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn1501(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn1502(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1583(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn1578(m, l0, b+12)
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
func Fn1616(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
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
	p = m.Env.PyCMethod_New(m, o+711328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1733(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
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
	p = m.Env.PyCMethod_New(m, o+712544, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1796(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1811(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+713824, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1913(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1928(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[17])))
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
	p = m.Env.PyCMethod_New(m, o+715232, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn1954(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1975(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn1977(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn2021(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2036(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+716480, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2050(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2067(m *base.Module, l0 int32, l1 int32) {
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
func Fn2090(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2105(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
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
	p = m.Env.PyCMethod_New(m, o+717360, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2140(m *base.Module, l0 int32, l1 int32) {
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
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2166(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2172(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2160(m, l0, b+12)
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
func Fn2176(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+895108+f<<2)+1176))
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
func Fn2208(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2223(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[21])))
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
	p = m.Env.PyCMethod_New(m, o+719328, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2296(m *base.Module, l0 int32, l1 int32) {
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
func Fn2309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2321(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2316(m, l0, b+12)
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
func Fn2345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2350(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2366(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2381(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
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
	p = m.Env.PyCMethod_New(m, o+721712, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2401(m *base.Module, l0 int32) int32 {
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
	d = Fn2415(m, b)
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
func Fn2409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[23])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		d = m.Env.PyObject_VectorcallMethod(m, i, b+8, int32(-2147483646), int32(0))
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
			c = d
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
				c = d
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
				c = d
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn2431(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn2430(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn2489(m *base.Module, l0 int32, l1 int32) {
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
func Fn2503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2515(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2510(m, l0, b+12)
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
func Fn2561(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2576(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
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
	p = m.Env.PyCMethod_New(m, o+724768, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2704(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2696(m, l0, b+12)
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
func Fn2748(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2763(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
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
	p = m.Env.PyCMethod_New(m, o+726928, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2813(m *base.Module, l0 int32, l1 int32) {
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
func Fn2826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2840(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2846(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn2833(m, l0, b+12)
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
func Fn2850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2897(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2912(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[26])))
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
	p = m.Env.PyCMethod_New(m, o+730432, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn2935(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn2926(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		d = m.Env.PyObject_VectorcallMethod(m, i, b+8, int32(-2147483646), int32(0))
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
			c = d
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
				c = d
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
				c = d
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 16
	return c
}
func Fn3091(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3106(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+732208, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3146(m *base.Module, l0 int32, l1 int32) {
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
func Fn3159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3171(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3166(m, l0, b+12)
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
func Fn3212(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3227(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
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
	p = m.Env.PyCMethod_New(m, o+734016, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G30
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3312(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3301(m, l0, b+12)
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
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[30])))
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
	p = m.Env.PyCMethod_New(m, o+736272, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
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
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3467(m, l0, b+12)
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
func Fn3506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn3467(m, i, b+12)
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
func Fn3522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+906260+f<<2)+672))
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
func Fn3556(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+739360, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3581(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn3585(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3586(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3636(m, l0, b+12)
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
func Fn3710(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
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
	p = m.Env.PyCMethod_New(m, o+742080, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn3723(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn3784(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn3791(m, l0, b+12)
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
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[36])))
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
	p = m.Env.PyCMethod_New(m, o+744688, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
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
	p = m.Env.PyCMethod_New(m, o+745872, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4003(m *base.Module, l0 int32, l1 int32) {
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
func Fn4016(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4018(m, l0, b+12)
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
func Fn4053(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4018(m, i, b+12)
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
func Fn4086(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+747520, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4098(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn4131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4133(m, l0, b+12)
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
func Fn4155(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+60060)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	if i != j {
		goto c
	}
	k = m.G65
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G37
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn4176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4133(m, i, b+12)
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
func Fn4191(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41])))
	if 79 < c {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(f+911108+c<<2+712))) = l0
	return
}
func Fn4201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911108+f<<2)+572))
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
func Fn4213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+911108+f<<2)+644))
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
func Fn4242(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+750400, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4253(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4263(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4262(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn4291(m *base.Module, l0 int32, l1 int32) {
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
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4318(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4308(m, l0, b+12)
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
func Fn4344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4308(m, i, b+12)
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
func Fn4394(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+752864, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4407(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn4442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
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
func Fn4460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4467(m, l0, b+12)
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
func Fn4528(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+754880, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4550(m *base.Module, l0 int32) int32 {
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
		l = Fn4464(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G39
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+51096)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn4604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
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
func Fn4620(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4634(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn4622(m, l0, b+12)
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
func Fn4645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn4646(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	if l2 != 0 {
		goto b
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+60060)
		a = m.M
		return
	}
b:
	if l1 == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	if i != j {
		goto c
	}
	k = m.G65
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetNone(m, l)
	a = m.M
	return
a:
	return
c:
	n = m.G37
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	m.Env.PyErr_SetNone(m, o)
	a = m.M
	goto a
}
func Fn4667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn4622(m, i, b+12)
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
func Fn4677(m *base.Module, l0 int32) {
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
func Fn4682(m *base.Module, l0 int32) {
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
	c = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if 79 < c {
		m.Env.PyObject_GC_Del(m, l0)
		a = m.M
		return
	}
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53]))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(f+914436+c<<2)+uint32(_consts[54]))) = l0
	return
}
func Fn4715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[55])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3644))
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
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3752))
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
func Fn4739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3860))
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
func Fn4750(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+3968))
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
func Fn4798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[59])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 104 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[60])))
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
func Fn4803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[61])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[62])))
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
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[64])))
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
func Fn4813(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[66])))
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
func Fn4818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[67])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[68])))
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
func Fn4823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[70])))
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
func Fn4828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[72])))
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
func Fn4833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+914436+f<<2)+uint32(_consts[74])))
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
func Fn4862(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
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
	p = m.Env.PyCMethod_New(m, o+764208, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn4870(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn4868(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn4884(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, c, d, j, k, l, n, e, f, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[76])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	j = m.G1
	k = Fn4885(m, j+914764)
	a = m.M
	if k < d {
		g = d
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	e = n
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	o = Fn4603(m, e, b+12, -2147483647, f)
	a = m.M
	g = o
b:
	m.G0 = b + 16
	return g
}
func Fn4942(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn5017(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5027(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn5020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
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
func Fn5063(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[79])))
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
	p = m.Env.PyCMethod_New(m, o+765760, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5131(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5133(m, l0, b+12)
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
func Fn5170(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn5133(m, i, b+12)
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
func Fn5181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+920500+f<<2)+444))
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
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+920500+f<<2)+480))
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
func Fn5215(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+767888, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5232(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn5251(m *base.Module, l0 int32, l1 int32) {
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
func Fn5289(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+768864, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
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
func Fn5348(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5350(m, l0, b+12)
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
func Fn5387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn5350(m, i, b+12)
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
func Fn5420(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[86])))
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
	p = m.Env.PyCMethod_New(m, o+770800, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5433(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn5505(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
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
	p = m.Env.PyCMethod_New(m, o+772176, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5538(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn5554(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn5567(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5574(m, l0, b+12)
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
func Fn5625(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+773744, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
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
func Fn5676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5694(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn5683(m, l0, b+12)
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
func Fn5698(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[91])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+925300+f<<2)+1868))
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
func Fn5714(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+925300+f<<2)+1940))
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
func Fn5756(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+776048, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5794(m *base.Module, l0 int32) int32 {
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
		l = Fn5680(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G39
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+51096)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn5876(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+777632, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5913(m *base.Module, l0 int32, l1 int32) {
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
func Fn5977(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+779648, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn5985(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6046(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6056(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn6087(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+781200, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6127(m *base.Module, l0 int32, l1 int32) {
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
func Fn6142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6144(m, l0, b+12)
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
func Fn6179(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn6144(m, i, b+12)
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
func Fn6224(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[97])))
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
	p = m.Env.PyCMethod_New(m, o+783488, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6252(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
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
func Fn6288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6290(m, l0, b+12)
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
func Fn6325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn6290(m, i, b+12)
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
func Fn6375(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+786096, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6427(m *base.Module, l0 int32, l1 int32) {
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
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6455(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6445(m, l0, b+12)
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
func Fn6480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn6445(m, i, b+12)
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
func Fn6531(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+788672, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6599(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6589(m, l0, b+12)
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
func Fn6624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn6589(m, i, b+12)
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
func Fn6657(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+790496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6711(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+791344, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6777(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+792240, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6837(m, l0, b+12)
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
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn6891(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[105])))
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
	p = m.Env.PyCMethod_New(m, o+793968, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn6909(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn6914(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn6960(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn6962(m, l0, b+12)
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
func Fn6982(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn6962(m, i, b+12)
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
func Fn7006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935732+f<<2)+1768))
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
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 196 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935732+f<<2)+1912))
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
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935732+f<<2)+1948))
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
func Fn7038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+935732+f<<2)+1984))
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
func Fn7067(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+797536, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7098(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7096(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7104(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn7199(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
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
	p = m.Env.PyCMethod_New(m, o+798992, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7270(m *base.Module, l0 int32, l1 int32) {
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
func Fn7284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7297(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7286(m, l0, b+12)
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
func Fn7324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, k, d, f, l, g, n, o, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = Fn7286(m, i, b+12)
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
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938804+f<<2)+1940))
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
func Fn7340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938804+f<<2)+1976))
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
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938804+f<<2)+2156))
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
func Fn7368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7378(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938804+f<<2)+2300))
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
func Fn7391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+938804+f<<2)+2336))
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
func Fn7420(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+804096, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7436(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7433(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7450(m *base.Module, l0 int32) {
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+26208, b)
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
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7540(m, l0, b+12)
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
func Fn7593(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+805952, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7620(m *base.Module, l0 int32) int32 {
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
		l = Fn7537(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G39
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+51096)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn7653(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7679(m, l0, b+12)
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
func Fn7756(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+809008, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn7761(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7772(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7925(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn7942(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn7932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn7949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn7956(m, l0, b+12)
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
func Fn7999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2580))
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
func Fn8002(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2652))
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
func Fn8016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2688))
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
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2724))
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
func Fn8028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2760))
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
func Fn8050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2904))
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
func Fn8056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[126])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2940))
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
func Fn8062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+944148+f<<2)+2976))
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
func Fn8091(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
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
	p = m.Env.PyCMethod_New(m, o+814640, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8133(m *base.Module, l0 int32) int32 {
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
	d = Fn8131(m, b)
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
func Fn8147(m *base.Module, l0 int32) int32 {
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
	Fn8145(m)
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
	j = m.G26
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+35421, b)
	a = m.M
	goto c
}
func Fn8196(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn8197(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn8198(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8297(m, l0, b+12)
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
func Fn8314(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8324(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+947236+f<<2)+1520))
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
func Fn8341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 92 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+947236+f<<2)+1628))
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
func Fn8385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+947236+f<<2)+1916))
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
func Fn8424(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+820176, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8435(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8437(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8526(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8541(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8575(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+821584, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn8612(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8623(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8638(m, l0, b+12)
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
func Fn8691(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+823280, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8771(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn8785(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn8805(m, l0, b+12)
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
func Fn8827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950788+f<<2)+812))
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
func Fn8833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950788+f<<2)+848))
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
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[137])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+950788+f<<2)+884))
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
func Fn8868(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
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
	p = m.Env.PyCMethod_New(m, o+825504, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn8951(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+826496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9044(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+827536, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9091(m *base.Module, l0 int32, l1 int32) {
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
func Fn9097(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9110(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn9117(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9133(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9124(m, l0, b+12)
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
func Fn9137(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+971332+f<<2)+2780))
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
func Fn9158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9194(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+830784, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9399(m, l0, b+12)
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
func Fn9434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+974308+f<<2)+1644))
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
func Fn9463(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[144])))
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
	p = m.Env.PyCMethod_New(m, o+833808, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9546(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9547(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9556(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn9591(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[145])))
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
	p = m.Env.PyCMethod_New(m, o+834960, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9666(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+835792, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9686(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn9702(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn9738(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+836832, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn9807(m *base.Module, l0 int32, l1 int32) {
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
func Fn9821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9840(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn9828(m, l0, b+12)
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
func Fn9844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn9873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3472))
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
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9884(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3544))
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
func Fn9887(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3616))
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
func Fn9898(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3724))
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
func Fn9914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3832))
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
func Fn9933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+3868))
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
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+977540+f<<2)+4012))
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
func Fn9957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9993(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+844128, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10030(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10031(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn10032(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10175(m *base.Module, l0 int32, l1 int32) {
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
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+845920, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10266(m *base.Module, l0 int32, l1 int32) {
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
func Fn10311(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+847088, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10392(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[158])))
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
	p = m.Env.PyCMethod_New(m, o+848512, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10406(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn10446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[159])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+983476+f<<2)+444))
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
func Fn10454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+983476+f<<2)+480))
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
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+983476+f<<2)+516))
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
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+850064, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10534(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10555(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10541(m, l0, b+12)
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
func Fn10578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10614(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+852320, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10629(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn10631(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn10700(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+853456, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10741(m *base.Module, l0 int32, l1 int32) {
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
func Fn10778(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+854496, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn10784(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10785(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn10786(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10793(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10794(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn10795(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn10860(m *base.Module, l0 int32, l1 int32) {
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
func Fn10876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn10883(m, l0, b+12)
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
func Fn10933(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[166])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+4072))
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
func Fn10962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[167])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+uint32(_consts[168])))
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
func Fn10978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[169])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+uint32(_consts[170])))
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
func Fn10984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[171])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+uint32(_consts[172])))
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
func Fn10995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+uint32(_consts[174])))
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
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[175])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+985892+f<<2)+uint32(_consts[176])))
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
func Fn11045(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[177])))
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
	p = m.Env.PyCMethod_New(m, o+862560, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11063(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11061(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11159(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11160(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn11161(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11205(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11206(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn11207(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11209(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11210(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn11211(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11367(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[178])))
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
	p = m.Env.PyCMethod_New(m, o+863840, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11410(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11431(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn11483(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[179])))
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
	p = m.Env.PyCMethod_New(m, o+865424, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11533(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11542(m, b, l1)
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
	x = m.G30
	c = base.B2i32(l1 == x)
	goto a
}
func Fn11584(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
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
	p = m.Env.PyCMethod_New(m, o+866688, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11638(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11657(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11648(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn11666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11673(m, l0, b+12)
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
func Fn11700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11731(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+868976, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn11736(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11737(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b == 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn11738(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11739(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11740(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G33
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G34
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
	p = m.G33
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
func Fn11741(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G33
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G34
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
	o = m.G33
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
func Fn11823(m *base.Module, l0 int32, l1 int32) int32 {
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
		r = Fn11839(m, b, l1)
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
	w = m.G30
	c = base.B2i32(l1 == w)
	goto a
}
func Fn11836(m *base.Module, l0 int32) int32 {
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
		l = Fn11848(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G39
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+51096)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn11853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn11859(m, l0, b+12)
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
func Fn11882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1001428+f<<2)+2820))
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
func Fn11894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, d, k, e, f, b, l, c, n, g, h int32
	var i int64
	_ = l
	j = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	if d < 1 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1001428+f<<2)+2892))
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
func Fn11923(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+871488, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12033(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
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
func Fn12166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, d, f, k, g, l, n, c int32
	e = 0
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	i = Fn12173(m, l0, b+12)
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
func Fn12188(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn12199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, d, j, e, f, b, k, c, l, g, h int32
	_ = k
	i = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[186])))
	if d < 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if j == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+1006036+f<<2)+808))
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
func Fn12204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12235(m *base.Module, l0 int32, l1 int32) int32 {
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
	p = m.Env.PyCMethod_New(m, o+875616, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
func Fn12296(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.Env.Py_EnterRecursiveCall(m, g+12836)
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
	k = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+47128)
	a = m.M
a:
	d = 0
b:
	return d
}
func Fn12333(m *base.Module, l0 int32, l1 int32) int32 {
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
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[188])))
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
	p = m.Env.PyCMethod_New(m, o+876736, l0, i, i)
	a = m.M
	c = p
b:
	m.G0 = b + 16
	return c
}
