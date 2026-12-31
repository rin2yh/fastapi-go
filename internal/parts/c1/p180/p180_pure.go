//go:build !arm64 && !amd64

package p180

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p179"
	"unsafe"
)

func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn310(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn335(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn389(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn400(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn401(m, l0, l0)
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
func Fn403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn401(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn432(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn430(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn431(m, l0, l1)
	a = m.M
	return i
}
func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn519(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn521(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn536(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, d, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.Env.X_PyType_Lookup(m, c, l1)
	a = m.M
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if d != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return f
b:
	i = m.G4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetObject(m, j, l1)
	a = m.M
	f = 0
	goto a
c:
	h = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, c)
	a = m.M
	return h
}
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn566(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn577(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn578(m, l0, l0)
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
func Fn580(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn578(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn640(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn637(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn649(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G23
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G23
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G23
	b = base.B2i32(l2 == F)
	goto a
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn684(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn695(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn696(m, l0, l0)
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
func Fn698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn696(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn809(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn800(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn797(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn811(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn905(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn916(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn917(m, l0, l0)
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
func Fn919(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn917(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1018(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	var h float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = m.G27
		if b != c {
			e = m.G25
			if b != e {
				f = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				g = Fn963(m, f)
				a = m.M
				return g
			}
			h = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(h, float64(0))
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		return d & 1
	}
	return 1
}
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1213(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1224(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1225(m, l0, l0)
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
func Fn1227(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1225(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, h, b, f, i, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto b
	}
	d = 0
c:
	e = d + l1
	if uint32(c) <= uint32(e) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(h+e<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	return b
a:
	return g
d:
	i = Fn1243(m, l0, l1)
	a = m.M
	g = i
	goto a
b:
	d = c
	goto c
}
func Fn1264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn1275(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1276(m, l0, l1)
	a = m.M
	return i
}
func Fn1358(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1351(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1348(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1359(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1360(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn1386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1387(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1398(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1399(m, l0, l0)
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
func Fn1401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1399(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1474(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn1487(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1488(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1500(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1501(m, l0, l0)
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
func Fn1503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1501(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1552(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1566(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1578(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1579(m, l0, l0)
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
func Fn1581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1579(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn1628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1638(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1639(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn1640(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn1670(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn1683(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1684(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1695(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1696(m, l0, l0)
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
func Fn1698(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1696(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, f, g, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	g = 16
	l = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn1744(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn1746(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn1756(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, c, h, i, j, k, e, f, l, n, b int32
	g = m.G5
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c != h {
		b = d
		goto a
	}
	i = m.G5
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if j != k {
		b = d
		goto a
	}
	e = 1
	if c == e {
		goto b
	}
	f = 16
	l = m.G5
	n = m.Env.Memcmp(m, l0+f, l+f, c)
	a = m.M
	if n != 0 {
		b = e
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn1757(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, c, h, i, j, e, k, f, l, b int32
	g = m.G5
	d = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if c != h {
		b = d
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(j)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i != k {
		b = d
		goto a
	}
	f = 1
	if c == f {
		goto b
	}
	l = m.Env.Memcmp(m, l0+16, e, c)
	a = m.M
	if l != 0 {
		b = f
		goto a
	}
b:
	b = 0
a:
	return b
}
func Fn1758(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, b, i, j, e, k, f, l, g, n, c int32
	h = m.G5
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b != i {
		c = d
		goto a
	}
	j = m.G5
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(j)+20))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if k != l {
		c = d
		goto a
	}
	g = 1
	if b == g {
		goto b
	}
	n = m.Env.Memcmp(m, e, f, b)
	a = m.M
	if n != 0 {
		c = g
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1759(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, b, h, e, i, j, k, f, l, n, c int32
	g = m.G5
	d = 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if b != h {
		c = d
		goto a
	}
	if b == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = m.G5
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if j != k {
		c = d
		goto a
	}
	f = 1
	if b == f {
		goto b
	}
	l = m.G5
	n = m.Env.Memcmp(m, e, l+16, b)
	a = m.M
	if n != 0 {
		c = f
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn1790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1791(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1803(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1804(m, l0, l0)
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
func Fn1806(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1804(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1861(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1872(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1873(m, l0, l0)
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
func Fn1875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1873(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn1942(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1934(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1931(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1944(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn1959(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn1979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1980(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn1983(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn1991(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1992(m, l0, l0)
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
func Fn1994(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn1992(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2009(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2098(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2091(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2088(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2100(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn2138(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2139(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn2150(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2151(m, l0, l0)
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
func Fn2153(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn2151(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn2215(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2293(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2286(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2283(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2295(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn2334(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2335(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2338(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn2346(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2347(m, l0, l0)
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
func Fn2349(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn2347(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn2379(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn2380(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn2483(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2473(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2470(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2484(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2485(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2523(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn2534(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2535(m, l0, l0)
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
func Fn2537(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn2535(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2620(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2611(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2608(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2622(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn2637(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn2672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2673(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2676(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn2684(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2685(m, l0, l0)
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
func Fn2687(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn2685(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2724(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn2853(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn2866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2867(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn2878(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2879(m, l0, l0)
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
func Fn2881(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn2879(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn2952(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2945(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2942(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2954(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn2968(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn2975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn2988(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2989(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3000(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3001(m, l0, l0)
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
func Fn3003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3001(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3088(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3081(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3078(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3090(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn3110(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3129(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3141(m, l0, l0)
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
func Fn3143(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3141(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn3225(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn3254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3248(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3255(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3256(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3257(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn3268(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3285(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3248(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3255(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3257(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3320(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3331(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3332(m, l0, l0)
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
func Fn3334(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3332(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3425(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3418(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3415(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3427(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3475(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3486(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3487(m, l0, l0)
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
func Fn3489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3487(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn3560(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3561(m, l0, l1)
	a = m.M
	return i
}
func Fn3581(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3574(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3571(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3583(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn3597(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn3605(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn3610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3629(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3632(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3640(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3641(m, l0, l0)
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
func Fn3643(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3641(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3712(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, e, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3742(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3745(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3753(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3754(m, l0, l0)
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
func Fn3756(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3754(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn3833(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3827(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3834(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3836(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3827(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3834(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3836(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3882(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn3924(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn3931(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn3950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3951(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn3954(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn3962(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3963(m, l0, l0)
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
func Fn3965(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn3963(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4067(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4073(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4075(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn4084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn4100(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4067(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4073(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4075(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn4117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4118(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn4121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn4129(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4130(m, l0, l0)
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
func Fn4132(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn4130(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4193(m, l0, h, d, e, 0, 1)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn4274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4275(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn4286(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4287(m, l0, l0)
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
func Fn4289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn4287(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, d, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.Env.X_PyType_Lookup(m, c, l1)
	a = m.M
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if d != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return f
b:
	i = m.G4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetObject(m, j, l1)
	a = m.M
	f = 0
	goto a
c:
	h = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, c)
	a = m.M
	return h
}
func Fn4364(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4359(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4365(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4367(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn4377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[9])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn4393(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4359(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4365(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4394(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4367(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn4427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4428(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn4431(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn4439(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4440(m, l0, l0)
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
func Fn4442(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn4440(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4473(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn4474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn4475(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn4496(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4505(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4506(m, l0, l1)
	a = m.M
	return i
}
func Fn4526(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4519(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4516(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4528(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn4542(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn4549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn4562(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4563(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn4566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn4574(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4575(m, l0, l0)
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
func Fn4577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn4575(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a, h, i, d, e, f, c int32
	g = m.G0
	a = g - 16
	m.G0 = a
	h = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if h == 0 {
		d = m.G5
		e = *(*int32)(unsafe.Add(b, uint32(d)))
		if 1073741823 < e {
			c = d
		} else {
			f = m.G5
			*(*int32)(unsafe.Add(b, uint32(f))) = e + 1
			c = f
		}
	} else {
		i = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = i
	}
	m.G0 = a + 16
	return c
}
func Fn4684(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4685(m, l0, h, d, e, 0, 1)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn4727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn4722(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	b = m.Env.X_PyObject_GC_New(m, g)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
b:
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn4744(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn4751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn4782(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn4798(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn4814(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn4819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn4844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn4897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4898(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn4901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn4909(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4910(m, l0, l0)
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
func Fn4912(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn4910(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn4952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn4958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn4975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn4973(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4974(m, l0, l1)
	a = m.M
	return i
}
func Fn4988(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, b, g, h, i, d, j, k, e int32
	_ = j
	c = 0
	f = m.G0
	b = f - 16
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if g == c {
		i = m.G5
		d = 0
		j = Fn4679(m, l0, i, b+12, d)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(d)
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
	} else {
		Fn4676(m, l0)
		a = m.M
		e = c
	}
	m.G0 = b + 16
	return e
}
func Fn5001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, d, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.Env.X_PyType_Lookup(m, c, l1)
	a = m.M
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if d != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return f
b:
	i = m.G4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetObject(m, j, l1)
	a = m.M
	f = 0
	goto a
c:
	h = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, c)
	a = m.M
	return h
}
func Fn5098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5099(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5110(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5111(m, l0, l0)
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
func Fn5113(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5111(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5133(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.M
	var b, c, d, e, n, f, g, h, o, i, a, p, j, k, q, r int32
	var s int32
	c = l0
	e = l1
	f = l2
	h = 0
	i = 1
	b = c
	d = e
	n = f
	g = h
	o = i
	for {
		a = int32(*(*uint8)(unsafe.Add(l, uint32(b))))
		*(*uint8)(unsafe.Add(l, uint32(d))) = uint8(a)
		p = 95
		j = base.B2i32(a == p) | base.B2i32(a == 46) | base.B2i32(a&223 == 69)
		k = d + base.B2i32(a != p)
		q = n + -1
		if q != 0 {
			c = b + 1
			e = k
			f = q
			h = o&j | g
			i = j
			b = c
			d = e
			n = f
			g = h
			o = i
			continue
		}
		break
		break
	}
	r = 0
	*(*uint8)(unsafe.Add(l, uint32(k))) = uint8(r)
	if g|j != 0 {
		s = r
	} else {
		s = k
	}
	return s
}
func Fn5147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5141(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5142(m, l0, l1)
	a = m.M
	return i
}
func Fn5154(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn5192(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5187(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5193(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5194(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5195(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[11])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5187(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5193(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5223(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5195(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn5226(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn5251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5252(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5263(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5264(m, l0, l0)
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
func Fn5266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5264(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5326(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5337(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5338(m, l0, l0)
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
func Fn5340(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5338(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5405(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5411(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5413(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn5423(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[12])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5440(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5405(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5411(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5413(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn5457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5458(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5469(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5470(m, l0, l0)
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
func Fn5472(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5470(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5542(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5546(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5554(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5555(m, l0, l0)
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
func Fn5557(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5555(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5616(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5617(m, l0, l1)
	a = m.M
	return i
}
func Fn5636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5630(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5627(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5638(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn5663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5664(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5675(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5676(m, l0, l0)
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
func Fn5678(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5676(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5740(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5737(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5749(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn5764(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn5777(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn5795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5796(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5807(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5808(m, l0, l0)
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
func Fn5810(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5808(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5827(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, h, i, e, j, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	h = Fn5828(m, l0)
	a = m.M
	if h < d {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = Fn5718(m, e, b+12, -2147483647)
	a = m.M
	f = j
b:
	m.G0 = b + 16
	return f
}
func Fn5857(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5858(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5859(m, l0, l1)
	a = m.M
	return i
}
func Fn5915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5916(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn5919(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn5927(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5928(m, l0, l0)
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
func Fn5930(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn5928(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn5979(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn5989(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5990(m, l0, l1)
	a = m.M
	return i
}
func Fn6016(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6017(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn6028(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6029(m, l0, l0)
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
func Fn6031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn6029(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn6126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6127(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn6130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn6138(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6139(m, l0, l0)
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
func Fn6141(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn6139(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn6229(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn6259(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6260(m, l0, l1)
	a = m.M
	return i
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6283(m, l0, h, d, e, 0, 1)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn6325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn6320(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
	b = m.Env.X_PyObject_GC_New(m, g)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
b:
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
}
func Fn6355(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6367(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn6383(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn6409(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn6471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6476(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6486(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6517(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn6660(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6661(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn6664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn6672(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6673(m, l0, l0)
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
func Fn6675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, g, h, e, i, j, a, f, c int32
	d = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
	i = Fn6673(m, l0, l0)
	b = m.M
	if i < e {
		c = e
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(l0)+68))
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
func Fn6705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, d, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.Env.X_PyType_Lookup(m, c, l1)
	a = m.M
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if d != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return f
b:
	i = m.G4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetObject(m, j, l1)
	a = m.M
	f = 0
	goto a
c:
	h = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, c)
	a = m.M
	return h
}
func Fn6733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, a, f, g, d, c int32
	e = m.G0
	a = e - 16
	m.G0 = a
	f = m.Env.PyObject_GetOptionalAttr(m, l0, l1, a+12)
	b = m.M
	if f == 0 {
		d = *(*int32)(unsafe.Add(b, uint32(l2)))
		if 1073741823 < d {
			c = l2
		} else {
			*(*int32)(unsafe.Add(b, uint32(l2))) = d + 1
			c = l2
		}
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+12))
		c = g
	}
	m.G0 = a + 16
	return c
}
func Fn6759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = m.G27
		if b != c {
			f = m.G25
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn6765(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, float64(205))
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if d&-6 == 8 {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			return base.B2i32(e == 205)
		}
		return 0
	}
	return 1
}
func Fn6872(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn6873(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn6874(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn6909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.M
	var b, c, d, e, n, f, g, h, o, i, a, p, j, k, q, r int32
	var s int32
	c = l0
	e = l1
	f = l2
	h = 0
	i = 1
	b = c
	d = e
	n = f
	g = h
	o = i
	for {
		a = int32(*(*uint8)(unsafe.Add(l, uint32(b))))
		*(*uint8)(unsafe.Add(l, uint32(d))) = uint8(a)
		p = 95
		j = base.B2i32(a == p) | base.B2i32(a == 46) | base.B2i32(a&223 == 69)
		k = d + base.B2i32(a != p)
		q = n + -1
		if q != 0 {
			c = b + 1
			e = k
			f = q
			h = o&j | g
			i = j
			b = c
			d = e
			n = f
			g = h
			o = i
			continue
		}
		break
		break
	}
	r = 0
	*(*uint8)(unsafe.Add(l, uint32(k))) = uint8(r)
	if g|j != 0 {
		s = r
	} else {
		s = k
	}
	return s
}
func Fn7030(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7025(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7031(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7033(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[14])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7058(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7025(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7031(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7033(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn7062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7069(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7087(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7088(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7172(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7178(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7180(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7190(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[15])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7172(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7178(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7180(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn7239(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7240(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7328(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7334(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7336(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7346(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[16])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7361(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7328(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7334(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7336(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn7366(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn7373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7397(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7400(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7473(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7479(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7480(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7481(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[17])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7506(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7473(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7479(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7481(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn7510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7524(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7527(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7577(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7578(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7643(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7644(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7722(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7719(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7731(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7759(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7762(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn7834(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7835(m, l0, l1)
	a = m.M
	return i
}
func Fn7854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7848(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7855(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7857(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn7868(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[18])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7885(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7848(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7855(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7857(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn7890(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn7897(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7907(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn7935(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7936(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn7939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn7999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= b {
		g = m.Env.PyList_Append(m, l0, l1)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f+b<<2))) = l1
	return 0
}
func Fn8001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, g, d, e, h, i, j, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = m.Env.X_PyType_Lookup(m, c, l1)
	a = m.M
	if b == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(g)+136))
	if d != 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		f = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	return b
a:
	return f
b:
	i = m.G4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.PyErr_SetObject(m, j, l1)
	a = m.M
	f = 0
	goto a
c:
	h = m.T0[d].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, c)
	a = m.M
	return h
}
func Fn8019(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8023(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8024(m, l0, l1)
	a = m.M
	return i
}
func Fn8053(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8067(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn8071(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn8092(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = m.G27
		if b != c {
			f = m.G25
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn8097(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if d&-6 == 8 {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			return base.B2i32(e == l2)
		}
		return 0
	}
	return 1
}
func Fn8183(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8177(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8184(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8185(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8186(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[19])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+68263)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G15
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8214(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8177(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8184(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, g, c, h, d, e, i, j, k, l, n int32
	b = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	k = m.G1
	l = m.G16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+16462)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8186(m, f, i, d, e)
	a = m.M
	return j
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = h
	e = c
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = g
	goto b
}
func Fn8245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn8293(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8299(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8318(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn8321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn8377(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e <= b {
		g = m.Env.PyList_Append(m, l0, l1)
		a = m.M
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		return g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(f+b<<2))) = l1
	return 0
}
func Fn8411(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn8405(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8406(m, l0, l1)
	a = m.M
	return i
}
func Fn8473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8466(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8463(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8475(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn8501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8502(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn8505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn8612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8606(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8603(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8614(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn8628(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn8651(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn8665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8666(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn8669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn8733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, f, g, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	g = 16
	l = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn8734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn8736(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn8738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8740(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn8741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.M
	var b, c, d, e, n, f, g, h, o, i, a, p, j, k, q, r int32
	var s int32
	c = l0
	e = l1
	f = l2
	h = 0
	i = 1
	b = c
	d = e
	n = f
	g = h
	o = i
	for {
		a = int32(*(*uint8)(unsafe.Add(l, uint32(b))))
		*(*uint8)(unsafe.Add(l, uint32(d))) = uint8(a)
		p = 95
		j = base.B2i32(a == p) | base.B2i32(a == 46) | base.B2i32(a&223 == 69)
		k = d + base.B2i32(a != p)
		q = n + -1
		if q != 0 {
			c = b + 1
			e = k
			f = q
			h = o&j | g
			i = j
			b = c
			d = e
			n = f
			g = h
			o = i
			continue
		}
		break
		break
	}
	r = 0
	*(*uint8)(unsafe.Add(l, uint32(k))) = uint8(r)
	if g|j != 0 {
		s = r
	} else {
		s = k
	}
	return s
}
func Fn8793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8794(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn8796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn8802(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn8803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn8804(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn8889(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8884(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8881(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8891(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn8913(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8925(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8936(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8954(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn8959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn8964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn8988(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn9001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9002(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9033(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, d, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G26
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = m.G26
	if h != g {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G26
	d = 16
	k = m.Env.Memcmp(m, l0+d, l1+d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G14
	b = l
a:
	return b
}
func Fn9034(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G26
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = m.G26
	if g != h {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G26
	k = m.Env.Memcmp(m, l0+16, d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G14
	b = l
a:
	return b
}
func Fn9040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn9041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn9042(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn9235(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9226(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9223(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9236(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9237(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn9258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9284(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9317(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn9335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9336(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9419(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn9463(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn9473(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9474(m, l0, l1)
	a = m.M
	return i
}
func Fn9486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9487(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9568(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9565(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9576(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9577(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn9581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, B, C, c, g, h, r, s, i, j, t, k, D, l, u int32
	var E, v, n, w, o, p, x, y, q, z, F, b, d, G, H, e int32
	f = 1
	if l0 == l1 {
		e = f
		goto b
	}
	if l0 == l2 {
		e = f
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if -1 < B {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if C&64 == 0 {
		goto d
	}
	if l1 == 0 {
		goto e
	}
	c = 1
	if l0 == l1 {
		b = c
		goto a
	}
	if l0 == l2 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g != 0 {
		goto f
	}
	h = l0
g:
	if h == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if r != l1 {
		h = r
		goto g
	}
	b = c
a:
	d = b
c:
	return d
b:
	return e
d:
	G = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	if G != 0 {
		e = f
		goto b
	}
	H = m.Env.PyErr_GivenExceptionMatches(m, l0, l2)
	a = m.M
	e = base.B2i32(H != 0)
	goto b
e:
	v = 1
	if l0 == l2 {
		b = v
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if 1 <= w {
		goto j
	}
	d = 0
	goto c
h:
	D = m.G23
	if l1 == D {
		b = c
		goto a
	}
	l = l0
k:
	if l == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if u != l2 {
		l = u
		goto k
	}
	b = c
	goto a
f:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if !(1 <= s) {
		d = 0
		goto c
	}
	i = g + 16
	j = s + -1
m:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	k = base.B2i32(t == l1) | base.B2i32(t == l2)
	if k != 0 {
		b = k
		goto a
	}
	if j != 0 {
		i = i + 4
		j = j + -1
		goto m
	}
	b = k
	goto a
l:
	E = m.G23
	d = base.B2i32(l2 == E)
	goto c
i:
	q = l0
n:
	if q == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if z != l2 {
		q = z
		goto n
	}
	b = v
	goto a
j:
	o = n + 16
	p = w + -1
p:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = base.B2i32(x == l2)
	if x == l2 {
		b = y
		goto a
	}
	if p != 0 {
		o = o + 4
		p = p + -1
		goto p
	}
	b = y
	goto a
o:
	F = m.G23
	b = base.B2i32(l2 == F)
	goto a
}
func Fn9603(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9604(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9607(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9632(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[21])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn9646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9648(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn9649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9664(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn9665(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn9678(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l int32
	_ = l
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 42
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G16
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+106916, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn9742(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9736(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9733(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9743(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9744(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn9768(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn9781(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9782(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9865(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9868(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn9957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9958(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn9961(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10056(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10053(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10063(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn10078(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10109(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10149(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn10187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10189(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn10190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10201(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, f, g, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	g = 16
	l = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn10202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn10204(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn10211(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn10214(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= -1 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10217(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn10218(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn10269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10267(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10268(m, l0, l1)
	a = m.M
	return i
}
func Fn10336(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10332(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10329(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10338(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn10360(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10379(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10434(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn10435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn10436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn10506(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10507(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10510(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn10542(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn10543(m, l0, l1)
	a = m.M
	return i
}
func Fn10580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10581(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10653(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10654(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10657(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10770(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10762(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10759(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10771(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10772(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn10787(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10794(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10805(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10816(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10827(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10843(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10886(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn10896(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10910(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn10913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn10969(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn10970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn10971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn11057(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn11055(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn11056(m, l0, l1)
	a = m.M
	return i
}
func Fn11121(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11135(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11214(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11227(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11228(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11287(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11309(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11386(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11392(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11405(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11406(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11409(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11486(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11476(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11473(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11487(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11488(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn11501(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11531(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11532(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11618(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11664(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, e, f int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn11695(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11696(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn11733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn11734(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn11735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn11737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, d, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G26
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = m.G26
	if h != g {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G26
	d = 16
	k = m.Env.Memcmp(m, l0+d, l1+d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G14
	b = l
a:
	return b
}
func Fn11738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G26
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = m.G26
	if g != h {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G26
	k = m.Env.Memcmp(m, l0+16, d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G14
	b = l
a:
	return b
}
func Fn11827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11819(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11816(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11828(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, c, g, d, e, h, i, j, k, l int32
	b = 0
	switch l2 + -1 {
	case 0:
		d = b
		e = b
		goto a
	case 1:
		c = b
		goto b
	case 2:
		goto c
	default:
	}
	j = m.G1
	k = m.G16
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+16462)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11829(m, l0, h, d, e)
	a = m.M
	return i
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = g
	e = c
	goto a
c:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = f
	goto b
}
func Fn11880(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11896(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11912(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11918(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11923(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11929(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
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
	b = 0
a:
	return b
}
func Fn11945(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn11963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11964(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn11967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12022(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if 0 <= i {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn12023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b == 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if 0 <= h {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, j, f, g, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	g = 16
	k = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, i, g, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12037(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, h, k, f, l, d, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	f = j - k
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	l = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = l
a:
	if d != 0 {
		goto f
	}
	i = b - e
g:
	if i <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	i = d
	goto g
}
func Fn12038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, i, j, f, k, d, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b < e {
		goto b
	}
	c = e
c:
	if c != 0 {
		goto d
	}
	if b != 0 {
		return 1
	}
e:
	return 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = i - j
	if c < 2 {
		d = f
		goto a
	}
	if f != 0 {
		d = f
		goto a
	}
	k = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = k
a:
	if d != 0 {
		goto f
	}
	h = b - e
g:
	if h <= 0 {
		goto e
	}
	return 1
b:
	c = b
	goto c
f:
	h = d
	goto g
}
func Fn12040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, k, f, g, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	g = 16
	l = m.Env.Memcmp(m, l0+g, l1+g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn12041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, j, g, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, l0+16, g, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn12043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, j, k, f, l, d, h, i int32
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
	if b != 0 {
		goto a
	}
	return 1
b:
	return i
a:
	i = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	f = j - k
	if c < 2 {
		d = f
		goto c
	}
	if f != 0 {
		d = f
		goto c
	}
	l = m.Env.Memcmp(m, g, l1+16, c)
	a = m.M
	d = l
c:
	if d != 0 {
		goto g
	}
	h = b - e
h:
	if h < 1 {
		i = 1
		goto b
	}
	goto a
d:
	c = b
	goto e
g:
	h = d
	goto h
}
func Fn12054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, d, h, i, e, j, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	h = Fn12057(m, l0)
	a = m.M
	if h < d {
		f = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = i
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	j = Fn11792(m, e, b+12, -2147483647)
	a = m.M
	f = j
b:
	m.G0 = b + 16
	return f
}
func Fn12056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c <= b {
		goto a
	}
	if b <= c>>1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(e+b<<2))) = l1
	return 0
a:
	f = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	return f
}
func Fn12062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, h, b, f, i, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if l2&int32(uint32(l1)>>31) != 0 {
		goto b
	}
	d = 0
c:
	e = d + l1
	if uint32(c) <= uint32(e) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = *(*int32)(unsafe.Add(a, uint32(h+e<<2)))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	return b
a:
	return g
d:
	i = Fn12063(m, l0, l1)
	a = m.M
	g = i
	goto a
b:
	d = c
	goto c
}
func Fn12089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, d, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != e {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if f != g {
		goto a
	}
	h = m.G26
	if b == 1 {
		c = h
		goto b
	}
	i = m.G26
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G14
	c = k
b:
	return c
}
func Fn12090(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn12091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G26
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = l1 + 16
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if h != i {
		goto b
	}
	j = m.G26
	if b == 1 {
		c = j
		goto a
	}
	k = m.G26
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G14
	c = n
a:
	return c
}
func Fn12162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)+52))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if d == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e != 0 {
		f = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l0, l1)
		a = m.M
		return f
	}
a:
	if c == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		h = Fn12160(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn12161(m, l0, l1)
	a = m.M
	return i
}
func Fn12200(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
		j = m.Env.PyObject_VectorcallMethod(m, i, b+12, int32(-2147483647), int32(0))
		a = m.M
		c = j
	} else {
		g = m.Env.PySet_Pop(m, l0)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn12285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12286(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn12340(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 903928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = d
	f = Fn12366(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn12341(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 904140
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = d
	f = Fn12366(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G18
			if j != k {
			} else {
				l = m.G18
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn12370(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	l := m.M
	var b, c, d, e, n, f, g, h, o, i, a, p, j, k, q, r int32
	var s int32
	c = l0
	e = l1
	f = l2
	h = 0
	i = 1
	b = c
	d = e
	n = f
	g = h
	o = i
	for {
		a = int32(*(*uint8)(unsafe.Add(l, uint32(b))))
		*(*uint8)(unsafe.Add(l, uint32(d))) = uint8(a)
		p = 95
		j = base.B2i32(a == p) | base.B2i32(a == 46) | base.B2i32(a&223 == 69)
		k = d + base.B2i32(a != p)
		q = n + -1
		if q != 0 {
			c = b + 1
			e = k
			f = q
			h = o&j | g
			i = j
			b = c
			d = e
			n = f
			g = h
			o = i
			continue
		}
		break
		break
	}
	r = 0
	*(*uint8)(unsafe.Add(l, uint32(k))) = uint8(r)
	if g|j != 0 {
		s = r
	} else {
		s = k
	}
	return s
}
func Fn12380(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
	} else {
		g = m.G5
		*(*int32)(unsafe.Add(a, uint32(g))) = d + 1
	}
	if b == 0 {
	} else {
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
	return 0
}
func Fn12401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12402(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn12405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
func Fn12502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+63399)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12503(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G24
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+10488)
	a = m.M
	return 0
}
func Fn12506(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, d, c, e, f int32
	g = m.G5
	if l1 != 0 {
		b = l1
	} else {
		b = g
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	if c == 0 {
	} else {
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
	}
	return 0
}
